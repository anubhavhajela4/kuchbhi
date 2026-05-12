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
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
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

	overallActiveDays, err := s.repository.CountOverallActiveDays(ctx, userID)
	if err != nil {
		return nil, err
	}

	activePlatforms := activePlatformOrder(platformSolved)
	statsByPlatform := make([]*platformStats, 0, len(activePlatforms))
	activities := make([]*platformActivity, 0, len(activePlatforms))
	ratingHistoryByPlatform := make(map[string][]RatingPoint, len(activePlatforms))

	for _, platform := range activePlatforms {
		stats, err := s.repository.GetPlatformStats(ctx, userID, platform)
		if err != nil {
			return nil, err
		}
		if stats != nil {
			statsByPlatform = append(statsByPlatform, stats)
		}

		activity, err := s.repository.GetPlatformActivity(ctx, userID, platform)
		if err != nil {
			return nil, err
		}
		if activity != nil {
			activities = append(activities, activity)
		}

		ratingEvents, err := s.repository.ListPlatformRatingEvents(ctx, userID, platform)
		if err != nil {
			return nil, err
		}
		ratingHistoryByPlatform[platform] = buildRatingHistory(ratingEvents)
	}

	recentSubmissions, err := s.repository.ListRecentSubmissions(ctx, userID, 12)
	if err != nil {
		return nil, err
	}

	return buildResponse(user, connectedProfiles, combinePlatformStats(statsByPlatform), activities, ratingHistoryByPlatform, platformSolved, overallActiveDays, recentSubmissions), nil
}

func buildResponse(user User, connectedProfiles []profiles.ConnectedProfile, stats *platformStats, activities []*platformActivity, ratingHistoryByPlatform map[string][]RatingPoint, platformSolved []PlatformSolved, overallActiveDays int, recentSubmissions []recentSubmission) *Response {
	return &Response{
		User:                    user,
		Profiles:                connectedProfiles,
		Metrics:                 buildMetrics(stats, activities, overallActiveDays),
		RecentActivity:          buildRecentActivity(recentSubmissions, activities),
		StrongTopics:            buildStrongTopics(stats),
		WeakTopics:              buildWeakTopics(stats),
		TodayPlan:               placeholderPlan(),
		RatingHistory:           defaultRatingHistory(ratingHistoryByPlatform),
		RatingHistoryByPlatform: ratingHistoryByPlatform,
		ActivityTrend:           buildActivityTrend(activities),
		PlatformSolved:          platformSolved,
		TopicRadar:              buildTopicRadar(stats),
		CoachInsight:            buildCoachInsight(user, stats, activities),
	}
}

func buildMetrics(stats *platformStats, activities []*platformActivity, overallActiveDays int) []Metric {
	totalSolved := 0
	easySolved := 0
	mediumSolved := 0
	hardSolved := 0

	if stats != nil {
		totalSolved = stats.TotalSolved
		easySolved = stats.EasySolved
		mediumSolved = stats.MediumSolved
		hardSolved = stats.HardSolved
	}

	window7Days := aggregateActivityWindow(activities, 7)
	window30Days := aggregateActivityWindow(activities, 30)

	return []Metric{
		{Label: "Solved", Value: fmt.Sprintf("%d", totalSolved), Detail: solvedDetail(totalSolved, easySolved, mediumSolved, hardSolved)},
		{Label: "Active days", Value: fmt.Sprintf("%d", overallActiveDays), Detail: "Unique active dates across all synced profiles"},
		{Label: "30-day accepted", Value: fmt.Sprintf("%d", window30Days.AcceptedSubmissions), Detail: "Accepted submissions across all active profiles"},
		{Label: "Consistency", Value: fmt.Sprintf("%d/7", window7Days.ActiveDays), Detail: "Active days across all platforms in the last 7 days"},
	}
}

func buildRecentActivity(submissions []recentSubmission, activities []*platformActivity) []RecentActivity {
	if len(submissions) > 0 {
		result := make([]RecentActivity, 0, len(submissions))
		for _, submission := range submissions {
			result = append(result, RecentActivity{
				ID:          submission.ID,
				Platform:    submission.Platform,
				Title:       submission.Title,
				Verdict:     normalizeVerdict(submission.Verdict),
				SubmittedAt: submission.SubmittedAt.UTC().Format(time.RFC3339),
				Difficulty:  dashboardDifficultyLabel(submission.Platform, submission.Difficulty),
				URL:         submissionURL(submission),
			})
		}

		return result
	}

	result := []RecentActivity{}
	for _, activity := range activities {
		for index, problem := range activity.RecentProblemDetails {
			result = append(result, RecentActivity{
				ID:          fmt.Sprintf("%s-recent-%d", activity.Platform, index),
				Platform:    activity.Platform,
				Title:       problem.Title,
				Verdict:     normalizeVerdict(problem.StatusDisplay),
				SubmittedAt: problem.SubmittedAt,
				Difficulty:  valueOrFallback(problem.Difficulty, "Unknown"),
				URL:         problemURL(activity.Platform, problem.TitleSlug),
			})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		left, leftErr := time.Parse(time.RFC3339, result[i].SubmittedAt)
		right, rightErr := time.Parse(time.RFC3339, result[j].SubmittedAt)
		if leftErr != nil || rightErr != nil {
			return result[i].SubmittedAt > result[j].SubmittedAt
		}
		return left.After(right)
	})

	return result
}

