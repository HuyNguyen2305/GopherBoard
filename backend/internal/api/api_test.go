package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/checkers"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/connect4"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/estates"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/dominoes"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/matchmaker"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/social"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

func newRouter(t *testing.T) *gin.Engine {
	r, _ := newRouterSvc(t)
	return r
}

func newRouterSvc(t *testing.T) (*gin.Engine, *game.Service) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	svc := game.NewService(store.NewMemoryStore(), game.NewHub(), game.Config{AITimeout: 100 * time.Millisecond, MaxConcurrentAI: 2}, checkers.New(4), dominoes.New(), connect4.New(4), estates.New())
	soc := social.NewService(social.NewMemoryStore(), []byte("test-secret"))
	mm := matchmaker.New(ctx, soc.Online, func(matchmaker.Pair) {})
	return NewRouter(svc, soc, mm, nil), svc
}

// call sends one JSON request and returns the status, the body and any session cookie set.
func call(r http.Handler, method, path, body, cookie string, hdr ...string) (int, string, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	set := ""
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			set = c.Name + "=" + c.Value
		}
	}
	return w.Code, w.Body.String(), set
}

func signUp(t *testing.T, r http.Handler, name string) (cookie, id string) {
	t.Helper()
	code, body, cookie := call(r, "POST", "/api/auth/register", `{"username":"`+name+`","password":"secret1"}`, "")
	if code != 200 || cookie == "" {
		t.Fatalf("register %s: %d %s", name, code, body)
	}
	var me struct{ ID string }
	_ = json.Unmarshal([]byte(body), &me)
	return cookie, me.ID
}

func TestFriendsInviteAcceptAndSeatRules(t *testing.T) {
	r := newRouter(t)
	alice, _ := signUp(t, r, "alice")
	bob, bobID := signUp(t, r, "bobby")
	_, caraID := signUp(t, r, "carol")

	if code, _, _ := call(r, "POST", "/api/friends/request", `{"username":"alice"}`, bob); code != 204 {
		t.Fatalf("request: %d", code)
	}
	var aliceMe struct{ Requests []struct{ ID string } }
	_, body, _ := call(r, "GET", "/api/me", "", alice)
	_ = json.Unmarshal([]byte(body), &aliceMe)
	if len(aliceMe.Requests) != 1 {
		t.Fatalf("alice should see one request: %s", body)
	}
	if code, _, _ := call(r, "POST", "/api/friends/respond", `{"userId":"`+bobID+`","accept":true}`, alice); code != 204 {
		t.Fatalf("respond: %d", code)
	}

	// Only friends can be invited, and a two-seat game takes one guest.
	if code, _, _ := call(r, "POST", "/api/games", `{"type":"checkers","humanColor":"black","invite":["`+caraID+`"]}`, alice); code != 403 {
		t.Fatalf("inviting a non-friend: %d, want 403", code)
	}
	if code, _, _ := call(r, "POST", "/api/games", `{"type":"checkers","humanColor":"black","invite":["`+bobID+`","`+caraID+`"]}`, alice); code != 403 && code != 400 {
		t.Fatalf("two invites to a two-seat game: %d, want 400 or 403", code)
	}

	code, body, _ := call(r, "POST", "/api/games", `{"type":"checkers","humanColor":"black","invite":["`+bobID+`"]}`, alice)
	if code != 201 {
		t.Fatalf("create: %d %s", code, body)
	}
	var made struct {
		ID, Token string
		You       string
	}
	_ = json.Unmarshal([]byte(body), &made)
	if made.You != "black" {
		t.Fatalf("you = %q", made.You)
	}

	// Nobody moves until the friend has joined.
	if code, _, _ := call(r, "POST", "/api/games/"+made.ID+"/moves", `{"move":"9-13"}`, alice, "X-Player-Token", made.Token); code != 409 {
		t.Fatalf("move while waiting: %d, want 409", code)
	}
	if code, _, _ := call(r, "POST", "/api/invites/"+made.ID+"/respond", `{"accept":true}`, alice); code != 409 {
		t.Fatalf("someone else answering the invitation: %d, want 409", code)
	}
	if code, _, _ := call(r, "POST", "/api/invites/"+made.ID+"/respond", `{"accept":true}`, bob); code != 200 {
		t.Fatalf("accept: %d", code)
	}
	var bobMe struct{ Invites []any }
	_, body, _ = call(r, "GET", "/api/me", "", bob)
	_ = json.Unmarshal([]byte(body), &bobMe)
	if len(bobMe.Invites) != 0 {
		t.Fatalf("the invitation should be gone: %s", body)
	}

	// Black (alice) is to move: a stranger and bob (white) are both turned away; alice's token works.
	if code, _, _ := call(r, "POST", "/api/games/"+made.ID+"/moves", `{"move":"9-13"}`, ""); code != 403 {
		t.Fatalf("no proof of seat: %d, want 403", code)
	}
	if code, _, _ := call(r, "POST", "/api/games/"+made.ID+"/moves", `{"move":"9-13"}`, bob); code != 403 {
		t.Fatalf("the other player moving for black: %d, want 403", code)
	}
	if code, body, _ := call(r, "POST", "/api/games/"+made.ID+"/moves", `{"move":"9-13"}`, "", "X-Player-Token", made.Token); code != 200 {
		t.Fatalf("host's move: %d %s", code, body)
	}
}

