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

type leetcodeStats struct {
	TotalSolved    int
	EasySolved     int
	MediumSolved   int
	HardSolved     int
	TopicStats     []leetcode.TopicStat
	ContestRanking *leetcode.ContestRanking
}

type leetcodeActivity struct {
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

func (r *Repository) GetLeetCodeStats(ctx context.Context, userID string) (*leetcodeStats, error) {
	var topicStatsBytes []byte
	var contestRankingBytes []byte
	stats := &leetcodeStats{}

	err := r.pool.QueryRow(ctx, `
		SELECT
			stats.total_solved,
			stats.easy_solved,
			stats.medium_solved,
			stats.hard_solved,
			stats.topic_stats,
			stats.contest_ranking
		FROM platform_profile_stats stats
		INNER JOIN connected_profiles profiles
			ON profiles.id = stats.connected_profile_id
		WHERE stats.user_id = $1
			AND stats.platform = 'leetcode'
			AND profiles.platform = 'leetcode'
			AND profiles.status = 'active'
		ORDER BY stats.updated_at DESC
		LIMIT 1
	`, userID).Scan(
		&stats.TotalSolved,
		&stats.EasySolved,
		&stats.MediumSolved,
		&stats.HardSolved,
		&topicStatsBytes,
		&contestRankingBytes,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get leetcode dashboard stats: %w", err)
	}

	if err := json.Unmarshal(topicStatsBytes, &stats.TopicStats); err != nil {
		return nil, fmt.Errorf("decode leetcode topic stats: %w", err)
	}

	if len(contestRankingBytes) > 0 && string(contestRankingBytes) != "null" && string(contestRankingBytes) != "{}" {
		var ranking leetcode.ContestRanking
		if err := json.Unmarshal(contestRankingBytes, &ranking); err != nil {
			return nil, fmt.Errorf("decode leetcode contest ranking: %w", err)
		}
		stats.ContestRanking = &ranking
	}

	return stats, nil
}

func (r *Repository) GetLeetCodeActivity(ctx context.Context, userID string) (*leetcodeActivity, error) {
	var topicDistributionBytes []byte
	var recentProblemDetailsBytes []byte
	var window7Bytes []byte
	var window30Bytes []byte
	activity := &leetcodeActivity{}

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
			AND activity.platform = 'leetcode'
			AND profiles.platform = 'leetcode'
			AND profiles.status = 'active'
		ORDER BY activity.generated_at DESC
		LIMIT 1
	`, userID).Scan(
		&topicDistributionBytes,
		&recentProblemDetailsBytes,
		&window7Bytes,
		&window30Bytes,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get leetcode dashboard activity: %w", err)
	}

	if err := json.Unmarshal(topicDistributionBytes, &activity.TopicDistribution); err != nil {
		return nil, fmt.Errorf("decode leetcode topic distribution: %w", err)
	}
	if err := json.Unmarshal(recentProblemDetailsBytes, &activity.RecentProblemDetails); err != nil {
		return nil, fmt.Errorf("decode leetcode recent problems: %w", err)
	}
	if err := json.Unmarshal(window7Bytes, &activity.Window7Days); err != nil {
		return nil, fmt.Errorf("decode leetcode 7 day window: %w", err)
	}
	if err := json.Unmarshal(window30Bytes, &activity.Window30Days); err != nil {
		return nil, fmt.Errorf("decode leetcode 30 day window: %w", err)
	}

	return activity, nil
}

func (r *Repository) ListLeetCodeRatingEvents(ctx context.Context, userID string) ([]ratingEvent, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			events.contest_name,
			events.new_rating,
			events.rated_at
		FROM rating_events events
		INNER JOIN connected_profiles profiles
			ON profiles.id = events.connected_profile_id
		WHERE events.user_id = $1
			AND events.platform = 'leetcode'
			AND profiles.platform = 'leetcode'
			AND profiles.status = 'active'
		ORDER BY events.rated_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list leetcode rating events: %w", err)
	}
	defer rows.Close()

	events := []ratingEvent{}
	for rows.Next() {
		var event ratingEvent
		if err := rows.Scan(&event.ContestName, &event.NewRating, &event.RatedAt); err != nil {
			return nil, fmt.Errorf("scan leetcode rating event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate leetcode rating events: %w", err)
	}

	return events, nil
}
