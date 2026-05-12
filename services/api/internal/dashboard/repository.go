package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

type recentSubmission struct {
	ID                   string
	Platform             string
	Handle               string
	SubmissionExternalID string
	ProblemExternalID    string
	ProblemURL           string
	Title                string
	Verdict              string
	SubmittedAt          time.Time
	Difficulty           int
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

var codeChefDashboardHeatmapPattern = regexp.MustCompile(`(?is)var\s+userDailySubmissionsStats\s*=\s*(\[.*?\]);`)

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetUser(ctx context.Context, userID string) (User, error) {
	var user User
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, email, username
		FROM users
		WHERE id = $1
	`, userID).Scan(&user.ID, &user.Email, &user.Username)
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
		WITH profile_rows AS (
			SELECT
				profiles.id,
				profiles.platform::text AS platform,
				COALESCE(stats.total_solved, 0) AS total_solved,
				COALESCE(stats.easy_solved, 0) AS stats_easy_solved,
				COALESCE(stats.medium_solved, 0) AS stats_medium_solved,
				COALESCE(stats.hard_solved, 0) AS stats_hard_solved,
				COALESCE(fallback.easy_solved, 0) AS fallback_easy_solved,
				COALESCE(fallback.medium_solved, 0) AS fallback_medium_solved,
				COALESCE(fallback.hard_solved, 0) AS fallback_hard_solved
			FROM connected_profiles profiles
			LEFT JOIN platform_profile_stats stats
				ON stats.connected_profile_id = profiles.id
			LEFT JOIN LATERAL (
				SELECT
					count(DISTINCT submissions.problem_id) FILTER (
						WHERE
							(profiles.platform = 'leetcode' AND problems.difficulty = 1)
							OR (profiles.platform = 'codeforces' AND problems.difficulty > 0 AND problems.difficulty <= 1200)
							OR (profiles.platform = 'codechef' AND problems.difficulty > 0 AND problems.difficulty < 1100)
					)::int AS easy_solved,
					count(DISTINCT submissions.problem_id) FILTER (
						WHERE
							(profiles.platform = 'leetcode' AND problems.difficulty = 2)
							OR (profiles.platform = 'codeforces' AND problems.difficulty > 1200 AND problems.difficulty <= 1800)
							OR (profiles.platform = 'codechef' AND problems.difficulty >= 1100 AND problems.difficulty <= 1900)
					)::int AS medium_solved,
					count(DISTINCT submissions.problem_id) FILTER (
						WHERE
							(profiles.platform = 'leetcode' AND problems.difficulty = 3)
							OR (profiles.platform = 'codeforces' AND problems.difficulty > 1800)
							OR (profiles.platform = 'codechef' AND problems.difficulty > 1900)
					)::int AS hard_solved
				FROM submissions
				INNER JOIN problems
					ON problems.id = submissions.problem_id
				WHERE submissions.connected_profile_id = profiles.id
					AND lower(submissions.verdict) IN ('accepted', 'ok', 'ac', 'correct answer')
			) fallback ON true
			WHERE profiles.user_id = $1
				AND profiles.status = 'active'
		)
		SELECT
			profile_rows.platform,
			profile_rows.total_solved,
			CASE
				WHEN profile_rows.stats_easy_solved + profile_rows.stats_medium_solved + profile_rows.stats_hard_solved > 0
				THEN profile_rows.stats_easy_solved
				ELSE profile_rows.fallback_easy_solved
			END,
			CASE
				WHEN profile_rows.stats_easy_solved + profile_rows.stats_medium_solved + profile_rows.stats_hard_solved > 0
				THEN profile_rows.stats_medium_solved
				ELSE profile_rows.fallback_medium_solved
			END,
			CASE
				WHEN profile_rows.stats_easy_solved + profile_rows.stats_medium_solved + profile_rows.stats_hard_solved > 0
				THEN profile_rows.stats_hard_solved
				ELSE profile_rows.fallback_hard_solved
			END,
			(
				SELECT events.new_rating
				FROM rating_events events
				WHERE events.connected_profile_id = profile_rows.id
				ORDER BY events.rated_at DESC
				LIMIT 1
			),
			(
				SELECT max(events.new_rating)
				FROM rating_events events
				WHERE events.connected_profile_id = profile_rows.id
			)
		FROM profile_rows
		ORDER BY profile_rows.platform ASC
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
	activeDates := map[string]struct{}{}
	minimumKnownActiveDays := 0

	submissionRows, err := r.pool.Query(ctx, `
		SELECT DISTINCT (submissions.submitted_at AT TIME ZONE 'UTC')::date::text
		FROM submissions
		INNER JOIN connected_profiles profiles
			ON profiles.id = submissions.connected_profile_id
		WHERE submissions.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
	`, userID)
	if err != nil {
		return 0, fmt.Errorf("list submission active days: %w", err)
	}
	for submissionRows.Next() {
		var date string
		if err := submissionRows.Scan(&date); err != nil {
			submissionRows.Close()
			return 0, fmt.Errorf("scan submission active day: %w", err)
		}
		addDashboardActiveDate(activeDates, date)
	}
	if err := submissionRows.Err(); err != nil {
		submissionRows.Close()
		return 0, fmt.Errorf("iterate submission active days: %w", err)
	}
	submissionRows.Close()

	activityRows, err := r.pool.Query(ctx, `
		SELECT activity.window_30_days
		FROM platform_activity_summaries activity
		INNER JOIN connected_profiles profiles
			ON profiles.id = activity.connected_profile_id
		WHERE activity.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
	`, userID)
	if err != nil {
		return 0, fmt.Errorf("list activity windows: %w", err)
	}
	for activityRows.Next() {
		var payload []byte
		if err := activityRows.Scan(&payload); err != nil {
			activityRows.Close()
			return 0, fmt.Errorf("scan activity window: %w", err)
		}
		addActivityWindowDates(activeDates, payload)
	}
	if err := activityRows.Err(); err != nil {
		activityRows.Close()
		return 0, fmt.Errorf("iterate activity windows: %w", err)
	}
	activityRows.Close()

	profileRows, err := r.pool.Query(ctx, `
		SELECT
			stats.platform::text,
			CASE
				WHEN stats.platform::text = 'leetcode' THEN jsonb_build_object(
					'data',
					jsonb_build_object(
						'matchedUser',
						jsonb_build_object(
							'userCalendar',
							stats.profile_payload #> '{data,matchedUser,userCalendar}'
						)
					)
				)
				WHEN stats.platform::text = 'codechef' THEN jsonb_build_object(
					'activityHeatmap',
					COALESCE(stats.profile_payload -> 'activityHeatmap', '[]'::jsonb)
				)
				ELSE '{}'::jsonb
			END AS active_day_payload
		FROM platform_profile_stats stats
		INNER JOIN connected_profiles profiles
			ON profiles.id = stats.connected_profile_id
		WHERE stats.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
			AND stats.platform::text IN ('leetcode', 'codechef')
	`, userID)
	if err != nil {
		return 0, fmt.Errorf("list activity profile payloads: %w", err)
	}
	for profileRows.Next() {
		var platform string
		var payload []byte
		if err := profileRows.Scan(&platform, &payload); err != nil {
			profileRows.Close()
			return 0, fmt.Errorf("scan activity profile payload: %w", err)
		}
		minimumKnownActiveDays = max(minimumKnownActiveDays, addProfilePayloadActiveDates(activeDates, platform, payload))
	}
	if err := profileRows.Err(); err != nil {
		profileRows.Close()
		return 0, fmt.Errorf("iterate activity profile payloads: %w", err)
	}
	profileRows.Close()

	return totalUniqueActiveDays(activeDates, minimumKnownActiveDays), nil
}

func (r *Repository) ListRecentSubmissions(ctx context.Context, userID string, limit int) ([]recentSubmission, error) {
	if limit <= 0 {
		limit = 12
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			submissions.id::text,
			submissions.platform::text,
			profiles.handle,
			submissions.external_id,
			COALESCE(problems.external_id, ''),
			COALESCE(problems.url, ''),
			COALESCE(problems.title, submissions.external_id),
			submissions.verdict,
			submissions.submitted_at,
			COALESCE(problems.difficulty, -1)
		FROM submissions
		INNER JOIN connected_profiles profiles
			ON profiles.id = submissions.connected_profile_id
		LEFT JOIN problems
			ON problems.id = submissions.problem_id
		WHERE submissions.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
		ORDER BY submissions.submitted_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list recent submissions: %w", err)
	}
	defer rows.Close()

	result := []recentSubmission{}
	for rows.Next() {
		var item recentSubmission
		if err := rows.Scan(
			&item.ID,
			&item.Platform,
			&item.Handle,
			&item.SubmissionExternalID,
			&item.ProblemExternalID,
			&item.ProblemURL,
			&item.Title,
			&item.Verdict,
			&item.SubmittedAt,
			&item.Difficulty,
		); err != nil {
			return nil, fmt.Errorf("scan recent submission: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent submissions: %w", err)
	}

	return result, nil
}

type dashboardActivityWindowPayload struct {
	DailyActivity []dashboardActivityDay `json:"dailyActivity"`
}

type dashboardActivityDay struct {
	Date      string `json:"date"`
	Submitted int    `json:"submitted"`
	Count     int    `json:"count"`
	Value     int    `json:"value"`
}

type dashboardLeetCodePayload struct {
	Data struct {
		MatchedUser *struct {
			UserCalendar *struct {
				TotalActiveDays    int    `json:"totalActiveDays"`
				SubmissionCalendar string `json:"submissionCalendar"`
			} `json:"userCalendar"`
		} `json:"matchedUser"`
	} `json:"data"`
}

type dashboardCodeChefPayload struct {
	ActivityHeatmap []dashboardActivityDay `json:"activityHeatmap"`
	ProfilePage     string                 `json:"profilePage"`
}

func addActivityWindowDates(activeDates map[string]struct{}, payload []byte) {
	var window dashboardActivityWindowPayload
	if err := json.Unmarshal(payload, &window); err != nil {
		return
	}
	for _, day := range window.DailyActivity {
		if day.Submitted <= 0 {
			continue
		}
		addDashboardActiveDate(activeDates, day.Date)
	}
}

func addProfilePayloadActiveDates(activeDates map[string]struct{}, platform string, payload []byte) int {
	switch strings.ToLower(platform) {
	case "leetcode":
		return addLeetCodeCalendarDates(activeDates, payload)
	case "codechef":
		addCodeChefHeatmapDates(activeDates, payload)
	}

	return 0
}

func addLeetCodeCalendarDates(activeDates map[string]struct{}, payload []byte) int {
	var decoded dashboardLeetCodePayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return 0
	}
	if decoded.Data.MatchedUser == nil || decoded.Data.MatchedUser.UserCalendar == nil {
		return 0
	}

	calendar := decoded.Data.MatchedUser.UserCalendar
	var submissionsByUnix map[string]int
	if err := json.Unmarshal([]byte(calendar.SubmissionCalendar), &submissionsByUnix); err == nil {
		for timestamp, submissions := range submissionsByUnix {
			if submissions <= 0 {
				continue
			}
			unixSeconds, err := strconv.ParseInt(timestamp, 10, 64)
			if err != nil || unixSeconds <= 0 {
				continue
			}
			addDashboardActiveDate(activeDates, time.Unix(unixSeconds, 0).UTC().Format("2006-01-02"))
		}
	}

	return calendar.TotalActiveDays
}

func addCodeChefHeatmapDates(activeDates map[string]struct{}, payload []byte) {
	var decoded dashboardCodeChefPayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return
	}

	addCodeChefActivityDays(activeDates, decoded.ActivityHeatmap)
	if len(decoded.ActivityHeatmap) > 0 || decoded.ProfilePage == "" {
		return
	}

	match := codeChefDashboardHeatmapPattern.FindStringSubmatch(decoded.ProfilePage)
	if len(match) < 2 {
		return
	}

	var days []dashboardActivityDay
	if err := json.Unmarshal([]byte(match[1]), &days); err != nil {
		return
	}
	addCodeChefActivityDays(activeDates, days)
}

func addCodeChefActivityDays(activeDates map[string]struct{}, days []dashboardActivityDay) {
	for _, day := range days {
		if day.Count <= 0 && day.Value <= 0 && day.Submitted <= 0 {
			continue
		}
		addDashboardActiveDate(activeDates, day.Date)
	}
}

func addDashboardActiveDate(activeDates map[string]struct{}, value string) {
	if normalized := normalizeDashboardDate(value); normalized != "" {
		activeDates[normalized] = struct{}{}
	}
}

func totalUniqueActiveDays(activeDates map[string]struct{}, minimumKnownActiveDays int) int {
	return max(len(activeDates), minimumKnownActiveDays)
}

func normalizeDashboardDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	for _, layout := range []string{"2006-01-02", "2006-1-2"} {
		parsed, err := time.ParseInLocation(layout, value, time.UTC)
		if err == nil {
			return parsed.Format("2006-01-02")
		}
	}

	return ""
}