func TestSignInIsRateLimited(t *testing.T) {
	r := newRouter(t)
	var last int
	for i := 0; i < authBurst+1; i++ {
		last, _, _ = call(r, "POST", "/api/auth/login", `{"username":"nobody","password":"wrong-pass"}`, "")
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("attempt %d got %d, want 429", authBurst+1, last)
	}
}

// Nobody may see a hand that is not theirs, on any route.
func TestDominoesHandsStayPrivate(t *testing.T) {
	r := newRouter(t)
	code, body, _ := call(r, "POST", "/api/games", `{"type":"dominoes","humanColor":"red","opponents":1}`, "")
	if code != 201 {
		t.Fatalf("create: %d %s", code, body)
	}
	var g struct {
		ID, Position, Token string
		You, Turn           string
	}
	_ = json.Unmarshal([]byte(body), &g)
	hands := func(pos string) []string { return strings.Split(strings.Split(pos, ";")[4], "/") }
	if h := hands(g.Position); strings.HasPrefix(h[0], "#") || h[1] != "#7" {
		t.Fatalf("host should see their own hand and a count for the other: %v", h)
	}
	if strings.HasPrefix(strings.Split(g.Position, ";")[5], "#") == false {
		t.Fatalf("the boneyard must be a count: %s", g.Position)
	}

	_, body, _ = call(r, "GET", "/api/games/"+g.ID, "", "")
	_ = json.Unmarshal([]byte(body), &g)
	for _, h := range hands(g.Position) {
		if !strings.HasPrefix(h, "#") {
			t.Fatalf("a viewer with no seat saw a hand: %s", g.Position)
		}
	}
	_, body, _ = call(r, "GET", "/api/games/"+g.ID+"/legal-moves", "", "")
	if body != `{"moves":[]}` {
		t.Fatalf("legal moves for a stranger: %s", body)
	}
}

// Accepting an invitation returns the game: it must show the new player only their own hand.
func TestDominoesInviteAcceptHidesHost(t *testing.T) {
	r := newRouter(t)
	alice, _ := signUp(t, r, "alice")
	bob, bobID := signUp(t, r, "bobby")
	call(r, "POST", "/api/friends/request", `{"username":"alice"}`, bob)
	call(r, "POST", "/api/friends/respond", `{"userId":"`+bobID+`","accept":true}`, alice)
	_, body, _ := call(r, "POST", "/api/games", `{"type":"dominoes","humanColor":"red","invite":["`+bobID+`"]}`, alice)
	var made struct{ ID string }
	_ = json.Unmarshal([]byte(body), &made)
	code, body, _ := call(r, "POST", "/api/invites/"+made.ID+"/respond", `{"accept":true}`, bob)
	var g struct{ Position string }
	_ = json.Unmarshal([]byte(body), &g)
	hands := strings.Split(strings.Split(g.Position, ";")[4], "/") // red (alice), blue (bob)
	if code != 200 || hands[0] != "#7" || strings.HasPrefix(hands[1], "#") {
		t.Fatalf("bob should see his own hand and a count for alice: %d %s", code, body)
	}
}

