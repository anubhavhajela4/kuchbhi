package dashboard

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type Service struct {
	repository *Repository
	profiles   *profiles.Service
}

func NewService(repository *Repository, profileService *profiles.Service) *Service {
	return &Service{
		repository: repository,
		profiles:   profileService,
	}
}

func (s *Service) Get(ctx context.Context, userID string) (*Response, error) {
	user, err := s.repository.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	connectedProfiles, err := s.profiles.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list dashboard profiles: %w", err)
	}

	platformSolved, err := s.repository.ListPlatformSolved(ctx, userID)
	if err != nil {
		return nil, err
	}

	primaryPlatform, err := s.repository.GetPrimaryPlatform(ctx, userID)
	if err != nil {
		return nil, err
	}

	if primaryPlatform == "" {
		return buildResponse(user, connectedProfiles, nil, nil, nil, platformSolved), nil
	}

	stats, err := s.repository.GetPlatformStats(ctx, userID, primaryPlatform)
	if err != nil {
		return nil, err
	}

	activity, err := s.repository.GetPlatformActivity(ctx, userID, primaryPlatform)
	if err != nil {
		return nil, err
	}

	ratingEvents, err := s.repository.ListPlatformRatingEvents(ctx, userID, primaryPlatform)
	if err != nil {
		return nil, err
	}

	return buildResponse(user, connectedProfiles, stats, activity, ratingEvents, platformSolved), nil
}

func buildResponse(user User, connectedProfiles []profiles.ConnectedProfile, stats *platformStats, activity *platformActivity, ratingEvents []ratingEvent, platformSolved []PlatformSolved) *Response {
	return &Response{
		User:           user,
		Profiles:       connectedProfiles,
		Metrics:        buildMetrics(stats, activity, ratingEvents),
		RecentActivity: buildRecentActivity(activity),
		StrongTopics:   buildStrongTopics(stats),
		WeakTopics:     buildWeakTopics(stats),
		TodayPlan:      placeholderPlan(),
		RatingHistory:  buildRatingHistory(ratingEvents),
		ActivityTrend:  buildActivityTrend(activity),
		PlatformSolved: platformSolved,
		TopicRadar:     buildTopicRadar(stats),
		CoachInsight:   buildCoachInsight(user, stats, activity),
	}
}

func buildMetrics(stats *platformStats, activity *platformActivity, ratingEvents []ratingEvent) []Metric {
	totalSolved := 0
	easySolved := 0
	mediumSolved := 0
	hardSolved := 0
	rating := "Unrated"
	ratingLabel := "Rating"
	ratingDetail := "Contest rating unavailable"

	if stats != nil {
		ratingLabel = platformMetricLabel(stats.Platform)
	}

	if stats != nil {
		totalSolved = stats.TotalSolved
		easySolved = stats.EasySolved
		mediumSolved = stats.MediumSolved
		hardSolved = stats.HardSolved
	}

	if len(ratingEvents) > 0 {
		latest := ratingEvents[len(ratingEvents)-1]
		rating = fmt.Sprintf("%d", latest.NewRating)
		ratingDetail = fmt.Sprintf("Last update: %s", latest.RatedAt.Format("02 Jan 2006"))
	}

	activeDays := 0
	accepted30 := 0
	if activity != nil {
		activeDays = activity.Window7Days.ActiveDays
		accepted30 = activity.Window30Days.AcceptedSubmissions
	}

	return []Metric{
		{Label: "Solved", Value: fmt.Sprintf("%d", totalSolved), Detail: fmt.Sprintf("%d easy / %d medium / %d hard", easySolved, mediumSolved, hardSolved)},
		{Label: ratingLabel, Value: rating, Detail: ratingDetail},
		{Label: "30-day accepted", Value: fmt.Sprintf("%d", accepted30), Detail: "Accepted submissions from recent sync"},
		{Label: "Consistency", Value: fmt.Sprintf("%d", activeDays), Detail: "Active days in the last 7 days"},
	}
}

func buildRecentActivity(activity *platformActivity) []RecentActivity {
	if activity == nil {
		return []RecentActivity{}
	}

	result := make([]RecentActivity, 0, len(activity.RecentProblemDetails))
	for index, problem := range activity.RecentProblemDetails {
		result = append(result, RecentActivity{
			ID:          fmt.Sprintf("%s-recent-%d", activity.Platform, index),
			Platform:    activity.Platform,
			Title:       problem.Title,
			Verdict:     normalizeVerdict(problem.StatusDisplay),
			SubmittedAt: problem.SubmittedAt,
			Difficulty:  valueOrFallback(problem.Difficulty, "Unknown"),
		})
	}

	return result
}

func buildStrongTopics(stats *platformStats) []TopicSignal {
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
			Reason: fmt.Sprintf("%d solved %s problems in this topic", topic.Solved, platformDisplayName(stats.Platform)),
		})
	}

	return result
}

func buildWeakTopics(stats *platformStats) []TopicSignal {
	if stats == nil {
		return []TopicSignal{}
	}

	topicsByStrength := sortedTopicStats(stats.TopicStats)
	topics := append([]leetcode.TopicStat(nil), topicsByStrength...)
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
			Score:  topicScore(topic.Solved, topicsByStrength),
			Reason: fmt.Sprintf("%d solved %s problems in this topic", topic.Solved, platformDisplayName(stats.Platform)),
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

func buildRatingHistory(events []ratingEvent) []RatingPoint {
	if len(events) > 0 {
		history := make([]RatingPoint, 0, len(events))
		for _, event := range events {
			history = append(history, RatingPoint{
				Label:  event.RatedAt.Format("Jan 2006"),
				Rating: event.NewRating,
			})
		}

		return history
	}

	return []RatingPoint{}
}

func buildActivityTrend(activity *platformActivity) []ActivityPoint {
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

func buildTopicRadar(stats *platformStats) []TopicRadarPoint {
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

func buildCoachInsight(user User, stats *platformStats, activity *platformActivity) CoachInsight {
	name := strings.Split(user.Email, "@")[0]
	focus := "Connect a profile"
	summary := "Connect and sync a profile to populate live dashboard metrics."
	action := "AI analysis and personalized recommendations are intentionally left for the upcoming analysis service."

	if stats != nil {
		focus = fmt.Sprintf("Synced %s data", platformDisplayName(stats.Platform))
		summary = fmt.Sprintf("Your dashboard is using live %s sync data with %d solved problems.", platformDisplayName(stats.Platform), stats.TotalSolved)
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
	case "ok":
		return "accepted"
	case "accepted":
		return "accepted"
	case "time limit exceeded":
		return "time_limit"
	case "time_limit_exceeded":
		return "time_limit"
	case "runtime error":
		return "runtime_error"
	case "runtime_error":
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

func platformDisplayName(platform string) string {
	switch strings.ToLower(platform) {
	case "codeforces":
		return "Codeforces"
	case "leetcode":
		return "LeetCode"
	default:
		if platform == "" {
			return "platform"
		}
		return strings.Title(platform)
	}
}

func platformMetricLabel(platform string) string {
	switch strings.ToLower(platform) {
	case "codeforces":
		return "CF rating"
	case "leetcode":
		return "LC rating"
	default:
		return "Rating"
	}
}
