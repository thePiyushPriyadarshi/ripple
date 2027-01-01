package testdb

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/thePiyushPriyadarshi/ripple/internal/platform/postgres"
	"github.com/thePiyushPriyadarshi/ripple/internal/redisx"
)

const (
	adminURL = "postgres://ripple:ripple@localhost:5432/ripple?sslmode=disable&connect_timeout=5"
	testURL  = "postgres://ripple:ripple@localhost:5432/ripple_test?sslmode=disable&connect_timeout=5"
)

// New return a pool on ripple_test database. It will create the database if it does not exist.

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to postgres failed: %v", err)
	}

	defer admin.Close(ctx)

	_, err = admin.Exec(ctx, `create database ripple_test`)
	var pgErr *pgconn.PgError

	if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == "42P04") { // Duplicate database
		t.Fatalf("create ripple_test: %v", err)
	}

	if err := postgres.Migrate(testURL); err != nil {
		t.Fatalf("migrate murmur test: %v", err)

	}

	pool, err := postgres.Connect(ctx, testURL, 0)

	if err != nil {
		t.Fatalf("connect to murmur_test: %v", err)
	}

	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `truncate users, posts, follows, jobs restart identity`); err != nil {
		t.Fatalf("empty the tables: %v", err)
	}

	return pool

}

func Redis(t *testing.T) *redis.Client {
	t.Helper()
	ctx := context.Background()
	rdb, err := redisx.Connect(ctx, "redis://localhost:6379/1")
	if err != nil {
		t.Fatalf("connect to redis: %v", err)
	}
	t.Cleanup(func() { rdb.Close() })

	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatalf("empty redis database 1: %v", err)
	}
	return rdb
}
