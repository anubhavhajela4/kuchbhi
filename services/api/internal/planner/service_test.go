package planner

import (
	"testing"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
)

func TestBuildPlanUsesWeakTopicAndIncreasingDifficulty(t *testing.T) {
	now := time.Date(2026, 5, 18, 9, 0, 0, 0, time.UTC)
	result := &analysis.ProfileAnalysisResponse{
		Mode: "all",
		Coverage: analysis.AnalysisCoverage{
			IncludedPlatforms: []string{"leetcode", "codeforces"},
			DataConfidence:    "high",
		},
		DifficultyAnalysis: analysis.DifficultyAnalysis{
			RecommendedBand: "1400-1700",
		},
		TopicAnalysis: analysis.TopicAnalysis{
			Weak: []analysis.TopicSignalDetail{
				{
					Topic:           "Dynamic Programming",
					Solved:          9,
					ExpectedSolved:  20,
					CoveragePercent: 45,
					Importance:      "high",
					Reason:          "Dynamic Programming is below the expected evidence for this level.",
				},
			},
		},
	}

	plan := buildPlan(result, "user-1", now)
	if plan.FocusTopic != "Dynamic Programming" {
		t.Fatalf("FocusTopic = %q, want Dynamic Programming", plan.FocusTopic)
	}
	if len(plan.Items) != 3 {
		t.Fatalf("len(Items) = %d, want 3", len(plan.Items))
	}
	if plan.Items[0].Stage != "Warm-up" || plan.Items[1].Stage != "Core" || plan.Items[2].Stage != "Stretch" {
		t.Fatalf("unexpected stages: %#v", []string{plan.Items[0].Stage, plan.Items[1].Stage, plan.Items[2].Stage})
	}
	if plan.Items[0].Rating == nil || plan.Items[1].Rating == nil || plan.Items[2].Rating == nil {
		t.Fatal("expected all selected items to include rating signals")
	}
	if *plan.Items[0].Rating > *plan.Items[2].Rating {
		t.Fatalf("expected difficulty ramp, got %d then %d", *plan.Items[0].Rating, *plan.Items[2].Rating)
	}
	if len(plan.SelectionLogic) == 0 {
		t.Fatal("expected selection logic to be exposed")
	}
}

func TestBuildPlanReturnsEmptyPlanWhenNoSyncedPlatforms(t *testing.T) {
	now := time.Date(2026, 5, 18, 9, 0, 0, 0, time.UTC)
	plan := buildPlan(&analysis.ProfileAnalysisResponse{}, "user-1", now)

	if plan.FocusTopic != "Pending sync" {
		t.Fatalf("FocusTopic = %q, want Pending sync", plan.FocusTopic)
	}
	if len(plan.Items) != 0 {
		t.Fatalf("len(Items) = %d, want 0", len(plan.Items))
	}
}

func TestBuildPlanSkipsSolvedProblems(t *testing.T) {
	now := time.Date(2026, 5, 18, 9, 0, 0, 0, time.UTC)
	result := plannerTestAnalysis("Binary Search", "1200-1400")
	practice := PracticeContext{
		SolvedKeys: map[string]struct{}{
			"leetcode:search-in-rotated-sorted-array": {},
		},
		SolvedURLs: map[string]struct{}{
			normalizeURL("https://leetcode.com/problems/koko-eating-bananas/"): {},
		},
	}

	plan := buildPlanWithPractice(result, "user-1", now, practice, nil)
	for _, item := range plan.Items {
		if item.URL == "https://leetcode.com/problems/search-in-rotated-sorted-array/" || item.URL == "https://leetcode.com/problems/koko-eating-bananas/" {
			t.Fatalf("recommended solved problem: %#v", item)
		}
	}
}

func TestBuildPlanExposesRecentVarietySignal(t *testing.T) {
	now := time.Date(2026, 5, 18, 9, 0, 0, 0, time.UTC)
	result := plannerTestAnalysis("Graphs", "1400-1700")
	practice := PracticeContext{
		SolvedKeys: map[string]struct{}{},
		SolvedURLs: map[string]struct{}{},
		RecentSolved: []PracticeProblem{
			{Platform: "leetcode", Title: "Number of Islands", Tags: []string{"graph"}},
			{Platform: "leetcode", Title: "Clone Graph", Tags: []string{"graphs"}},
			{Platform: "codeforces", Title: "Two Buttons", Tags: []string{"dfs and similar"}},
		},
	}

	plan := buildPlanWithPractice(result, "user-1", now, practice, nil)
	if plan.RecentVariety.WindowSize != 3 {
		t.Fatalf("WindowSize = %d, want 3", plan.RecentVariety.WindowSize)
	}
	if len(plan.RecentVariety.AvoidedTopics) == 0 || plan.RecentVariety.AvoidedTopics[0] != "Graphs" {
		t.Fatalf("expected Graphs as a recent-heavy topic, got %#v", plan.RecentVariety.AvoidedTopics)
	}
}

func plannerTestAnalysis(topic string, band string) *analysis.ProfileAnalysisResponse {
	return &analysis.ProfileAnalysisResponse{
		Mode: "all",
		Coverage: analysis.AnalysisCoverage{
			IncludedPlatforms: []string{"leetcode", "codeforces"},
			DataConfidence:    "high",
		},
		DifficultyAnalysis: analysis.DifficultyAnalysis{
			RecommendedBand: band,
		},
		TopicAnalysis: analysis.TopicAnalysis{
			Weak: []analysis.TopicSignalDetail{
				{
					Topic:           topic,
					Solved:          3,
					ExpectedSolved:  12,
					CoveragePercent: 25,
					Importance:      "high",
					Reason:          topic + " is below the expected evidence for this level.",
				},
			},
		},
	}
}
