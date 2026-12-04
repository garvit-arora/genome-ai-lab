// Package mongostore owns the target MongoDB operational connection.
// It does not silently fall back to the legacy PostgreSQL store.
package mongostore

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var (
	ErrUnconfigured = errors.New("MongoDB URI is not configured")
	ErrPlaceholder  = errors.New("MongoDB URI still contains a placeholder")
	ErrUnavailable  = errors.New("MongoDB is unavailable")
)

type Store struct {
	client   *mongo.Client
	database *mongo.Database
}

// Open verifies the primary before returning. Errors deliberately omit the URI,
// which may contain credentials.
func Open(ctx context.Context, uri, database string) (*Store, error) {
	if strings.TrimSpace(uri) == "" {
		return nil, ErrUnconfigured
	}
	if strings.ContainsAny(uri, "<>") {
		return nil, ErrPlaceholder
	}
	if !strings.HasPrefix(uri, "mongodb://") && !strings.HasPrefix(uri, "mongodb+srv://") {
		return nil, errors.New("MongoDB URI must use mongodb:// or mongodb+srv://")
	}
	if database == "" || strings.ContainsAny(database, " /\\.$\x00") {
		return nil, errors.New("invalid MongoDB database name")
	}
	client, err := mongo.Connect(options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(options.ServerAPI(options.ServerAPIVersion1)))
	if err != nil {
		return nil, ErrUnavailable
	}
	pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, ErrUnavailable
	}
	return &Store{client: client, database: client.Database(database)}, nil
}

func (s *Store) Database() *mongo.Database { return s.database }

func (s *Store) Close(ctx context.Context) error { return s.client.Disconnect(ctx) }
