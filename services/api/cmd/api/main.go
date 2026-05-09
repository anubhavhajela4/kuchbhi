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

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/bootstrap"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db/generated"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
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
	if cfg.JWTSecret == "" {
		logger.Error("JWT_SECRET is required")
		os.Exit(1)
	}

	// Initialize Database Pool
	dbPool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Initialize Services and Middleware
	queries := generated.New(dbPool)
	profilesService := profiles.NewService(queries)
	authProvider := auth.NewProvider(cfg.JWTSecret)

	// Email sender — nil means mock mode (OTP printed to terminal)
	var emailSender *auth.EmailSender
	if cfg.SMTPEmail != "" && cfg.SMTPPassword != "" {
		emailSender = auth.NewEmailSender(cfg.SMTPEmail, cfg.SMTPPassword)
	}

	authService := auth.NewService(queries, authProvider, emailSender)
	oauthService := auth.NewOAuthService(cfg, queries, authProvider)
	authMiddleware := auth.NewMiddleware(cfg.JWTSecret)

	httpServer := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.NewRouter(server.Dependencies{
			Logger:          logger,
			Config:          cfg,
			AuthMiddleware:  authMiddleware,
			AuthService:     authService,
			OAuthService:    oauthService,
			ProfilesService: profilesService,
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
