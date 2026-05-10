package profiles

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) EnsureUser(ctx context.Context, userID string, email string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email)
		VALUES ($1, $2)
		ON CONFLICT (id)
		DO UPDATE SET
			email = EXCLUDED.email,
			updated_at = now()
	`, userID, email)
	if err != nil {
		return fmt.Errorf("ensure user: %w", err)
	}

	return nil
}

func (r *Repository) ListConnectedProfilesByUser(ctx context.Context, userID string) ([]ConnectedProfile, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
		FROM connected_profiles
		WHERE user_id = $1
		ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list connected profiles: %w", err)
	}
	defer rows.Close()

	var result []ConnectedProfile
	for rows.Next() {
		profile, err := scanConnectedProfile(rows)
		if err != nil {
			return nil, fmt.Errorf("scan connected profile: %w", err)
		}
		result = append(result, *profile)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate connected profiles: %w", err)
	}

	return result, nil
}

func (r *Repository) UpsertConnectedProfile(ctx context.Context, userID string, platform string, handle string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO connected_profiles (
			user_id,
			platform,
			handle,
			status,
			data_confidence
		)
		VALUES ($1, $2, $3, 'pending', 'low')
		ON CONFLICT (user_id, platform)
		DO UPDATE SET
			handle = EXCLUDED.handle,
			status = 'pending',
			data_confidence = 'low',
			last_synced_at = NULL,
			last_error = NULL,
			updated_at = now()
		RETURNING
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
	`, userID, platform, handle)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		return nil, fmt.Errorf("upsert connected profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) CreateLeetCodeProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO connected_profiles (
			user_id,
			platform,
			handle,
			status,
			data_confidence
		)
		VALUES ($1, 'leetcode', $2, 'pending', 'low')
		RETURNING
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
	`, userID, handle)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrLeetCodeProfileExists
		}

		return nil, fmt.Errorf("create leetcode profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) GetLeetCodeProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
		FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'leetcode'
	`, userID)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeetCodeProfileMissing
		}

		return nil, fmt.Errorf("get leetcode profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) UpdateLeetCodeProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE connected_profiles
		SET
			handle = $2,
			status = 'pending',
			data_confidence = 'low',
			last_synced_at = NULL,
			last_error = NULL,
			updated_at = now()
		WHERE user_id = $1
			AND platform = 'leetcode'
		RETURNING
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
	`, userID, handle)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeetCodeProfileMissing
		}

		return nil, fmt.Errorf("update leetcode profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) DeleteLeetCodeProfile(ctx context.Context, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'leetcode'
	`, userID)
	if err != nil {
		return fmt.Errorf("delete leetcode profile: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrLeetCodeProfileMissing
	}

	return nil
}

func (r *Repository) MarkProfileSyncing(ctx context.Context, profileID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE connected_profiles
		SET
			status = 'syncing',
			last_error = NULL,
			updated_at = now()
		WHERE id = $1
	`, profileID)
	if err != nil {
		return fmt.Errorf("mark profile syncing: %w", err)
	}

	return nil
}

func (r *Repository) MarkProfileFailed(ctx context.Context, profileID string, message string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE connected_profiles
		SET
			status = 'failed',
			last_error = $2,
			updated_at = now()
		WHERE id = $1
	`, profileID, message)
	if err != nil {
		return fmt.Errorf("mark profile failed: %w", err)
	}

	return nil
}

type connectedProfileScanner interface {
	Scan(dest ...any) error
}

func scanConnectedProfile(row connectedProfileScanner) (*ConnectedProfile, error) {
	var profile ConnectedProfile
	if err := row.Scan(
		&profile.ID,
		&profile.UserID,
		&profile.Platform,
		&profile.Handle,
		&profile.Status,
		&profile.DataConfidence,
		&profile.LastSyncedAt,
		&profile.LastError,
	); err != nil {
		return nil, err
	}

	return &profile, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}

	return *value
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}
