package sync

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
)

func buildActivitySummary(profile *leetcode.Profile, now time.Time) ActivitySummary {
	recentProblems := buildRecentProblemDetails(profile.RecentSubmissions)

	return ActivitySummary{
		TopicDistribution:      buildTopicDistribution(profile.TopicStats),
		DifficultyDistribution: buildDifficultyDistribution(profile.RecentSubmissions),
		RecentProblemDetails:   recentProblems,
		Window7Days:            buildActivityWindow(profile.RecentSubmissions, now, 7),
		Window30Days:           buildActivityWindow(profile.RecentSubmissions, now, 30),
		DataNotes: []string{
			"Recent activity is based on LeetCode public recent submissions returned during sync.",
			"Profile-wide topic counts come from LeetCode tagProblemCounts solved totals.",
		},
	}
}

func buildTopicDistribution(topics []leetcode.TopicStat) []TopicDistributionPoint {
	totalSolved := 0
	for _, topic := range topics {
		totalSolved += topic.Solved
	}

	distribution := make([]TopicDistributionPoint, 0, len(topics))
	for _, topic := range topics {
		share := 0.0
		if totalSolved > 0 {
			share = roundFloat((float64(topic.Solved)/float64(totalSolved))*100, 2)
		}

		distribution = append(distribution, TopicDistributionPoint{
			Category: topic.Category,
			Name:     topic.Name,
			Slug:     topic.Slug,
			Solved:   topic.Solved,
			Share:    share,
		})
	}

	sort.Slice(distribution, func(i, j int) bool {
		return distribution[i].Solved > distribution[j].Solved
	})

	return distribution
}

func buildDifficultyDistribution(submissions []leetcode.RecentSubmission) map[string]int {
	distribution := map[string]int{
		"Easy":    0,
		"Medium":  0,
		"Hard":    0,
		"Unknown": 0,
	}

	for _, submission := range submissions {
		difficulty := submission.Difficulty
		if difficulty == "" {
			difficulty = "Unknown"
		}

		distribution[difficulty]++
	}

	return distribution
}

func buildRecentProblemDetails(submissions []leetcode.RecentSubmission) []RecentProblemDetail {
	details := make([]RecentProblemDetail, 0, len(submissions))
	for _, submission := range submissions {
		if submission.TitleSlug == "" || submission.Timestamp <= 0 {
			continue
		}

		details = append(details, RecentProblemDetail{
			Title:         submission.Title,
			TitleSlug:     submission.TitleSlug,
			StatusDisplay: submission.StatusDisplay,
			Language:      submission.Language,
			Difficulty:    submission.Difficulty,
			TopicTags:     topicTagNames(submission.TopicTags),
			SubmittedAt:   time.Unix(submission.Timestamp, 0).UTC().Format(time.RFC3339),
		})
	}

	return details
}

func buildActivityWindow(submissions []leetcode.RecentSubmission, now time.Time, days int) ActivityWindow {
	start := beginningOfDay(now.UTC()).AddDate(0, 0, -(days - 1))
	daily := make([]DailyActivity, 0, days)
	byDate := make(map[string]*DailyActivity, days)

	for day := 0; day < days; day++ {
		date := start.AddDate(0, 0, day).Format("2006-01-02")
		daily = append(daily, DailyActivity{Date: date})
		byDate[date] = &daily[len(daily)-1]
	}

	for _, submission := range submissions {
		if submission.Timestamp <= 0 {
			continue
		}

		submittedAt := time.Unix(submission.Timestamp, 0).UTC()
		if submittedAt.Before(start) || submittedAt.After(now.UTC()) {
			continue
		}

		date := beginningOfDay(submittedAt).Format("2006-01-02")
		entry, ok := byDate[date]
		if !ok {
			continue
		}

		entry.Submitted++
		if isAccepted(submission.StatusDisplay) {
			entry.Accepted++
		}
	}

	window := ActivityWindow{
		Days:          days,
		DailyActivity: daily,
	}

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

func currentStreakDays(daily []DailyActivity) int {
	streak := 0
	for index := len(daily) - 1; index >= 0; index-- {
		if daily[index].Submitted == 0 {
			break
		}

		streak++
	}

	return streak
}

func topicTagNames(tags []leetcode.TopicTag) []string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		if tag.Name == "" {
			continue
		}

		names = append(names, tag.Name)
	}

	return names
}

func isAccepted(status string) bool {
	return strings.EqualFold(status, "accepted")
}

func beginningOfDay(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func roundFloat(value float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(value*pow) / pow
}
