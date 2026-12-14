package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/HuyNguyen2305/GopherBoard/backend/internal/engine/checkers"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/game"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/matchmaker"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/social"
	"github.com/HuyNguyen2305/GopherBoard/backend/internal/store"
)

func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	svc := game.NewService(store.NewMemoryStore(), game.NewHub(), game.Config{AITimeout: 100 * time.Millisecond, MaxConcurrentAI: 2}, checkers.New(4))
	soc := social.NewService(social.NewMemoryStore(), []byte("test-secret"))
	mm := matchmaker.New(ctx, soc.Online, func(matchmaker.Pair) {})
	return NewRouter(svc, soc, mm, nil)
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
