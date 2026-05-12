package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/bootstrap"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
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
	logger.Info("worker queue setup pending", "next_step", "wire asynq handlers")

	<-ctx.Done()
	logger.Info("worker stopped")
}
