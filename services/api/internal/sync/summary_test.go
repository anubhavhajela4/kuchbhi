package sync

import (
	"testing"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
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

func TestBuildCodeChefActivitySummary(t *testing.T) {
	now := time.Date(2026, 5, 9, 10, 0, 0, 0, time.UTC)
	profile := &codechef.Profile{
		TotalSolved: 3,
		SolvedProblems: []codechef.Problem{
			{Code: "ARRCHEF", Name: "Array Chef", Category: "starters", Rating: intPtr(900)},
			{Code: "GRPCHEF", Name: "Graph Chef", Category: "starters", Rating: intPtr(1500)},
			{Code: "DPFOOD", Name: "DP Food", Category: "cook-off", Rating: intPtr(2000)},
		},
		RecentSubmissions: []codechef.RecentSubmission{
			{
				ID:              "1",
				ProblemCode:     "ARRCHEF",
				ProblemName:     "Array Chef",
				ProblemRating:   intPtr(900),
				Verdict:         "AC",
				Language:        "C++17",
				SubmittedAtUnix: now.AddDate(0, 0, -1).Unix(),
			},
			{
				ID:              "2",
				ProblemCode:     "GRPCHEF",
				ProblemName:     "Graph Chef",
				ProblemRating:   intPtr(1500),
				Verdict:         "WA",
				Language:        "Python 3",
				SubmittedAtUnix: now.AddDate(0, 0, -8).Unix(),
			},
		},
	}

	summary := buildCodeChefActivitySummary(profile, now)

	if len(summary.TopicDistribution) != 2 {
		t.Fatalf("TopicDistribution length = %d, want 2", len(summary.TopicDistribution))
	}
	if summary.TopicDistribution[0].Slug != "starters" || summary.TopicDistribution[0].Solved != 2 {
		t.Fatalf("unexpected top topic distribution: %#v", summary.TopicDistribution[0])
	}
	if summary.DifficultyDistribution["Easy"] != 1 || summary.DifficultyDistribution["Medium"] != 1 || summary.DifficultyDistribution["Hard"] != 1 || summary.DifficultyDistribution["Unknown"] != 0 {
		t.Fatalf("unexpected difficulty distribution: %#v", summary.DifficultyDistribution)
	}
	if summary.RecentProblemDetails[0].Difficulty != "Easy" {
		t.Fatalf("unexpected recent difficulty: %#v", summary.RecentProblemDetails[0])
	}
	if summary.Window7Days.Submissions != 1 || summary.Window7Days.AcceptedSubmissions != 1 {
		t.Fatalf("unexpected 7 day window: %#v", summary.Window7Days)
	}
	if summary.Window30Days.Submissions != 2 || summary.Window30Days.AcceptedSubmissions != 1 {
		t.Fatalf("unexpected 30 day window: %#v", summary.Window30Days)
	}
}

func TestBuildCodeChefActivitySummaryUsesRecentAcceptedDifficultyFallback(t *testing.T) {
	now := time.Date(2026, 5, 9, 10, 0, 0, 0, time.UTC)
	profile := &codechef.Profile{
		TotalSolved: 4,
		RecentSubmissions: []codechef.RecentSubmission{
			{
				ID:              "1",
				ProblemCode:     "FLOW001",
				ProblemName:     "Add Two Numbers",
				ProblemRating:   intPtr(242),
				Verdict:         "AC",
				SubmittedAtUnix: now.AddDate(0, 0, -1).Unix(),
			},
			{
				ID:              "2",
				ProblemCode:     "HARDCC",
				ProblemName:     "Hard Chef",
				ProblemRating:   intPtr(2100),
				Verdict:         "accepted",
				SubmittedAtUnix: now.AddDate(0, 0, -2).Unix(),
			},
			{
				ID:              "3",
				ProblemCode:     "WAONLY",
				ProblemName:     "Wrong Only",
				ProblemRating:   intPtr(1200),
				Verdict:         "WA",
				SubmittedAtUnix: now.AddDate(0, 0, -3).Unix(),
			},
		},
	}

	summary := buildCodeChefActivitySummary(profile, now)

	if summary.DifficultyDistribution["Easy"] != 1 || summary.DifficultyDistribution["Hard"] != 1 || summary.DifficultyDistribution["Medium"] != 0 {
		t.Fatalf("unexpected fallback difficulty distribution: %#v", summary.DifficultyDistribution)
	}
	if summary.DifficultyDistribution["Unknown"] != 2 {
		t.Fatalf("unexpected unknown fallback count: %#v", summary.DifficultyDistribution)
	}
}

func intPtr(value int) *int {
	return &value
}
