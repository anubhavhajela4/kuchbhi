package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

type platformStats struct {
	Platform     string
	TotalSolved  int
	EasySolved   int
	MediumSolved int
	HardSolved   int
	TopicStats   []leetcode.TopicStat
}

type platformActivity struct {
	Platform             string
	TopicDistribution    []profilesync.TopicDistributionPoint
	RecentProblemDetails []profilesync.RecentProblemDetail
	Window7Days          profilesync.ActivityWindow
	Window30Days         profilesync.ActivityWindow
}

type ratingEvent struct {
	ContestName string
	NewRating   int
	RatedAt     time.Time
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetUser(ctx context.Context, userID string) (User, error) {
	var user User
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, email
		FROM users
		WHERE id = $1
	`, userID).Scan(&user.ID, &user.Email)
	if err != nil {
		return user, fmt.Errorf("get dashboard user: %w", err)
	}

	return user, nil
}

func (r *Repository) GetPrimaryPlatform(ctx context.Context, userID string) (string, error) {
	var platform string
	err := r.pool.QueryRow(ctx, `
		SELECT platform::text
		FROM connected_profiles
		WHERE user_id = $1
			AND status = 'active'
		ORDER BY last_synced_at DESC NULLS LAST, updated_at DESC
		LIMIT 1
	`, userID).Scan(&platform)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}

		return "", fmt.Errorf("get dashboard primary platform: %w", err)
	}

	return platform, nil
}

func (r *Repository) GetPlatformStats(ctx context.Context, userID string, platform string) (*platformStats, error) {
	var topicStatsBytes []byte
	stats := &platformStats{Platform: platform}

	err := r.pool.QueryRow(ctx, `
		SELECT
			stats.total_solved,
			stats.easy_solved,
			stats.medium_solved,
			stats.hard_solved,
			stats.topic_stats
		FROM platform_profile_stats stats
		INNER JOIN connected_profiles profiles
			ON profiles.id = stats.connected_profile_id
		WHERE stats.user_id = $1
			AND stats.platform::text = $2
			AND profiles.platform::text = $2
			AND profiles.status = 'active'
		ORDER BY stats.updated_at DESC
		LIMIT 1
	`, userID, platform).Scan(
		&stats.TotalSolved,
		&stats.EasySolved,
		&stats.MediumSolved,
		&stats.HardSolved,
		&topicStatsBytes,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get %s dashboard stats: %w", platform, err)
	}

	if err := json.Unmarshal(topicStatsBytes, &stats.TopicStats); err != nil {
		return nil, fmt.Errorf("decode %s topic stats: %w", platform, err)
	}

	return stats, nil
}

func (r *Repository) GetPlatformActivity(ctx context.Context, userID string, platform string) (*platformActivity, error) {
	var topicDistributionBytes []byte
	var recentProblemDetailsBytes []byte
	var window7Bytes []byte
	var window30Bytes []byte
	activity := &platformActivity{Platform: platform}

	err := r.pool.QueryRow(ctx, `
		SELECT
			activity.topic_distribution,
			activity.recent_problem_details,
			activity.window_7_days,
			activity.window_30_days
		FROM platform_activity_summaries activity
		INNER JOIN connected_profiles profiles
			ON profiles.id = activity.connected_profile_id
		WHERE activity.user_id = $1
			AND activity.platform::text = $2
			AND profiles.platform::text = $2
			AND profiles.status = 'active'
		ORDER BY activity.generated_at DESC
		LIMIT 1
	`, userID, platform).Scan(
		&topicDistributionBytes,
		&recentProblemDetailsBytes,
		&window7Bytes,
		&window30Bytes,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get %s dashboard activity: %w", platform, err)
	}

	if err := json.Unmarshal(topicDistributionBytes, &activity.TopicDistribution); err != nil {
		return nil, fmt.Errorf("decode %s topic distribution: %w", platform, err)
	}
	if err := json.Unmarshal(recentProblemDetailsBytes, &activity.RecentProblemDetails); err != nil {
		return nil, fmt.Errorf("decode %s recent problems: %w", platform, err)
	}
	if err := json.Unmarshal(window7Bytes, &activity.Window7Days); err != nil {
		return nil, fmt.Errorf("decode %s 7 day window: %w", platform, err)
	}
	if err := json.Unmarshal(window30Bytes, &activity.Window30Days); err != nil {
		return nil, fmt.Errorf("decode %s 30 day window: %w", platform, err)
	}

	return activity, nil
}

func (r *Repository) ListPlatformRatingEvents(ctx context.Context, userID string, platform string) ([]ratingEvent, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			events.contest_name,
			events.new_rating,
			events.rated_at
		FROM rating_events events
		INNER JOIN connected_profiles profiles
			ON profiles.id = events.connected_profile_id
		WHERE events.user_id = $1
			AND events.platform::text = $2
			AND profiles.platform::text = $2
			AND profiles.status = 'active'
		ORDER BY events.rated_at ASC
	`, userID, platform)
	if err != nil {
		return nil, fmt.Errorf("list %s rating events: %w", platform, err)
	}
	defer rows.Close()

	events := []ratingEvent{}
	for rows.Next() {
		var event ratingEvent
		if err := rows.Scan(&event.ContestName, &event.NewRating, &event.RatedAt); err != nil {
			return nil, fmt.Errorf("scan %s rating event: %w", platform, err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s rating events: %w", platform, err)
	}

	return events, nil
}

func (r *Repository) ListPlatformSolved(ctx context.Context, userID string) ([]PlatformSolved, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			profiles.platform::text,
			COALESCE(stats.total_solved, 0),
			COALESCE(stats.easy_solved, 0),
			COALESCE(stats.medium_solved, 0),
			COALESCE(stats.hard_solved, 0),
			(
				SELECT events.new_rating
				FROM rating_events events
				WHERE events.connected_profile_id = profiles.id
				ORDER BY events.rated_at DESC
				LIMIT 1
			),
			(
				SELECT max(events.new_rating)
				FROM rating_events events
				WHERE events.connected_profile_id = profiles.id
			)
		FROM connected_profiles profiles
		LEFT JOIN platform_profile_stats stats
			ON stats.connected_profile_id = profiles.id
		WHERE profiles.user_id = $1
			AND profiles.status = 'active'
		ORDER BY profiles.platform::text ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list platform solved: %w", err)
	}
	defer rows.Close()

	result := []PlatformSolved{}
	for rows.Next() {
		var item PlatformSolved
		if err := rows.Scan(
			&item.Platform,
			&item.Solved,
			&item.EasySolved,
			&item.MediumSolved,
			&item.HardSolved,
			&item.CurrentRating,
			&item.MaxRating,
		); err != nil {
			return nil, fmt.Errorf("scan platform solved: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate platform solved: %w", err)
	}

	return result, nil
}

func (r *Repository) CountOverallActiveDays(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `
		WITH active_dates AS (
			SELECT (submitted_at AT TIME ZONE 'UTC')::date AS active_date
			FROM submissions
			WHERE user_id = $1
			UNION
			SELECT (day.value->>'date')::date AS active_date
			FROM platform_activity_summaries summaries
			CROSS JOIN LATERAL jsonb_array_elements(
				COALESCE(summaries.window_30_days->'dailyActivity', '[]'::jsonb)
			) AS day(value)
			WHERE summaries.user_id = $1
				AND day.value->>'date' ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
				AND CASE
					WHEN day.value->>'submitted' ~ '^[0-9]+$' THEN (day.value->>'submitted')::int
					ELSE 0
				END > 0
			UNION
			SELECT (day.value->>'date')::date AS active_date
			FROM platform_profile_stats stats
			CROSS JOIN LATERAL jsonb_array_elements(
				CASE
					WHEN jsonb_typeof(stats.profile_payload->'activityHeatmap') = 'array'
					THEN stats.profile_payload->'activityHeatmap'
					ELSE '[]'::jsonb
				END
			) AS day(value)
			WHERE stats.user_id = $1
				AND day.value->>'date' ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
				AND CASE
					WHEN day.value->>'count' ~ '^[0-9]+$' THEN (day.value->>'count')::int
					ELSE 0
				END > 0
		)
		SELECT count(DISTINCT active_date)::int
		FROM active_dates
	`, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count overall active days: %w", err)
	}

	return count, nil
}
