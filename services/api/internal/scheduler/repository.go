package scheduler

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

type RunSummary struct {
	ProfilesSeen   int
	ProfilesSynced int
	Failures       int
	Error          string
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) StartRun(ctx context.Context, jobName string) (string, error) {
	if r == nil || r.pool == nil {
		return "", nil
	}

	var id string
	if err := r.pool.QueryRow(ctx, `
		INSERT INTO scheduler_run_logs (
			job_name,
			status
		)
		VALUES ($1, 'running')
		RETURNING id::text
	`, jobName).Scan(&id); err != nil {
		return "", fmt.Errorf("start scheduler run log: %w", err)
	}

	return id, nil
}

func (r *Repository) FinishRun(ctx context.Context, runID string, summary RunSummary) error {
	if r == nil || r.pool == nil || runID == "" {
		return nil
	}

	status := "succeeded"
	if summary.Failures > 0 || summary.Error != "" {
		status = "failed"
	}

	_, err := r.pool.Exec(ctx, `
		UPDATE scheduler_run_logs
		SET
			status = $2,
			finished_at = now(),
			profiles_seen = $3,
			profiles_synced = $4,
			failures = $5,
			error = NULLIF($6, '')
		WHERE id = $1
	`, runID, status, summary.ProfilesSeen, summary.ProfilesSynced, summary.Failures, summary.Error)
	if err != nil {
		return fmt.Errorf("finish scheduler run log: %w", err)
	}

	return nil
}
