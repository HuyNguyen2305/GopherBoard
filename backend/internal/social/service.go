package social

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	pbkdf2Rounds = 120_000
	sessionLife  = 30 * 24 * time.Hour
)

// Event is what a signed-in browser hears on its stream.
type Event struct {
	Type   string `json:"type"` // "changed": reload /api/me; "match": a game was found
	GameID string `json:"gameId,omitempty"`
}

// Person is another user as a friend list shows them.
type Person struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Online   bool   `json:"online"`
}

// Me is everything the header needs about the signed-in user.
type Me struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Friends  []Person `json:"friends"`
	Requests []Person `json:"requests"`
	Invites  []Invite `json:"invites"`
}

// Service is safe for concurrent use. One mutex serialises every change to the
// social graph, which keeps two people accepting each other's requests at the
// same moment from losing an update (fine for one server process).
type Service struct {
	store  Store
	secret []byte
	mu     sync.Mutex

	subMu sync.Mutex
	subs  map[string]map[chan Event]struct{} // user id -> open event streams
}

func NewService(st Store, secret []byte) *Service {
	return &Service{store: st, secret: secret, subs: map[string]map[chan Event]struct{}{}}
}

func hashPassword(pass string, salt []byte) []byte {
	h, _ := pbkdf2.Key(sha256.New, pass, salt, pbkdf2Rounds, 32) // only errors on a bad key length
	return h
}

