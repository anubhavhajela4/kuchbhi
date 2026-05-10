package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool     *pgxpool.Pool
	profiles *profiles.Service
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

func NewService(pool *pgxpool.Pool, profileService *profiles.Service) *Service {
	return &Service{
		pool:     pool,
		profiles: profileService,
	}
}

func (s *Service) Get(ctx context.Context, userID string) (*Response, error) {
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	connectedProfiles, err := s.profiles.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list dashboard profiles: %w", err)
	}

	stats, err := s.getLeetCodeStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	activity, err := s.getLeetCodeActivity(ctx, userID)
	if err != nil {
		return nil, err
	}

	return buildResponse(user, connectedProfiles, stats, activity), nil
}

func (s *Service) getUser(ctx context.Context, userID string) (User, error) {
	var user User
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, email
		FROM users
		WHERE id = $1
	`, userID).Scan(&user.ID, &user.Email)
	if err != nil {
		return user, fmt.Errorf("get dashboard user: %w", err)
	}

	return user, nil
}

func (s *Service) getLeetCodeStats(ctx context.Context, userID string) (*leetcodeStats, error) {
	var topicStatsBytes []byte
	var contestRankingBytes []byte
	stats := &leetcodeStats{}

	err := s.pool.QueryRow(ctx, `
		SELECT
			total_solved,
			easy_solved,
			medium_solved,
			hard_solved,
			topic_stats,
			contest_ranking
		FROM platform_profile_stats
		WHERE user_id = $1
			AND platform = 'leetcode'
		ORDER BY updated_at DESC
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

func (s *Service) getLeetCodeActivity(ctx context.Context, userID string) (*leetcodeActivity, error) {
	var topicDistributionBytes []byte
	var recentProblemDetailsBytes []byte
	var window7Bytes []byte
	var window30Bytes []byte
	activity := &leetcodeActivity{}

	err := s.pool.QueryRow(ctx, `
		SELECT
			topic_distribution,
			recent_problem_details,
			window_7_days,
			window_30_days
		FROM platform_activity_summaries
		WHERE user_id = $1
			AND platform = 'leetcode'
		ORDER BY generated_at DESC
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

func buildResponse(user User, connectedProfiles []profiles.ConnectedProfile, stats *leetcodeStats, activity *leetcodeActivity) *Response {
	return &Response{
		User:           user,
		Profiles:       connectedProfiles,
		Metrics:        buildMetrics(stats, activity),
		RecentActivity: buildRecentActivity(activity),
		StrongTopics:   buildStrongTopics(stats),
		WeakTopics:     buildWeakTopics(stats),
		TodayPlan:      placeholderPlan(),
		RatingHistory:  buildRatingHistory(stats),
		ActivityTrend:  buildActivityTrend(activity),
		PlatformSolved: buildPlatformSolved(stats),
		TopicRadar:     buildTopicRadar(stats),
		CoachInsight:   buildCoachInsight(user, stats, activity),
	}
}

func buildMetrics(stats *leetcodeStats, activity *leetcodeActivity) []Metric {
	totalSolved := 0
	easySolved := 0
	mediumSolved := 0
	hardSolved := 0
	rating := "Unrated"
	ratingDetail := "LeetCode contest rating unavailable"

	if stats != nil {
		totalSolved = stats.TotalSolved
		easySolved = stats.EasySolved
		mediumSolved = stats.MediumSolved
		hardSolved = stats.HardSolved
		if stats.ContestRanking != nil && stats.ContestRanking.Rating > 0 {
			rating = fmt.Sprintf("%d", int(math.Round(stats.ContestRanking.Rating)))
			ratingDetail = fmt.Sprintf("%d contests attended", stats.ContestRanking.AttendedContests)
		}
	}

	activeDays := 0
	accepted30 := 0
	if activity != nil {
		activeDays = activity.Window7Days.ActiveDays
		accepted30 = activity.Window30Days.AcceptedSubmissions
	}

	return []Metric{
		{Label: "Solved", Value: fmt.Sprintf("%d", totalSolved), Detail: fmt.Sprintf("%d easy / %d medium / %d hard", easySolved, mediumSolved, hardSolved)},
		{Label: "LC rating", Value: rating, Detail: ratingDetail},
		{Label: "30-day accepted", Value: fmt.Sprintf("%d", accepted30), Detail: "Accepted submissions from recent sync"},
		{Label: "Consistency", Value: fmt.Sprintf("%d", activeDays), Detail: "Active days in the last 7 days"},
	}
}

func buildRecentActivity(activity *leetcodeActivity) []RecentActivity {
	if activity == nil {
		return []RecentActivity{}
	}

	result := make([]RecentActivity, 0, len(activity.RecentProblemDetails))
	for index, problem := range activity.RecentProblemDetails {
		result = append(result, RecentActivity{
			ID:          fmt.Sprintf("leetcode-recent-%d", index),
			Platform:    "leetcode",
			Title:       problem.Title,
			Verdict:     normalizeVerdict(problem.StatusDisplay),
			SubmittedAt: problem.SubmittedAt,
			Difficulty:  valueOrFallback(problem.Difficulty, "Unknown"),
		})
	}

	return result
}

func buildStrongTopics(stats *leetcodeStats) []TopicSignal {
	if stats == nil {
		return []TopicSignal{}
	}

	topics := sortedTopicStats(stats.TopicStats)
	limit := min(len(topics), 2)
	result := make([]TopicSignal, 0, limit)
	for _, topic := range topics[:limit] {
		result = append(result, TopicSignal{
			Topic:  topic.Name,
			Score:  topicScore(topic.Solved, topics),
			Reason: fmt.Sprintf("%d solved LeetCode problems in this topic", topic.Solved),
		})
	}

	return result
}

func buildWeakTopics(stats *leetcodeStats) []TopicSignal {
	if stats == nil {
		return []TopicSignal{}
	}

	topics := sortedTopicStats(stats.TopicStats)
	sort.Slice(topics, func(i, j int) bool {
		return topics[i].Solved < topics[j].Solved
	})

	result := make([]TopicSignal, 0, 2)
	for _, topic := range topics {
		if topic.Solved <= 0 {
			continue
		}
		result = append(result, TopicSignal{
			Topic:  topic.Name,
			Score:  topicScore(topic.Solved, sortedTopicStats(stats.TopicStats)),
			Reason: fmt.Sprintf("%d solved LeetCode problems in this topic", topic.Solved),
		})
		if len(result) == 2 {
			break
		}
	}

	return result
}

func placeholderPlan() DailyPlan {
	return DailyPlan{
		FocusTopic: "Pending analysis",
		Reason:     "Study-plan generation will use synced profile data after the analysis service is added.",
		Items:      []DailyPlanItem{},
	}
}

func buildRatingHistory(stats *leetcodeStats) []RatingPoint {
	if stats == nil || stats.ContestRanking == nil || stats.ContestRanking.Rating <= 0 {
		return []RatingPoint{}
	}

	return []RatingPoint{
		{Label: "Now", Rating: int(math.Round(stats.ContestRanking.Rating))},
	}
}

func buildActivityTrend(activity *leetcodeActivity) []ActivityPoint {
	if activity == nil {
		return []ActivityPoint{}
	}

	result := make([]ActivityPoint, 0, len(activity.Window7Days.DailyActivity))
	for _, day := range activity.Window7Days.DailyActivity {
		label := day.Date
		if parsed, err := time.Parse("2006-01-02", day.Date); err == nil {
			label = parsed.Format("Mon")
		}

		result = append(result, ActivityPoint{
			Label:     label,
			Solved:    day.Accepted,
			Attempted: day.Submitted,
		})
	}

	return result
}

func buildPlatformSolved(stats *leetcodeStats) []PlatformSolved {
	solved := 0
	if stats != nil {
		solved = stats.TotalSolved
	}

	return []PlatformSolved{{Platform: "leetcode", Solved: solved}}
}

func buildTopicRadar(stats *leetcodeStats) []TopicRadarPoint {
	if stats == nil {
		return []TopicRadarPoint{}
	}

	topics := sortedTopicStats(stats.TopicStats)
	limit := min(len(topics), 6)
	result := make([]TopicRadarPoint, 0, limit)
	for _, topic := range topics[:limit] {
		result = append(result, TopicRadarPoint{
			Topic: topic.Name,
			Score: topicScore(topic.Solved, topics),
		})
	}

	return result
}

func buildCoachInsight(user User, stats *leetcodeStats, activity *leetcodeActivity) CoachInsight {
	name := strings.Split(user.Email, "@")[0]
	focus := "Connect LeetCode"
	summary := "Connect and sync your LeetCode profile to populate live dashboard metrics."
	action := "AI analysis and personalized recommendations are intentionally left for the upcoming analysis service."

	if stats != nil {
		focus = "Synced LeetCode data"
		summary = fmt.Sprintf("Your dashboard is using live LeetCode sync data with %d solved problems.", stats.TotalSolved)
	}
	if activity != nil && activity.Window7Days.Submissions > 0 {
		action = fmt.Sprintf("%d submissions and %d accepted submissions were found in the last 7 days.", activity.Window7Days.Submissions, activity.Window7Days.AcceptedSubmissions)
	}

	return CoachInsight{
		Greeting:   fmt.Sprintf("Welcome, %s", name),
		FocusTopic: focus,
		Summary:    summary,
		Action:     action,
	}
}

func sortedTopicStats(topics []leetcode.TopicStat) []leetcode.TopicStat {
	result := append([]leetcode.TopicStat(nil), topics...)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Solved > result[j].Solved
	})

	return result
}

func topicScore(solved int, topics []leetcode.TopicStat) int {
	if len(topics) == 0 {
		return 0
	}

	maxSolved := topics[0].Solved
	for _, topic := range topics {
		if topic.Solved > maxSolved {
			maxSolved = topic.Solved
		}
	}
	if maxSolved <= 0 {
		return 0
	}

	return int(math.Round((float64(solved) / float64(maxSolved)) * 100))
}

func normalizeVerdict(status string) string {
	switch strings.ToLower(status) {
	case "accepted":
		return "accepted"
	case "time limit exceeded":
		return "time_limit"
	case "runtime error":
		return "runtime_error"
	default:
		return "wrong_answer"
	}
}

func valueOrFallback(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
