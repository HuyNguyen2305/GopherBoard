package store

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoStore keeps one document per game in the "games" collection. The
// driver's client is safe for concurrent use, so one client serves every
// request goroutine.
type MongoStore struct {
	client *mongo.Client
	games  *mongo.Collection
}

func NewMongoStore(ctx context.Context, uri, dbName string) (*MongoStore, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	games := client.Database(dbName).Collection("games")
	_, err = games.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "updatedAt", Value: -1}}})
	if err != nil {
		return nil, fmt.Errorf("mongo index: %w", err)
	}
	return &MongoStore{client: client, games: games}, nil
}

// Database lets other stores (accounts) share the connection.
func (s *MongoStore) Database() *mongo.Database { return s.games.Database() }

func (s *MongoStore) Close(ctx context.Context) error { return s.client.Disconnect(ctx) }

func (s *MongoStore) Create(ctx context.Context, g *Game) error {
	_, err := s.games.InsertOne(ctx, g)
	return err
}

func (s *MongoStore) Get(ctx context.Context, id string) (*Game, error) {
	var g Game
	err := s.games.FindOne(ctx, bson.M{"_id": id}).Decode(&g)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	return &g, err
}

func (s *MongoStore) Update(ctx context.Context, g *Game) error {
	res, err := s.games.ReplaceOne(ctx, bson.M{"_id": g.ID}, g)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MongoStore) List(ctx context.Context, limit int) ([]*Game, error) {
	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetLimit(int64(limit))
	cur, err := s.games.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	var out []*Game
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