func (s *Service) Register(ctx context.Context, name, pass string) (*User, error) {
	if !nameRE.MatchString(name) {
		return nil, ErrBadName
	}
	if len(pass) < 6 || len(pass) > 200 {
		return nil, ErrBadPassword
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	u := &User{
		ID: bson.NewObjectID().Hex(), Username: name, Key: strings.ToLower(name),
		Salt: salt, Hash: hashPassword(pass, salt),
		Friends: []string{}, Requests: []string{}, Invites: []Invite{}, CreatedAt: time.Now().UTC(),
	}
	if err := s.store.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Login(ctx context.Context, name, pass string) (*User, error) {
	u, err := s.store.ByKey(ctx, strings.ToLower(name))
	if err != nil {
		hashPassword(pass, make([]byte, 16)) // spend the same time whether or not the user exists
		return nil, ErrBadLogin
	}
	if subtle.ConstantTimeCompare(hashPassword(pass, u.Salt), u.Hash) != 1 {
		return nil, ErrBadLogin
	}
	return u, nil
}

// ---- sessions: "<id>.<expiry>.<hmac>", signed, so the server stores nothing ----

func (s *Service) sign(payload string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}

func (s *Service) NewSession(userID string) string {
	p := userID + "." + strconv.FormatInt(time.Now().Add(sessionLife).Unix(), 10)
	return p + "." + s.sign(p)
}

// UserFromSession returns the user id a valid, unexpired cookie value names.
func (s *Service) UserFromSession(v string) (string, bool) {
	i := strings.LastIndex(v, ".")
	if i < 0 || !hmac.Equal([]byte(s.sign(v[:i])), []byte(v[i+1:])) {
		return "", false
	}
	id, exp, ok := strings.Cut(v[:i], ".")
	n, err := strconv.ParseInt(exp, 10, 64)
	return id, ok && err == nil && time.Now().Unix() < n
}

// ---- reading ----

func (s *Service) person(ctx context.Context, id string) (Person, bool) {
	u, err := s.store.ByID(ctx, id)
	if err != nil {
		return Person{}, false
	}
	return Person{ID: u.ID, Username: u.Username, Online: s.Online(u.ID)}, true
}

func (s *Service) people(ctx context.Context, ids []string) []Person {
	out := []Person{}
	for _, id := range ids {
		if p, ok := s.person(ctx, id); ok {
			out = append(out, p)
		}
	}
	return out
}

func (s *Service) Me(ctx context.Context, id string) (*Me, error) {
	u, err := s.store.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Me{ID: u.ID, Username: u.Username, Friends: s.people(ctx, u.Friends), Requests: s.people(ctx, u.Requests), Invites: u.Invites}, nil
}

func (s *Service) User(ctx context.Context, id string) (*User, error) { return s.store.ByID(ctx, id) }

func (s *Service) AreFriends(ctx context.Context, a, b string) bool {
	u, err := s.store.ByID(ctx, a)
	return err == nil && slices.Contains(u.Friends, b)
}

// ---- friends ----

// Request asks the user called `name` to be friends. If they had already asked
// you, that counts as saying yes.
func (s *Service) Request(ctx context.Context, from, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	me, err := s.store.ByID(ctx, from)
	if err != nil {
		return err
	}
	them, err := s.store.ByKey(ctx, strings.ToLower(name))
	if err != nil {
		return ErrNoUser
	}
	switch {
	case them.ID == me.ID:
		return ErrSelf
	case slices.Contains(me.Friends, them.ID), slices.Contains(them.Requests, me.ID):
		return ErrAlready
	case slices.Contains(me.Requests, them.ID):
		return s.befriend(ctx, me, them)
	}
	them.Requests = append(them.Requests, me.ID)
	if err := s.store.Update(ctx, them); err != nil {
		return err
	}
	s.Notify(them.ID, Event{Type: "changed"})
	return nil
}

// Respond answers a friend request (accept or decline).
func (s *Service) Respond(ctx context.Context, me, from string, accept bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.store.ByID(ctx, me)
	if err != nil {
		return err
	}
	if !slices.Contains(u.Requests, from) {
		return ErrNoRequest
	}
	other, err := s.store.ByID(ctx, from)
	if err != nil {
		return err
	}
	if accept {
		return s.befriend(ctx, u, other)
	}
	u.Requests = slices.DeleteFunc(u.Requests, func(x string) bool { return x == from })
	return s.store.Update(ctx, u)
}

// befriend makes a and b friends and clears any request between them. Callers hold s.mu.
func (s *Service) befriend(ctx context.Context, a, b *User) error {
	for _, p := range [][2]*User{{a, b}, {b, a}} {
		u, other := p[0], p[1]
		u.Requests = slices.DeleteFunc(u.Requests, func(x string) bool { return x == other.ID })
		if !slices.Contains(u.Friends, other.ID) {
			u.Friends = append(u.Friends, other.ID)
		}
		if err := s.store.Update(ctx, u); err != nil {
			return err
		}
		s.Notify(u.ID, Event{Type: "changed"})
	}
	return nil
}

func (s *Service) Unfriend(ctx context.Context, me, friend string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range [][2]string{{me, friend}, {friend, me}} {
		u, err := s.store.ByID(ctx, p[0])
		if err != nil {
			return err
		}
		u.Friends = slices.DeleteFunc(u.Friends, func(x string) bool { return x == p[1] })
		if err := s.store.Update(ctx, u); err != nil {
			return err
		}
		s.Notify(u.ID, Event{Type: "changed"})
	}
	return nil
}

// ---- game invitations ----

func (s *Service) AddInvite(ctx context.Context, to string, inv Invite) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.store.ByID(ctx, to)
	if err != nil {
		return err
	}
	u.Invites = append(slices.DeleteFunc(u.Invites, func(i Invite) bool { return i.GameID == inv.GameID }), inv)
	if err := s.store.Update(ctx, u); err != nil {
		return err
	}
	s.Notify(to, Event{Type: "changed"})
	return nil
}

// TakeInvite removes and returns the invitation to a game.
func (s *Service) TakeInvite(ctx context.Context, to, gameID string) (Invite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.store.ByID(ctx, to)
	if err != nil {
		return Invite{}, err
	}
	i := slices.IndexFunc(u.Invites, func(i Invite) bool { return i.GameID == gameID })
	if i < 0 {
		return Invite{}, ErrNoInvite
	}
	inv := u.Invites[i]
	u.Invites = slices.Delete(u.Invites, i, i+1)
	if err := s.store.Update(ctx, u); err != nil {
		return Invite{}, err
	}
	s.Notify(to, Event{Type: "changed"})
	return inv, nil
}

// ---- event streams: one per open browser tab ----

// Subscribe returns a stream of events for a user and a function that closes it.
func (s *Service) Subscribe(id string) (<-chan Event, func()) {
	ch := make(chan Event, 8)
	s.subMu.Lock()
	if s.subs[id] == nil {
		s.subs[id] = map[chan Event]struct{}{}
	}
	s.subs[id][ch] = struct{}{}
	s.subMu.Unlock()
	return ch, func() {
		s.subMu.Lock()
		delete(s.subs[id], ch)
		if len(s.subs[id]) == 0 {
			delete(s.subs, id)
		}
		s.subMu.Unlock()
	}
}

// Notify tells every open tab of a user. A slow tab misses events rather than
// blocking the sender; it reloads /api/me when the next one arrives.
func (s *Service) Notify(id string, e Event) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subs[id] {
		select {
		case ch <- e:
		default:
		}
	}
}

// Online reports whether the user has a tab open.
func (s *Service) Online(id string) bool {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	return len(s.subs[id]) > 0
}