func dashboardDifficultyLabel(platform string, difficulty int) string {
	if difficulty <= 0 {
		return "Unknown"
	}

	switch strings.ToLower(platform) {
	case "leetcode":
		switch difficulty {
		case 1:
			return "Easy"
		case 2:
			return "Medium"
		case 3:
			return "Hard"
		default:
			return "Unknown"
		}
	case "codechef":
		if difficulty < 1100 {
			return "Easy"
		}
		if difficulty > 1900 {
			return "Hard"
		}
		return "Medium"
	case "codeforces":
		if difficulty <= 1200 {
			return "Easy"
		}
		if difficulty <= 1800 {
			return "Medium"
		}
		return "Hard"
	default:
		return "Unknown"
	}
}

func submissionURL(submission recentSubmission) string {
	switch strings.ToLower(submission.Platform) {
	case "codeforces":
		parts := strings.SplitN(submission.ProblemExternalID, "-", 2)
		if len(parts) == 2 && parts[0] != "" && submission.SubmissionExternalID != "" {
			return fmt.Sprintf("https://codeforces.com/contest/%s/submission/%s", parts[0], submission.SubmissionExternalID)
		}
	case "leetcode":
		if submission.SubmissionExternalID != "" {
			return "https://leetcode.com/submissions/detail/" + submission.SubmissionExternalID + "/"
		}
	case "codechef":
		if isNumericString(submission.SubmissionExternalID) {
			return "https://www.codechef.com/viewsolution/" + submission.SubmissionExternalID
		}
	}

	return valueOrFallback(submission.ProblemURL, problemURL(submission.Platform, submission.ProblemExternalID))
}

func problemURL(platform string, externalID string) string {
	externalID = strings.TrimSpace(externalID)
	if externalID == "" {
		return ""
	}

	switch strings.ToLower(platform) {
	case "leetcode":
		return "https://leetcode.com/problems/" + externalID + "/"
	case "codechef":
		return "https://www.codechef.com/problems/" + externalID
	case "codeforces":
		parts := strings.SplitN(externalID, "-", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return fmt.Sprintf("https://codeforces.com/contest/%s/problem/%s", parts[0], parts[1])
		}
	}

	return ""
}

func isNumericString(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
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
			Reason: fmt.Sprintf("%d solved problems across active platforms", topic.Solved),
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
			Reason: fmt.Sprintf("%d solved problems across active platforms", topic.Solved),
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
				Label:       event.RatedAt.Format("02 Jan 2006"),
				Rating:      event.NewRating,
				RatedAt:     event.RatedAt.UTC().Format(time.RFC3339),
				ContestName: event.ContestName,
			})
		}

		return history
	}

	return []RatingPoint{}
}

