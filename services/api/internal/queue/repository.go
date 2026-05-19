package queue

import (
	"context"
	"errors"
	"fmt"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) EnqueueProfileSync(ctx context.Context, profile profiles.ConnectedProfile) (*SyncJob, error) {
	if r == nil || r.pool == nil {
		return nil, fmt.Errorf("sync queue repository is not configured")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin enqueue profile sync: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := lockConnectedProfile(ctx, tx, profile.ID); err != nil {
		return nil, err
	}

	job, err := findOpenJob(ctx, tx, profile.ID)
	if err != nil {
		return nil, err
	}
	if job == nil {
		job, err = insertSyncJob(ctx, tx, profile.ID)
		if err != nil {
			return nil, err
		}
	}

	profileStatus := "pending"
	if job.Status == "syncing" {
		profileStatus = "syncing"
	}

	if _, err := tx.Exec(ctx, `
		UPDATE connected_profiles
		SET
			status = $2,
			last_error = NULL,
			updated_at = now()
		WHERE id = $1
	`, profile.ID, profileStatus); err != nil {
		return nil, fmt.Errorf("mark profile sync queued: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit enqueue profile sync: %w", err)
	}

	job.ConnectedProfileID = profile.ID
	job.UserID = profile.UserID
	job.Platform = profile.Platform
	job.Handle = profile.Handle
	return job, nil
}

func (r *Repository) ClaimNextProfileSyncJob(ctx context.Context) (*SyncJob, error) {
	if r == nil || r.pool == nil {
		return nil, fmt.Errorf("sync queue repository is not configured")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin claim profile sync job: %w", err)
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		SELECT
			sync_jobs.id::text,
			sync_jobs.connected_profile_id::text,
			connected_profiles.user_id::text,
			connected_profiles.platform::text,
			connected_profiles.handle,
			sync_jobs.status::text,
			sync_jobs.started_at,
			sync_jobs.finished_at,
			sync_jobs.error,
			sync_jobs.created_at
		FROM sync_jobs
		INNER JOIN connected_profiles
			ON connected_profiles.id = sync_jobs.connected_profile_id
		WHERE sync_jobs.status = 'pending'
		ORDER BY sync_jobs.created_at ASC
		FOR UPDATE OF sync_jobs SKIP LOCKED
		LIMIT 1
	`)
	job, err := scanSyncJob(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("select pending profile sync job: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE sync_jobs
		SET
			status = 'syncing',
			started_at = now(),
			finished_at = NULL,
			error = NULL
		WHERE id = $1
	`, job.ID); err != nil {
		return nil, fmt.Errorf("mark profile sync job claimed: %w", err)
	}
	job.Status = "syncing"

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit claim profile sync job: %w", err)
	}

	return job, nil
}

func (r *Repository) GetProfileSyncJob(ctx context.Context, userID string, jobID string) (*SyncJob, error) {
	if r == nil || r.pool == nil {
		return nil, fmt.Errorf("sync queue repository is not configured")
	}

	row := r.pool.QueryRow(ctx, `
		SELECT
			sync_jobs.id::text,
			sync_jobs.connected_profile_id::text,
			connected_profiles.user_id::text,
			connected_profiles.platform::text,
			connected_profiles.handle,
			sync_jobs.status::text,
			sync_jobs.started_at,
			sync_jobs.finished_at,
			sync_jobs.error,
			sync_jobs.created_at
		FROM sync_jobs
		INNER JOIN connected_profiles
			ON connected_profiles.id = sync_jobs.connected_profile_id
		WHERE sync_jobs.id::text = $1
			AND connected_profiles.user_id::text = $2
	`, jobID, userID)

	job, err := scanSyncJob(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load profile sync job: %w", err)
	}

	return job, nil
}

func (r *Repository) MarkProfileSyncJobSucceeded(ctx context.Context, jobID string) error {
	if r == nil || r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE sync_jobs
		SET
			status = 'active',
			finished_at = now(),
			error = NULL
		WHERE id = $1
	`, jobID)
	if err != nil {
		return fmt.Errorf("mark profile sync job succeeded: %w", err)
	}
	return nil
}

func (r *Repository) MarkProfileSyncJobFailed(ctx context.Context, jobID string, message string) error {
	if r == nil || r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE sync_jobs
		SET
			status = 'failed',
			finished_at = now(),
			error = $2
		WHERE id = $1
	`, jobID, message)
	if err != nil {
		return fmt.Errorf("mark profile sync job failed: %w", err)
	}
	return nil
}

func lockConnectedProfile(ctx context.Context, tx pgx.Tx, connectedProfileID string) error {
	var id string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM connected_profiles
		WHERE id = $1
		FOR UPDATE
	`, connectedProfileID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("connected profile %s does not exist", connectedProfileID)
		}
		return fmt.Errorf("lock connected profile for sync enqueue: %w", err)
	}

	return nil
}

func findOpenJob(ctx context.Context, tx pgx.Tx, connectedProfileID string) (*SyncJob, error) {
	row := tx.QueryRow(ctx, `
		SELECT
			id::text,
			connected_profile_id::text,
			'' AS user_id,
			'' AS platform,
			'' AS handle,
			status::text,
			started_at,
			finished_at,
			error,
			created_at
		FROM sync_jobs
		WHERE connected_profile_id = $1
			AND status IN ('pending', 'syncing')
		ORDER BY created_at DESC
		LIMIT 1
	`, connectedProfileID)
	job, err := scanSyncJob(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find open profile sync job: %w", err)
	}
	return job, nil
}

func insertSyncJob(ctx context.Context, tx pgx.Tx, connectedProfileID string) (*SyncJob, error) {
	row := tx.QueryRow(ctx, `
		INSERT INTO sync_jobs (
			connected_profile_id,
			status
		)
		VALUES ($1, 'pending')
		RETURNING
			id::text,
			connected_profile_id::text,
			'' AS user_id,
			'' AS platform,
			'' AS handle,
			status::text,
			started_at,
			finished_at,
			error,
			created_at
	`, connectedProfileID)
	job, err := scanSyncJob(row)
	if err != nil {
		return nil, fmt.Errorf("insert profile sync job: %w", err)
	}
	return job, nil
}

type syncJobScanner interface {
	Scan(dest ...any) error
}

func scanSyncJob(row syncJobScanner) (*SyncJob, error) {
	var job SyncJob
	if err := row.Scan(
		&job.ID,
		&job.ConnectedProfileID,
		&job.UserID,
		&job.Platform,
		&job.Handle,
		&job.Status,
		&job.StartedAt,
		&job.FinishedAt,
		&job.Error,
		&job.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &job, nil
}
