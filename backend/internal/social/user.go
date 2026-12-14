// Package social holds accounts, friends and invitations. A person signs up
// with a username and password, adds friends by request and acceptance, and
// receives game invitations; everything they need to see lands in their
// header through a per-user event stream.
package social

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"time"
)

var (
	ErrTaken       = errors.New("that username is taken")
	ErrNoUser      = errors.New("no such user")
	ErrBadLogin    = errors.New("wrong username or password")
	ErrBadName     = errors.New("usernames are 3 to 20 letters, digits or underscores")
	ErrBadPassword = errors.New("passwords need at least 6 characters")
	ErrSelf        = errors.New("that is you")
	ErrAlready     = errors.New("already friends, or a request is waiting")
	ErrNoRequest   = errors.New("no such friend request")
	ErrNotFriends  = errors.New("you can only invite friends")
	ErrNoInvite    = errors.New("no such invitation")
)

var nameRE = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// Invite asks a user to take a seat in a game that is waiting for them.
type Invite struct {
	GameID   string    `bson:"gameId" json:"gameId"`
	Type     string    `bson:"type" json:"type"`
	FromID   string    `bson:"fromId" json:"fromId"`
	FromName string    `bson:"fromName" json:"fromName"`
	At       time.Time `bson:"at" json:"at"`
}

// User is one account. Friend lists live on the user so one document holds
// everything the header needs.
type User struct {
	ID        string    `bson:"_id" json:"id"`
	Username  string    `bson:"username" json:"username"`
	Key       string    `bson:"key" json:"-"` // lower-case username: the unique key
	Salt      []byte    `bson:"salt" json:"-"`
	Hash      []byte    `bson:"hash" json:"-"`
	Friends   []string  `bson:"friends" json:"-"`
	Requests  []string  `bson:"requests" json:"-"` // friend requests waiting for this user's answer
	Invites   []Invite  `bson:"invites" json:"-"`
	CreatedAt time.Time `bson:"createdAt" json:"-"`
}

func (u *User) clone() *User {
	c := *u
	c.Friends = slices.Clone(u.Friends)
	c.Requests = slices.Clone(u.Requests)
	c.Invites = slices.Clone(u.Invites)
	return &c
}

// Store is implemented by MemoryStore and MongoStore.
type Store interface {
	Create(ctx context.Context, u *User) error // ErrTaken if the key exists
	ByID(ctx context.Context, id string) (*User, error)
	ByKey(ctx context.Context, key string) (*User, error)
	Update(ctx context.Context, u *User) error
}
