package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/thePiyushPriyadarshi/ripple/internal/feed"
	"github.com/thePiyushPriyadarshi/ripple/internal/platform/postgres"
	"github.com/thePiyushPriyadarshi/ripple/internal/posts"
	"github.com/thePiyushPriyadarshi/ripple/internal/redisx"
	"github.com/thePiyushPriyadarshi/ripple/internal/timeline"
	"github.com/thePiyushPriyadarshi/ripple/internal/users"
)

func main() {

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("ripple stopped", "error", err)
		os.Exit(1)
	}

}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	url := os.Getenv("DATABASE_URL")

	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}

	addr := cmp.Or(os.Getenv("ADDR"), ":8081")

	pool, err := postgres.Connect(ctx, url)

	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}

	defer pool.Close()

	if err := postgres.Migrate(url); err != nil {
		return fmt.Errorf("migrate : %w", err)
	}

	rdb, err := redisx.Connect(ctx, os.Getenv("REDIS_URL"))
	if err != nil {
		return fmt.Errorf("connect to  redis: %w", err)
	}
	defer rdb.Close()
	big, err := strconv.Atoi(cmp.Or(os.Getenv("BIG_ACCOUNT"), "10000"))
	if err != nil {
		return fmt.Errorf("BIG_ACCOUNT : %w", err)
	}

	timeline := timeline.New(pool, rdb, big)

	mux := http.NewServeMux()

	u := users.New(pool, timeline)
	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /users/{handle}/follow", u.Auth(u.Follow))
	mux.HandleFunc("DELETE /users/{handle}/follow", u.Auth(u.UnFollow))

	p := posts.New(pool, timeline)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("GET /users/{handle}/posts", p.List)

	f := feed.New(pool, timeline)
	mux.HandleFunc("GET /feed", u.Auth(f.List))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	errc := make(chan error, 1)

	go func() {
		errc <- srv.ListenAndServe()
	}()

	slog.Info("Listening", "addr", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		stop()
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()
	return srv.Shutdown(shutdownCtx)

}
