package social

import (
	"context"
	"errors"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MemoryStore keeps users in a map guarded by a mutex (tests, and running without MongoDB).
type MemoryStore struct {
	mu    sync.RWMutex
	byID  map[string]*User
	byKey map[string]string // key -> id
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{byID: map[string]*User{}, byKey: map[string]string{}}
}

func (s *MemoryStore) Create(_ context.Context, u *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byKey[u.Key]; ok {
		return ErrTaken
	}
	s.byID[u.ID], s.byKey[u.Key] = u.clone(), u.ID
	return nil
}

func (s *MemoryStore) ByID(_ context.Context, id string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if u, ok := s.byID[id]; ok {
		return u.clone(), nil
	}
	return nil, ErrNoUser
}

func (s *MemoryStore) ByKey(ctx context.Context, key string) (*User, error) {
	s.mu.RLock()
	id, ok := s.byKey[key]
	s.mu.RUnlock()
	if !ok {
		return nil, ErrNoUser
	}
	return s.ByID(ctx, id)
}

func (s *MemoryStore) Update(_ context.Context, u *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byID[u.ID]; !ok {
		return ErrNoUser
	}
	s.byID[u.ID] = u.clone()
	return nil
}

// MongoStore keeps one document per user in the "users" collection.
type MongoStore struct{ users *mongo.Collection }

func NewMongoStore(ctx context.Context, db *mongo.Database) (*MongoStore, error) {
	users := db.Collection("users")
	_, err := users.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "key", Value: 1}}, Options: options.Index().SetUnique(true)})
	return &MongoStore{users: users}, err
}

func (s *MongoStore) Create(ctx context.Context, u *User) error {
	_, err := s.users.InsertOne(ctx, u)
	if mongo.IsDuplicateKeyError(err) {
		return ErrTaken
	}
	return err
}

func (s *MongoStore) one(ctx context.Context, filter bson.M) (*User, error) {
	var u User
	err := s.users.FindOne(ctx, filter).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNoUser
	}
	return &u, err
}

func (s *MongoStore) ByID(ctx context.Context, id string) (*User, error) {
	return s.one(ctx, bson.M{"_id": id})
}

func (s *MongoStore) ByKey(ctx context.Context, key string) (*User, error) {
	return s.one(ctx, bson.M{"key": key})
}

func (s *MongoStore) Update(ctx context.Context, u *User) error {
	res, err := s.users.ReplaceOne(ctx, bson.M{"_id": u.ID}, u)
	if err == nil && res.MatchedCount == 0 {
		return ErrNoUser
	}
	return err
}
