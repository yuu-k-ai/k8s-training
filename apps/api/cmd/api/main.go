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

	"github.com/jackc/pgx/v5/pgxpool"

	"gcp-platform-lab/api/internal/auth"
	"gcp-platform-lab/api/internal/config"
	"gcp-platform-lab/api/internal/handler"
	"gcp-platform-lab/api/internal/repository"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// --- DB接続 (pgxpool) ---
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to create db pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := waitForDB(ctx, pool); err != nil {
		slog.Error("database not reachable", "error", err)
		os.Exit(1)
	}

	// --- マイグレーション (embed済みSQLを起動時に適用) ---
	if err := repository.Migrate(cfg.DatabaseURL); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")

	// --- OIDC (Keycloak) トークン検証器 ---
	verifier, err := auth.NewVerifier(ctx, cfg.OIDCIssuer, cfg.OIDCInternalURL)
	if err != nil {
		slog.Error("failed to init oidc verifier", "error", err)
		os.Exit(1)
	}
	slog.Info("oidc verifier ready", "issuer", cfg.OIDCIssuer)

	// --- ルーター組み立て ---
	repo := repository.NewTaskRepository(pool)
	r := handler.NewRouter(repo, verifier, cfg.CORSAllowedOrigin)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("api listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

// waitForDB はコンテナ起動順の揺らぎを吸収するためのリトライ付きPing。
func waitForDB(ctx context.Context, pool *pgxpool.Pool) error {
	var lastErr error
	for i := 0; i < 30; i++ {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		lastErr = pool.Ping(pingCtx)
		cancel()
		if lastErr == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return lastErr
}
