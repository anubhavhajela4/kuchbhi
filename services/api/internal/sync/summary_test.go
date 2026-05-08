package sync

import (
	"testing"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
)

func TestBuildActivitySummary(t *testing.T) {
	now := time.Date(2026, 5, 9, 10, 0, 0, 0, time.UTC)
	profile := &leetcode.Profile{
		TopicStats: []leetcode.TopicStat{
			{Category: "fundamental", Name: "Array", Slug: "array", Solved: 30},
			{Category: "intermediate", Name: "Dynamic Programming", Slug: "dynamic-programming", Solved: 10},
		},
		RecentSubmissions: []leetcode.RecentSubmission{
			{
				Title:         "Two Sum",
				TitleSlug:     "two-sum",
				StatusDisplay: "Accepted",
				Language:      "golang",
				Timestamp:     now.AddDate(0, 0, -1).Unix(),
				Difficulty:    "Easy",
				TopicTags:     []leetcode.TopicTag{{Name: "Array", Slug: "array"}},
			},
			{
				Title:         "Coin Change",
				TitleSlug:     "coin-change",
				StatusDisplay: "Wrong Answer",
				Language:      "cpp",
				Timestamp:     now.AddDate(0, 0, -8).Unix(),
				Difficulty:    "Medium",
				TopicTags:     []leetcode.TopicTag{{Name: "Dynamic Programming", Slug: "dynamic-programming"}},
			},
		},
	}

	summary := buildActivitySummary(profile, now)

	if len(summary.TopicDistribution) != 2 {
		t.Fatalf("TopicDistribution length = %d, want 2", len(summary.TopicDistribution))
	}

	if summary.TopicDistribution[0].Slug != "array" || summary.TopicDistribution[0].Share != 75 {
		t.Fatalf("unexpected top topic distribution: %#v", summary.TopicDistribution[0])
	}

	if summary.DifficultyDistribution["Easy"] != 1 || summary.DifficultyDistribution["Medium"] != 1 {
		t.Fatalf("unexpected difficulty distribution: %#v", summary.DifficultyDistribution)
	}

	if summary.Window7Days.Submissions != 1 || summary.Window7Days.AcceptedSubmissions != 1 {
		t.Fatalf("unexpected 7 day window: %#v", summary.Window7Days)
	}

	if summary.Window30Days.Submissions != 2 || summary.Window30Days.AcceptedSubmissions != 1 {
		t.Fatalf("unexpected 30 day window: %#v", summary.Window30Days)
	}
}
