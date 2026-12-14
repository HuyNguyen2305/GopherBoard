package social

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newSvc() *Service { return NewService(NewMemoryStore(), []byte("test-secret")) }

func TestRegisterLoginAndSession(t *testing.T) {
	s, ctx := newSvc(), context.Background()
	u, err := s.Register(ctx, "Huy_1", "hunter22")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Register(ctx, "huy_1", "another1"); !errors.Is(err, ErrTaken) {
		t.Fatalf("usernames are unique ignoring case: %v", err)
	}
	if _, err := s.Register(ctx, "a b", "hunter22"); !errors.Is(err, ErrBadName) {
		t.Fatalf("%v", err)
	}
	if _, err := s.Register(ctx, "someone", "123"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("%v", err)
	}
	if _, err := s.Login(ctx, "huy_1", "wrong-pass"); !errors.Is(err, ErrBadLogin) {
		t.Fatalf("%v", err)
	}
	if got, err := s.Login(ctx, "HUY_1", "hunter22"); err != nil || got.ID != u.ID {
		t.Fatalf("login: %v", err)
	}
	tok := s.NewSession(u.ID)
	if id, ok := s.UserFromSession(tok); !ok || id != u.ID {
		t.Fatal("a fresh session should verify")
	}
	if _, ok := s.UserFromSession(tok + "0"); ok {
		t.Fatal("a tampered session verified")
	}
	if _, ok := NewService(NewMemoryStore(), []byte("other")).UserFromSession(tok); ok {
		t.Fatal("a session signed with another secret verified")
	}
}

func TestFriendRequestsAndInvites(t *testing.T) {
	s, ctx := newSvc(), context.Background()
	a, _ := s.Register(ctx, "huy", "password1")
	b, _ := s.Register(ctx, "mai", "password1")
	events, stop := s.Subscribe(b.ID)
	defer stop()

	if err := s.Request(ctx, a.ID, "huy"); !errors.Is(err, ErrSelf) {
		t.Fatalf("%v", err)
	}
	if err := s.Request(ctx, a.ID, "nobody"); !errors.Is(err, ErrNoUser) {
		t.Fatalf("%v", err)
	}
	if err := s.Request(ctx, a.ID, "MAI"); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-events:
		if e.Type != "changed" {
			t.Fatalf("event %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("the invitee heard nothing")
	}
	if err := s.Request(ctx, a.ID, "mai"); !errors.Is(err, ErrAlready) {
		t.Fatalf("asking twice: %v", err)
	}
	if s.AreFriends(ctx, a.ID, b.ID) {
		t.Fatal("friends before accepting")
	}
	if me, _ := s.Me(ctx, b.ID); len(me.Requests) != 1 || me.Requests[0].Username != "huy" {
		t.Fatalf("requests: %+v", me.Requests)
	}
	if err := s.Respond(ctx, b.ID, a.ID, true); err != nil {
		t.Fatal(err)
	}
	if !s.AreFriends(ctx, a.ID, b.ID) || !s.AreFriends(ctx, b.ID, a.ID) {
		t.Fatal("friendship should be mutual")
	}
	// Invitations: delivered to the friend's list, taken exactly once.
	if err := s.AddInvite(ctx, b.ID, Invite{GameID: "g1", Type: "chess", FromID: a.ID, FromName: "huy"}); err != nil {
		t.Fatal(err)
	}
	if me, _ := s.Me(ctx, b.ID); len(me.Invites) != 1 {
		t.Fatalf("invites: %+v", me.Invites)
	}
	if _, err := s.TakeInvite(ctx, b.ID, "g1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TakeInvite(ctx, b.ID, "g1"); !errors.Is(err, ErrNoInvite) {
		t.Fatalf("taking twice: %v", err)
	}
	if err := s.Unfriend(ctx, a.ID, b.ID); err != nil || s.AreFriends(ctx, b.ID, a.ID) {
		t.Fatalf("unfriend: %v", err)
	}
}

// Two people asking each other at the same moment must end up friends, not lose a request.
func TestCrossingRequestsBecomeFriends(t *testing.T) {
	s, ctx := newSvc(), context.Background()
	a, _ := s.Register(ctx, "huy", "password1")
	b, _ := s.Register(ctx, "mai", "password1")
	_ = s.Request(ctx, a.ID, "mai")
	if err := s.Request(ctx, b.ID, "huy"); err != nil {
		t.Fatal(err)
	}
	if !s.AreFriends(ctx, a.ID, b.ID) {
		t.Fatal("a crossing request should count as accepting")
	}
}
