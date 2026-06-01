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

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/admin"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/bootstrap"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/comparison"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/dashboard"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db/generated"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/debugduel"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/planner"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/queue"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/server"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/redis/go-redis/v9"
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

	dbCtx, dbCancel := context.WithTimeout(ctx, 5*time.Second)
	defer dbCancel()

	dbPool, err := db.NewPool(dbCtx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	queries := generated.New(dbPool)
	authProvider := auth.NewProvider(cfg.JWTSecret)
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword})

	var emailSender *auth.EmailSender
	if cfg.SMTPEmail != "" && cfg.SMTPPassword != "" {
		emailSender = auth.NewEmailSender(cfg.SMTPEmail, cfg.SMTPPassword)
	}

	authService := auth.NewService(queries, authProvider, emailSender)
	oauthService := auth.NewOAuthService(cfg, queries, authProvider)
	authMiddleware := auth.NewMiddleware(cfg.JWTSecret)

	adminRepository := admin.NewRepository(dbPool)
	adminService := admin.NewService(adminRepository)

	profileRepository := profiles.NewRepository(dbPool)
	profileService := profiles.NewService(profileRepository)
	dashboardRepository := dashboard.NewRepository(dbPool)
	dashboardService := dashboard.NewService(dashboardRepository, profileService)
	analysisRepository := analysis.NewRepository(dbPool)
	var coachProvider analysis.CoachProvider
	var compCoachProvider *comparison.AICoachProvider
	if cfg.OpenRouterAPIKey != "" {
		coachProvider = analysis.NewOpenRouterCoachProvider(cfg.OpenRouterAPIKey, cfg.AIModel, nil)
		compCoachProvider = comparison.NewAICoachProvider(cfg.OpenRouterAPIKey, cfg.AIModel, nil)
	}
	leetcodeClient := leetcode.NewClient(nil)
	codeforcesClient := codeforces.NewClient(nil)
	codechefClient := codechef.NewClient(nil)
	codechefClient.SetProblemRatingEnrichmentEnabled(cfg.CodeChefDifficultyEnrichmentEnabled)

	analysisService := analysis.NewService(analysisRepository, coachProvider).WithLogger(logger)
	plannerRepository := planner.NewRepository(dbPool)
	plannerService := planner.NewService(analysisService, plannerRepository)
	syncQueueRepository := queue.NewRepository(dbPool)

	comparisonService := comparison.NewService(analysisService, compCoachProvider, leetcodeClient, codeforcesClient, codechefClient)
	comparisonHandler := comparison.NewHandler(dbPool, comparisonService)
	debugDuelRepository := debugduel.NewRepository(dbPool, redisClient)
	debugDuelService := debugduel.NewService(debugDuelRepository, logger)
	go debugDuelService.Run(ctx)

	syncRepository := profilesync.NewRepository(dbPool)
	syncService := profilesync.NewService(profileRepository, syncRepository, leetcodeClient, codeforcesClient, codechefClient)

	httpServer := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.NewRouter(server.Dependencies{
			Admin:           adminService,
			AdminToken:      cfg.AdminToken,
			Analysis:        analysisService,
			Comparison:      comparisonHandler,
			Logger:          logger,
			Config:          cfg,
			AuthMiddleware:  authMiddleware,
			AuthService:     authService,
			AuthProvider:    authProvider,
			Dashboard:       dashboardService,
			DebugDuel:       debugDuelService,
			OAuthService:    oauthService,
			Planner:         plannerService,
			ProfilesService: profileService,
			SyncQueue:       syncQueueRepository,
			Sync:            syncService,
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
