package profiles

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
	username := strings.TrimSpace(strings.SplitN(strings.TrimSpace(email), "@", 2)[0])
	if username == "" {
		username = "user"
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email, username)
		VALUES ($1, $2, $3)
		ON CONFLICT (id)
		DO UPDATE SET
			email = EXCLUDED.email,
			username = COALESCE(NULLIF(users.username, ''), EXCLUDED.username),
			updated_at = now()
	`, userID, email, username)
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

func (r *Repository) ListConnectedProfiles(ctx context.Context) ([]ConnectedProfile, error) {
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
		ORDER BY user_id ASC, platform ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list all connected profiles: %w", err)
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
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin leetcode profile update: %w", err)
	}
	defer tx.Rollback(ctx)

	var profileID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'leetcode'
	`, userID).Scan(&profileID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLeetCodeProfileMissing
		}

		return nil, fmt.Errorf("find leetcode profile for update: %w", err)
	}

	if err := clearProfileData(ctx, tx, profileID); err != nil {
		return nil, err
	}

	row := tx.QueryRow(ctx, `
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
		return nil, fmt.Errorf("update leetcode profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit leetcode profile update: %w", err)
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

func (r *Repository) CreateCodeforcesProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO connected_profiles (
			user_id,
			platform,
			handle,
			status,
			data_confidence
		)
		VALUES ($1, 'codeforces', $2, 'pending', 'low')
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
			return nil, ErrCodeforcesProfileExists
		}

		return nil, fmt.Errorf("create codeforces profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) GetCodeforcesProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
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
			AND platform = 'codeforces'
	`, userID)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCodeforcesProfileMissing
		}

		return nil, fmt.Errorf("get codeforces profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) UpdateCodeforcesProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin codeforces profile update: %w", err)
	}
	defer tx.Rollback(ctx)

	var profileID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'codeforces'
	`, userID).Scan(&profileID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCodeforcesProfileMissing
		}

		return nil, fmt.Errorf("find codeforces profile for update: %w", err)
	}

	if err := clearProfileData(ctx, tx, profileID); err != nil {
		return nil, err
	}

	row := tx.QueryRow(ctx, `
		UPDATE connected_profiles
		SET
			handle = $2,
			status = 'pending',
			data_confidence = 'low',
			last_synced_at = NULL,
			last_error = NULL,
			updated_at = now()
		WHERE user_id = $1
			AND platform = 'codeforces'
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
		return nil, fmt.Errorf("update codeforces profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit codeforces profile update: %w", err)
	}

	return profile, nil
}

func (r *Repository) DeleteCodeforcesProfile(ctx context.Context, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'codeforces'
	`, userID)
	if err != nil {
		return fmt.Errorf("delete codeforces profile: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrCodeforcesProfileMissing
	}

	return nil
}

func (r *Repository) CreateCodeChefProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO connected_profiles (
			user_id,
			platform,
			handle,
			status,
			data_confidence
		)
		VALUES ($1, 'codechef', $2, 'pending', 'low')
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
			return nil, ErrCodeChefProfileExists
		}

		return nil, fmt.Errorf("create codechef profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) GetCodeChefProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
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
			AND platform = 'codechef'
	`, userID)

	profile, err := scanConnectedProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCodeChefProfileMissing
		}

		return nil, fmt.Errorf("get codechef profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) UpdateCodeChefProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin codechef profile update: %w", err)
	}
	defer tx.Rollback(ctx)

	var profileID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'codechef'
	`, userID).Scan(&profileID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCodeChefProfileMissing
		}

		return nil, fmt.Errorf("find codechef profile for update: %w", err)
	}

	if err := clearProfileData(ctx, tx, profileID); err != nil {
		return nil, err
	}

	row := tx.QueryRow(ctx, `
		UPDATE connected_profiles
		SET
			handle = $2,
			status = 'pending',
			data_confidence = 'low',
			last_synced_at = NULL,
			last_error = NULL,
			updated_at = now()
		WHERE user_id = $1
			AND platform = 'codechef'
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
		return nil, fmt.Errorf("update codechef profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit codechef profile update: %w", err)
	}

	return profile, nil
}

func (r *Repository) DeleteCodeChefProfile(ctx context.Context, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM connected_profiles
		WHERE user_id = $1
			AND platform = 'codechef'
	`, userID)
	if err != nil {
		return fmt.Errorf("delete codechef profile: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrCodeChefProfileMissing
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

func clearProfileData(ctx context.Context, tx pgx.Tx, profileID string) error {
	statements := []struct {
		name  string
		query string
	}{
		{
			name:  "platform profile stats",
			query: "DELETE FROM platform_profile_stats WHERE connected_profile_id = $1",
		},
		{
			name:  "platform activity summaries",
			query: "DELETE FROM platform_activity_summaries WHERE connected_profile_id = $1",
		},
		{
			name:  "submissions",
			query: "DELETE FROM submissions WHERE connected_profile_id = $1",
		},
		{
			name:  "rating events",
			query: "DELETE FROM rating_events WHERE connected_profile_id = $1",
		},
		{
			name:  "raw snapshots",
			query: "DELETE FROM raw_snapshots WHERE connected_profile_id = $1",
		},
	}

	for _, statement := range statements {
		if _, err := tx.Exec(ctx, statement.query, profileID); err != nil {
			return fmt.Errorf("clear profile %s: %w", statement.name, err)
		}
	}

	return nil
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
