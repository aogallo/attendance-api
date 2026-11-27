// Command api runs the local P1 API. Administrative writes remain unavailable until P2.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aogallo/attendance-api/internal/app"
	"github.com/aogallo/attendance-api/internal/httpapi"
	"github.com/aogallo/attendance-api/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() { os.Exit(run()) }
func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logger.Error("DATABASE_URL is required; see docs/development.md")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	connect, cancel := context.WithTimeout(ctx, 5*time.Second)
	pool, err := pgxpool.New(connect, databaseURL)
	if err != nil {
		cancel()
		logger.Error("database configuration invalid")
		return 1
	}
	defer pool.Close()
	err = pool.Ping(connect)
	cancel()
	if err != nil {
		logger.Error("database unavailable")
		return 1
	}
	handler, err := app.NewHandler(postgres.NewOrganizationRepository(pool), app.PendingTokenVerifier{}, app.PendingSessionVerifier{})
	if err != nil {
		logger.Error("application configuration invalid")
		return 1
	}
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: httpapi.WithRequestLogging(logger, handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	logger.Info("local API starting", "address", server.Addr, "administrative_writes", "unavailable_pending_P2")
	select {
	case err = <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly")
			return 1
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err = server.Shutdown(shutdown); err != nil {
			logger.Error("HTTP shutdown failed")
			return 1
		}
	}
	return 0
}
