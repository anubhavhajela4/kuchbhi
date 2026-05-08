package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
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

func (r *Repository) StoreLeetCodeSync(ctx context.Context, profile profiles.ConnectedProfile, data *leetcode.Profile) (*LeetCodeSyncResult, error) {
	topicStats, err := json.Marshal(data.TopicStats)
	if err != nil {
		return nil, fmt.Errorf("encode topic stats: %w", err)
	}

	languageStats, err := json.Marshal(data.LanguageStats)
	if err != nil {
		return nil, fmt.Errorf("encode language stats: %w", err)
	}

	badges, err := json.Marshal(data.Badges)
	if err != nil {
		return nil, fmt.Errorf("encode badges: %w", err)
	}

	contestRanking, err := json.Marshal(data.ContestRanking)
	if err != nil {
		return nil, fmt.Errorf("encode contest ranking: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin leetcode sync transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO raw_snapshots (
			connected_profile_id,
			source,
			payload
		)
		VALUES ($1, 'leetcode.profile', $2)
	`, profile.ID, string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store leetcode raw snapshot: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO platform_profile_stats (
			connected_profile_id,
			user_id,
			platform,
			handle,
			display_name,
			avatar_url,
			ranking,
			reputation,
			total_solved,
			easy_solved,
			medium_solved,
			hard_solved,
			topic_stats,
			language_stats,
			badges,
			contest_ranking,
			profile_payload
		)
		VALUES (
			$1, $2, 'leetcode', $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16
		)
		ON CONFLICT (connected_profile_id)
		DO UPDATE SET
			handle = EXCLUDED.handle,
			display_name = EXCLUDED.display_name,
			avatar_url = EXCLUDED.avatar_url,
			ranking = EXCLUDED.ranking,
			reputation = EXCLUDED.reputation,
			total_solved = EXCLUDED.total_solved,
			easy_solved = EXCLUDED.easy_solved,
			medium_solved = EXCLUDED.medium_solved,
			hard_solved = EXCLUDED.hard_solved,
			topic_stats = EXCLUDED.topic_stats,
			language_stats = EXCLUDED.language_stats,
			badges = EXCLUDED.badges,
			contest_ranking = EXCLUDED.contest_ranking,
			profile_payload = EXCLUDED.profile_payload,
			updated_at = now()
	`, profile.ID, profile.UserID, data.Username, nullIfEmpty(data.DisplayName), nullIfEmpty(data.AvatarURL), nullableInt(data.Ranking), nullableInt(data.Reputation), data.TotalSolved, data.EasySolved, data.MediumSolved, data.HardSolved, string(topicStats), string(languageStats), string(badges), string(contestRanking), string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store leetcode profile stats: %w", err)
	}

	storedSubmissions, err := storeRecentSubmissions(ctx, tx, profile, data.RecentSubmissions)
	if err != nil {
		return nil, err
	}

	var syncedProfile profiles.ConnectedProfile
	row := tx.QueryRow(ctx, `
		UPDATE connected_profiles
		SET
			status = 'active',
			data_confidence = 'medium',
			last_synced_at = now(),
			last_error = NULL,
			updated_at = now()
		WHERE id = $1
		RETURNING
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
	`, profile.ID)
	if err := row.Scan(
		&syncedProfile.ID,
		&syncedProfile.UserID,
		&syncedProfile.Platform,
		&syncedProfile.Handle,
		&syncedProfile.Status,
		&syncedProfile.DataConfidence,
		&syncedProfile.LastSyncedAt,
		&syncedProfile.LastError,
	); err != nil {
		return nil, fmt.Errorf("mark leetcode profile active: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit leetcode sync transaction: %w", err)
	}

	return &LeetCodeSyncResult{
		Profile:                 syncedProfile,
		TotalSolved:             data.TotalSolved,
		EasySolved:              data.EasySolved,
		MediumSolved:            data.MediumSolved,
		HardSolved:              data.HardSolved,
		TopicCount:              len(data.TopicStats),
		LanguageCount:           len(data.LanguageStats),
		RecentSubmissionsStored: storedSubmissions,
	}, nil
}

func storeRecentSubmissions(ctx context.Context, tx pgx.Tx, profile profiles.ConnectedProfile, submissions []leetcode.RecentSubmission) (int, error) {
	stored := 0

	for _, submission := range submissions {
		if submission.TitleSlug == "" || submission.Timestamp <= 0 {
			continue
		}

		var problemID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO problems (
				platform,
				external_id,
				title,
				url,
				tags
			)
			VALUES ('leetcode', $1, $2, $3, '{}')
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				title = EXCLUDED.title,
				url = EXCLUDED.url,
				updated_at = now()
			RETURNING id::text
		`, submission.TitleSlug, submission.Title, leetcodeProblemURL(submission.TitleSlug)).Scan(&problemID); err != nil {
			return stored, fmt.Errorf("upsert leetcode problem %q: %w", submission.TitleSlug, err)
		}

		externalID := submission.ID
		if externalID == "" {
			externalID = fmt.Sprintf("%s-%d-%s", submission.TitleSlug, submission.Timestamp, submission.StatusDisplay)
		}

		submittedAt := time.Unix(submission.Timestamp, 0).UTC()
		if _, err := tx.Exec(ctx, `
			INSERT INTO submissions (
				user_id,
				connected_profile_id,
				problem_id,
				platform,
				external_id,
				verdict,
				language,
				submitted_at
			)
			VALUES ($1, $2, $3, 'leetcode', $4, $5, $6, $7)
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				problem_id = EXCLUDED.problem_id,
				verdict = EXCLUDED.verdict,
				language = EXCLUDED.language
		`, profile.UserID, profile.ID, problemID, externalID, submission.StatusDisplay, submission.Language, submittedAt); err != nil {
			return stored, fmt.Errorf("upsert leetcode submission %q: %w", externalID, err)
		}

		stored++
	}

	return stored, nil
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

func leetcodeProblemURL(titleSlug string) string {
	return "https://leetcode.com/problems/" + titleSlug + "/"
}
