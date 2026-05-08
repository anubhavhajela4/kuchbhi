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

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/bootstrap"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/server"
)

func main() {
	if err := bootstrap.LoadEnv(); err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Check PostgreSQL connectivity at startup.
	if err := db.CheckConnectivity(ctx, cfg.DatabaseURL); err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}

	// Initialize Codeforces client
	cfClient := codeforces.NewClient()

	httpServer := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.NewRouter(server.Dependencies{
			Logger:           logger,
			CodeforcesClient: cfClient,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api server starting", "addr", cfg.HTTPAddr, "env", cfg.Env)

		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("api server shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("api server stopped")
}