// The live feed must redact every update, not only the first frame.
func TestDominoesWebSocketRedactsEachUpdate(t *testing.T) {
	r, svc := newRouterSvc(t)
	srv := httptest.NewServer(r)
	defer srv.Close()
	_, body, _ := call(r, "POST", "/api/games", `{"type":"dominoes","humanColor":"red","opponents":1}`, "")
	var g struct{ ID, Token string }
	_ = json.Unmarshal([]byte(body), &g)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dial := func(query string) *websocket.Conn {
		c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/games/"+g.ID+"/ws"+query, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.CloseNow() })
		return c
	}
	host, stranger := dial("?token="+g.Token), dial("")
	frame := func(c *websocket.Conn) []string {
		var m struct{ Position string }
		if err := wsjson.Read(ctx, c, &m); err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.Split(m.Position, ";")[4], "/")
	}
	frame(host)
	frame(stranger) // the first frames; reading them proves both are subscribed

	cur, _ := svc.Get(ctx, g.ID)
	svc.Hub().Publish(cur) // an update, carrying the raw position
	if h := frame(host); strings.HasPrefix(h[0], "#") || !strings.HasPrefix(h[1], "#") {
		t.Fatalf("host's update: %v", h)
	}
	for _, h := range frame(stranger) {
		if !strings.HasPrefix(h, "#") {
			t.Fatal(fmt.Sprint("stranger's update showed a hand: ", h))
		}
	}
}

// Connect Four is a two-seat game like checkers: the host drops a disc and the AI answers.
func TestConnectFourPlaysAgainstTheAI(t *testing.T) {
	r := newRouter(t)
	code, body, _ := call(r, "POST", "/api/games", `{"type":"connect4","humanColor":"white"}`, "")
	var g struct {
		ID, Token string
		Turn      string
	}
	_ = json.Unmarshal([]byte(body), &g)
	if code != 201 || g.Turn != "white" {
		t.Fatalf("create: %d %s", code, body)
	}
	if code, body, _ := call(r, "POST", "/api/games/"+g.ID+"/moves", `{"move":"4"}`, "", "X-Player-Token", g.Token); code != 200 {
		t.Fatalf("move: %d %s", code, body)
	}
	if code, _, _ := call(r, "POST", "/api/games/"+g.ID+"/moves", `{"move":"9"}`, "", "X-Player-Token", g.Token); code != 400 && code != 409 {
		t.Fatalf("a column that does not exist: %d", code)
	}
	var moves int
	for i := 0; i < 50 && moves < 2; i++ { // the AI replies in the background
		time.Sleep(20 * time.Millisecond)
		_, body, _ = call(r, "GET", "/api/games/"+g.ID, "", "")
		var cur struct{ Moves []any }
		_ = json.Unmarshal([]byte(body), &cur)
		moves = len(cur.Moves)
	}
	if moves != 2 {
		t.Fatalf("expected the human's move and the AI's reply, got %d moves", moves)
	}
	alice, _ := signUp(t, r, "alice")
	if code, _, _ := call(r, "POST", "/api/queue", `{"game":"connect4"}`, alice); code >= 300 {
		t.Fatalf("joining the connect4 queue: %d", code)
	}
}

// An estates game runs through the API: the human rolls on their turn, the AIs answer in the
// background, and the position sent to the browser never carries the dice generator.
func TestEstatesPlaysAgainstTheAI(t *testing.T) {
	r := newRouter(t)
	code, body, _ := call(r, "POST", "/api/games", `{"type":"estates","humanColor":"red","opponents":2}`, "")
	var g struct {
		ID, Token, Position string
	}
	_ = json.Unmarshal([]byte(body), &g)
	if code != 201 || !strings.Contains(g.Position, `"rng":0`) {
		t.Fatalf("create: %d %s", code, body)
	}
	rolled := false
	for i := 0; i < 150 && !rolled; i++ {
		time.Sleep(20 * time.Millisecond)
		_, body, _ = call(r, "GET", "/api/games/"+g.ID, "", "", "X-Player-Token", g.Token)
		var cur struct{ Turn string }
		_ = json.Unmarshal([]byte(body), &cur)
		if cur.Turn != "red" {
			continue // the AIs are still playing
		}
		if code, body, _ := call(r, "POST", "/api/games/"+g.ID+"/moves", `{"move":"roll"}`, "", "X-Player-Token", g.Token); code != 200 {
			t.Fatalf("roll: %d %s", code, body)
		}
		rolled = true
	}
	if !rolled {
		t.Fatal("it never became the human's turn")
	}
}
