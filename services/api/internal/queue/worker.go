package queue

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
)

type SyncService interface {
	SyncLeetCodeProfile(ctx context.Context, userID string) (*profilesync.LeetCodeSyncResult, error)
	SyncCodeforcesProfile(ctx context.Context, userID string) (*profilesync.CodeforcesSyncResult, error)
	SyncCodeChefProfile(ctx context.Context, userID string) (*profilesync.CodeChefSyncResult, error)
}

type SyncWorker struct {
	repository *Repository
	sync       SyncService
	logger     *slog.Logger
	pollEvery  time.Duration
}

func NewSyncWorker(repository *Repository, syncService SyncService, logger *slog.Logger) *SyncWorker {
	if logger == nil {
		logger = slog.Default()
	}
	return &SyncWorker{
		repository: repository,
		sync:       syncService,
		logger:     logger,
		pollEvery:  5 * time.Second,
	}
}

func (w *SyncWorker) Run(ctx context.Context) {
	if w == nil || w.repository == nil || w.sync == nil {
		if w != nil && w.logger != nil {
			w.logger.Info("sync worker disabled", "reason", "dependencies are not configured")
		}
		<-ctx.Done()
		return
	}

	ticker := time.NewTicker(w.pollEvery)
	defer ticker.Stop()
	w.logger.Info("sync worker started", "poll_every", w.pollEvery.String())

	for {
		w.drain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *SyncWorker) drain(ctx context.Context) {
	for {
		if err := ctx.Err(); err != nil {
			return
		}
		processed, err := w.processOne(ctx)
		if err != nil {
			w.logger.Error("sync worker failed to process job", "error", err)
			return
		}
		if !processed {
			return
		}
	}
}

func (w *SyncWorker) processOne(ctx context.Context) (bool, error) {
	job, err := w.repository.ClaimNextProfileSyncJob(ctx)
	if err != nil {
		return false, err
	}
	if job == nil {
		return false, nil
	}

	w.logger.Info("profile sync job started", "jobID", job.ID, "userID", job.UserID, "platform", job.Platform, "handle", job.Handle)
	syncCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()

	err = w.syncJob(syncCtx, job)
	if err != nil {
		message := err.Error()
		if markErr := w.repository.MarkProfileSyncJobFailed(context.WithoutCancel(ctx), job.ID, message); markErr != nil {
			return true, fmt.Errorf("%w; additionally failed to mark job failed: %v", err, markErr)
		}
		w.logger.Error("profile sync job failed", "jobID", job.ID, "userID", job.UserID, "platform", job.Platform, "error", err)
		return true, nil
	}

	if err := w.repository.MarkProfileSyncJobSucceeded(context.WithoutCancel(ctx), job.ID); err != nil {
		return true, err
	}
	w.logger.Info("profile sync job completed", "jobID", job.ID, "userID", job.UserID, "platform", job.Platform)
	return true, nil
}

func (w *SyncWorker) syncJob(ctx context.Context, job *SyncJob) error {
	switch strings.ToLower(job.Platform) {
	case "leetcode":
		_, err := w.sync.SyncLeetCodeProfile(ctx, job.UserID)
		return err
	case "codeforces":
		_, err := w.sync.SyncCodeforcesProfile(ctx, job.UserID)
		return err
	case "codechef":
		_, err := w.sync.SyncCodeChefProfile(ctx, job.UserID)
		return err
	default:
		return fmt.Errorf("unsupported platform %q", job.Platform)
	}
}