func buildActivityTrend(activities []*platformActivity) []ActivityPoint {
	window := aggregateActivityWindow(activities, 7)
	result := make([]ActivityPoint, 0, len(window.DailyActivity))
	for _, day := range window.DailyActivity {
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

func buildCoachInsight(user User, stats *platformStats, activities []*platformActivity) CoachInsight {
	name := strings.TrimSpace(user.Username)
	if name == "" {
		name = strings.Split(user.Email, "@")[0]
	}
	focus := "Connect a profile"
	summary := "Connect and sync a profile to populate live dashboard metrics."
	action := "AI analysis and personalized recommendations are intentionally left for the upcoming analysis service."

	if stats != nil {
		focus = "Synced multi-platform data"
		summary = fmt.Sprintf("Your dashboard is using cumulative backend sync data with %d solved problems.", stats.TotalSolved)
	}
	window7Days := aggregateActivityWindow(activities, 7)
	if window7Days.Submissions > 0 {
		action = fmt.Sprintf("%d submissions and %d accepted submissions were found across all platforms in the last 7 days.", window7Days.Submissions, window7Days.AcceptedSubmissions)
	}

	return CoachInsight{
		Greeting:   fmt.Sprintf("Welcome, %s", name),
		FocusTopic: focus,
		Summary:    summary,
		Action:     action,
	}
}

func combinePlatformStats(statsByPlatform []*platformStats) *platformStats {
	if len(statsByPlatform) == 0 {
		return nil
	}

	combined := &platformStats{Platform: "all"}
	topicByName := make(map[string]leetcode.TopicStat)
	for _, stats := range statsByPlatform {
		combined.TotalSolved += stats.TotalSolved
		combined.EasySolved += stats.EasySolved
		combined.MediumSolved += stats.MediumSolved
		combined.HardSolved += stats.HardSolved

		for _, topic := range stats.TopicStats {
			name := strings.TrimSpace(topic.Name)
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			existing := topicByName[key]
			if existing.Name == "" {
				existing = leetcode.TopicStat{
					Category: "combined",
					Name:     name,
					Slug:     slugifyDashboardTopic(name),
				}
			}
			existing.Solved += topic.Solved
			topicByName[key] = existing
		}
	}

	combined.TopicStats = make([]leetcode.TopicStat, 0, len(topicByName))
	for _, topic := range topicByName {
		combined.TopicStats = append(combined.TopicStats, topic)
	}

	return combined
}

func aggregateActivityWindow(activities []*platformActivity, days int) profilesync.ActivityWindow {
	if days <= 0 {
		return profilesync.ActivityWindow{}
	}

	byDate := make(map[string]profilesync.DailyActivity, days)
	for _, activity := range activities {
		var daily []profilesync.DailyActivity
		switch days {
		case 7:
			daily = activity.Window7Days.DailyActivity
		case 30:
			daily = activity.Window30Days.DailyActivity
		default:
			daily = activity.Window7Days.DailyActivity
		}

		for _, day := range daily {
			if day.Date == "" {
				continue
			}
			current := byDate[day.Date]
			current.Date = day.Date
			current.Submitted += day.Submitted
			current.Accepted += day.Accepted
			byDate[day.Date] = current
		}
	}

	daily := make([]profilesync.DailyActivity, 0, len(byDate))
	for _, day := range byDate {
		daily = append(daily, day)
	}
	sort.Slice(daily, func(i, j int) bool {
		return daily[i].Date < daily[j].Date
	})

	window := profilesync.ActivityWindow{Days: days, DailyActivity: daily}
	for _, day := range daily {
		window.Submissions += day.Submitted
		window.AcceptedSubmissions += day.Accepted
		if day.Submitted > 0 {
			window.ActiveDays++
		}
	}
	if days > 0 {
		window.AverageAcceptedDaily = roundFloat(float64(window.AcceptedSubmissions)/float64(days), 2)
	}
	window.CurrentStreakDays = currentStreakDays(daily)

	return window
}

func currentStreakDays(daily []profilesync.DailyActivity) int {
	streak := 0
	for index := len(daily) - 1; index >= 0; index-- {
		if daily[index].Submitted == 0 {
			break
		}
		streak++
	}

	return streak
}

func activePlatformOrder(platformSolved []PlatformSolved) []string {
	seen := make(map[string]struct{}, len(platformSolved))
	for _, item := range platformSolved {
		if item.Platform == "" {
			continue
		}
		seen[item.Platform] = struct{}{}
	}

	ordered := []string{}
	for _, platform := range []string{"leetcode", "codeforces", "codechef"} {
		if _, ok := seen[platform]; ok {
			ordered = append(ordered, platform)
			delete(seen, platform)
		}
	}
	extras := make([]string, 0, len(seen))
	for platform := range seen {
		extras = append(extras, platform)
	}
	sort.SliceStable(extras, func(i, j int) bool {
		return platformDisplayName(extras[i]) < platformDisplayName(extras[j])
	})
	ordered = append(ordered, extras...)

	return ordered
}

func defaultRatingHistory(byPlatform map[string][]RatingPoint) []RatingPoint {
	for _, platform := range []string{"leetcode", "codeforces", "codechef"} {
		if history := byPlatform[platform]; len(history) > 0 {
			return history
		}
	}

	return []RatingPoint{}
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
	case "ac":
		return "accepted"
	case "accepted":
		return "accepted"
	case "correct answer":
		return "accepted"
	case "time limit exceeded":
		return "time_limit"
	case "time_limit_exceeded":
		return "time_limit"
	case "tle":
		return "time_limit"
	case "runtime error":
		return "runtime_error"
	case "runtime_error":
		return "runtime_error"
	case "rte":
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
	case "codechef":
		return "CodeChef"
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
	case "codechef":
		return "CC rating"
	case "codeforces":
		return "CF rating"
	case "leetcode":
		return "LC rating"
	default:
		return "Rating"
	}
}

func solvedDetail(totalSolved int, easySolved int, mediumSolved int, hardSolved int) string {
	unknown := totalSolved - easySolved - mediumSolved - hardSolved
	if unknown < 0 {
		unknown = 0
	}
	if unknown > 0 {
		return fmt.Sprintf("%d easy / %d medium / %d hard / %d unrated", easySolved, mediumSolved, hardSolved, unknown)
	}

	return fmt.Sprintf("%d easy / %d medium / %d hard", easySolved, mediumSolved, hardSolved)
}

func slugifyDashboardTopic(topic string) string {
	normalized := strings.ToLower(strings.TrimSpace(topic))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	normalized = strings.ReplaceAll(normalized, "/", "-")
	return normalized
}

func roundFloat(value float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(value*pow) / pow
}
