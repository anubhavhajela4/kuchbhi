package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/bootstrap"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/planner"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/queue"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/scheduler"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
)

func main() {
	if err := bootstrap.LoadEnv(); err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	logger.Info("worker starting", "env", cfg.Env, "redis_addr", cfg.RedisAddr)

	dbCtx, dbCancel := context.WithTimeout(ctx, 5*time.Second)
	defer dbCancel()

	dbPool, err := db.NewPool(dbCtx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	profileRepository := profiles.NewRepository(dbPool)
	syncRepository := profilesync.NewRepository(dbPool)
	analysisRepository := analysis.NewRepository(dbPool)
	plannerRepository := planner.NewRepository(dbPool)
	syncQueueRepository := queue.NewRepository(dbPool)
	schedulerRepository := scheduler.NewRepository(dbPool)

	var coachProvider analysis.CoachProvider
	if cfg.OpenRouterAPIKey != "" {
		coachProvider = analysis.NewOpenRouterCoachProvider(cfg.OpenRouterAPIKey, cfg.AIModel, nil)
	}

	leetcodeClient := leetcode.NewClient(nil)
	codeforcesClient := codeforces.NewClient(nil)
	codechefClient := codechef.NewClient(nil)
	codechefClient.SetProblemRatingEnrichmentEnabled(cfg.CodeChefDifficultyEnrichmentEnabled)

	analysisService := analysis.NewService(analysisRepository, coachProvider).WithLogger(logger)
	plannerService := planner.NewService(analysisService, plannerRepository)
	syncService := profilesync.NewService(profileRepository, syncRepository, leetcodeClient, codeforcesClient, codechefClient)
	syncWorker := queue.NewSyncWorker(syncQueueRepository, syncService, logger)

	dailyScheduler := scheduler.NewService(scheduler.Config{
		Enabled:    cfg.DailySchedulerEnabled,
		TimeOfDay:  cfg.DailySchedulerTime,
		Location:   cfg.DailySchedulerLocation,
		RunOnStart: cfg.DailySchedulerRunOnStart,
	}, logger, schedulerRepository, profileRepository, syncService, plannerService)

	go syncWorker.Run(ctx)
	go dailyScheduler.Run(ctx)

	<-ctx.Done()
	logger.Info("worker stopped")
}
