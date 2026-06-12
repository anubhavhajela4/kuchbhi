package analysis

import (
	"context"
	"testing"
	"time"

	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
)

func TestBuildProfileAnalysisUsesSyncedPlatformEvidence(t *testing.T) {
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	currentRating := 1540
	data := &profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:       "codeforces",
				Handle:         "tourist",
				Status:         "active",
				DataConfidence: "high",
				TotalSolved:    120,
				EasySolved:     40,
				MediumSolved:   65,
				HardSolved:     15,
				AvatarURL:      "https://example.com/cf-avatar.png",
				TopicStats: []analysisTopicStat{
					{Name: "implementation", Solved: 45},
					{Name: "graphs", Solved: 12},
					{Name: "dp", Solved: 5},
				},
				ContestRanking: analysisContestRanking{CurrentRating: &currentRating},
				Window30Days: profilesync.ActivityWindow{
					ActiveDays:          8,
					AcceptedSubmissions: 18,
					Submissions:         30,
					CurrentStreakDays:   2,
					DailyActivity: []profilesync.DailyActivity{
						{Date: "2026-05-12", Submitted: 2, Accepted: 1},
						{Date: "2026-05-13", Submitted: 3, Accepted: 2},
						{Date: "2026-05-14", Submitted: 1, Accepted: 1},
					},
				},
			},
		},
		Ratings: []analysisRatingEvent{
			{Platform: "codeforces", NewRating: 1480, RatedAt: now.AddDate(0, 0, -45)},
			{Platform: "codeforces", NewRating: 1540, RatedAt: now.AddDate(0, 0, -5)},
		},
		RecentProblems: []analysisRecentProblem{
			{
				Platform:    "codeforces",
				Title:       "Graph Paths",
				URL:         "https://codeforces.com/problemset/problem/1/A",
				Verdict:     "OK",
				SubmittedAt: now.Add(-2 * time.Hour),
				Difficulty:  &currentRating,
				Tags:        []string{"graphs"},
			},
		},
	}

	result := buildProfileAnalysis(data, now, "codeforces")

	if result.Overview.TotalSolved != 120 {
		t.Fatalf("expected total solved 120, got %d", result.Overview.TotalSolved)
	}
	if result.RatingAnalysis.Change90Days != 60 {
		t.Fatalf("expected 90 day rating change 60, got %d", result.RatingAnalysis.Change90Days)
	}
	if result.DifficultyAnalysis.RecommendedBand != "1400-1700" {
		t.Fatalf("expected recommended band 1400-1700, got %q", result.DifficultyAnalysis.RecommendedBand)
	}
	if len(result.TopicAnalysis.Strong) == 0 || result.TopicAnalysis.Strong[0].Topic != "Implementation" {
		t.Fatalf("expected implementation as top strength, got %#v", result.TopicAnalysis.Strong)
	}
	if len(result.Recommendations) != 0 || len(result.AIInsights) != 0 {
		t.Fatalf("expected coaching copy to wait for AI output, got recommendations=%#v insights=%#v", result.Recommendations, result.AIInsights)
	}
	if result.Velocity.AcceptedPerActiveDay30 == 0 {
		t.Fatal("expected velocity metrics from activity window")
	}
	if result.Benchmark.CoreCoverage == 0 || len(result.Benchmark.Topics) == 0 {
		t.Fatalf("expected benchmark coverage, got %#v", result.Benchmark)
	}
	if len(result.Evidence.Items) == 0 {
		t.Fatal("expected evidence drilldown items")
	}
	if result.QuestionQuality.Score == 0 || len(result.QuestionQuality.Items) != 1 {
		t.Fatalf("expected recent question quality scoring, got %#v", result.QuestionQuality)
	}
	if result.ProfileNarrative.Source != "ai-unavailable" || len(result.ProfileNarrative.Strengths) != 0 || len(result.ProfileNarrative.Weaknesses) != 0 || len(result.ProfileNarrative.BehaviorPatterns) != 0 {
		t.Fatalf("expected empty AI-owned profile narrative fallback, got %#v", result.ProfileNarrative)
	}
	if result.ModeFocus.Mode != "codeforces" || result.ModeFocus.Score == 0 || len(result.ModeFocus.Checklist) == 0 {
		t.Fatalf("expected backend mode focus metrics, got %#v", result.ModeFocus)
	}
	if result.FlexCard.Title == "" || result.FlexCard.OverallScore == 0 || len(result.FlexCard.Metrics) != 6 {
		t.Fatalf("expected generated flex card, got %#v", result.FlexCard)
	}
	if result.FlexCard.PhotoURL != "https://example.com/cf-avatar.png" {
		t.Fatalf("expected profile avatar to be used for flex card, got %q", result.FlexCard.PhotoURL)
	}
}

func TestFlexCardScoringSeparatesCareerStrengthFromRecentForm(t *testing.T) {
	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)

	elite := buildProfileAnalysis(&profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:         "codeforces",
				Handle:           "tourist",
				Status:           "active",
				DataConfidence:   "high",
				TotalSolved:      2600,
				TotalAccepted:    2400,
				TotalSubmissions: 3600,
				CareerActiveDays: 820,
				EasySolved:       350,
				MediumSolved:     980,
				HardSolved:       1270,
				TopicStats: []analysisTopicStat{
					{Name: "math", Solved: 420},
					{Name: "constructive algorithms", Solved: 380},
					{Name: "dynamic programming", Solved: 330},
					{Name: "graphs", Solved: 260},
					{Name: "data structures", Solved: 240},
				},
				ContestRanking: analysisContestRanking{CurrentRating: intPtr(3428), MaxRating: intPtr(4009), ContestCount: 303},
				Window30Days:   profilesync.ActivityWindow{},
			},
		},
		Ratings: touristLikeRatingEvents(now),
	}, now, "codeforces")

	if elite.FlexCard.OverallScore < 98 {
		t.Fatalf("expected tourist-like career OVR to stay elite, got card=%#v", elite.FlexCard)
	}
	if elite.FlexCard.FormScore >= 35 {
		t.Fatalf("expected inactive elite form to stay low, got %d", elite.FlexCard.FormScore)
	}
	if scoreForMetric(elite.FlexCard, "Speed") < 85 {
		t.Fatalf("expected elite contest ranks to produce high speed, got %#v", elite.FlexCard.Metrics)
	}
	if scoreForMetric(elite.FlexCard, "Consistency") < 80 {
		t.Fatalf("expected career active days and contests to produce strong consistency, got %#v", elite.FlexCard.Metrics)
	}

	activeSpecialist := buildProfileAnalysis(&profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:         "codeforces",
				Handle:           "active1600",
				Status:           "active",
				DataConfidence:   "high",
				TotalSolved:      360,
				TotalAccepted:    330,
				TotalSubmissions: 520,
				CareerActiveDays: 140,
				EasySolved:       120,
				MediumSolved:     190,
				HardSolved:       50,
				TopicStats: []analysisTopicStat{
					{Name: "implementation", Solved: 95},
					{Name: "greedy", Solved: 75},
					{Name: "binary search", Solved: 48},
					{Name: "dynamic programming", Solved: 42},
				},
				ContestRanking: analysisContestRanking{CurrentRating: intPtr(1600), MaxRating: intPtr(1700), ContestCount: 42},
				Window30Days: profilesync.ActivityWindow{
					ActiveDays:          18,
					AcceptedSubmissions: 72,
					Submissions:         105,
					CurrentStreakDays:   5,
					DailyActivity:       activeDailyActivity(now, 18, 6, 4),
				},
			},
		},
		Ratings: activeSpecialistRatingEvents(now),
	}, now, "codeforces")

	if activeSpecialist.FlexCard.OverallScore < 58 || activeSpecialist.FlexCard.OverallScore > 82 {
		t.Fatalf("expected active 1600-ish user to land in a mid/high band, got card=%#v", activeSpecialist.FlexCard)
	}
	if activeSpecialist.FlexCard.FormScore < 70 {
		t.Fatalf("expected recent activity to produce strong form, got %d", activeSpecialist.FlexCard.FormScore)
	}

	beginner := buildProfileAnalysis(&profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:         "codeforces",
				Handle:           "beginner",
				Status:           "active",
				DataConfidence:   "medium",
				TotalSolved:      25,
				TotalAccepted:    22,
				TotalSubmissions: 70,
				CareerActiveDays: 12,
				EasySolved:       20,
				MediumSolved:     5,
				TopicStats:       []analysisTopicStat{{Name: "implementation", Solved: 14}},
				ContestRanking:   analysisContestRanking{CurrentRating: intPtr(900), MaxRating: intPtr(1050), ContestCount: 4},
				Window30Days:     profilesync.ActivityWindow{},
			},
		},
		Ratings: []analysisRatingEvent{
			{Platform: "codeforces", NewRating: 900, Rank: 8000, RatedAt: now.AddDate(0, -4, 0)},
		},
	}, now, "codeforces")

	if beginner.FlexCard.OverallScore >= 50 {
		t.Fatalf("expected low-rated inactive beginner OVR to stay modest, got card=%#v", beginner.FlexCard)
	}
	if beginner.FlexCard.FormScore >= 25 {
		t.Fatalf("expected low-rated inactive beginner form to stay low, got %d", beginner.FlexCard.FormScore)
	}
}

func TestBuildProfileAnalysisSupportsModeFilteringAndAggregateRatingPriority(t *testing.T) {
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	codeforcesRating := 1300
	leetCodeRating := 1800
	codeChefRating := 2100
	data := &profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:       "codeforces",
				Handle:         "cf_user",
				Status:         "active",
				DataConfidence: "medium",
				TotalSolved:    100,
				MediumSolved:   60,
				TopicStats:     []analysisTopicStat{{Name: "greedy", Solved: 40}},
				ContestRanking: analysisContestRanking{CurrentRating: &codeforcesRating},
				Window30Days: profilesync.ActivityWindow{
					ActiveDays:          4,
					AcceptedSubmissions: 8,
					Submissions:         12,
				},
			},
			{
				Platform:       "leetcode",
				Handle:         "lc_user",
				Status:         "active",
				DataConfidence: "high",
				TotalSolved:    200,
				MediumSolved:   120,
				HardSolved:     30,
				TopicStats:     []analysisTopicStat{{Name: "array", Solved: 90}},
				ContestRanking: analysisContestRanking{CurrentRating: &leetCodeRating},
				Window30Days: profilesync.ActivityWindow{
					ActiveDays:          6,
					AcceptedSubmissions: 10,
					Submissions:         14,
				},
			},
			{
				Platform:       "codechef",
				Handle:         "cc_user",
				Status:         "active",
				DataConfidence: "medium",
				TotalSolved:    50,
				ContestRanking: analysisContestRanking{CurrentRating: &codeChefRating},
				Window30Days: profilesync.ActivityWindow{
					ActiveDays:  2,
					Submissions: 4,
				},
			},
		},
		Ratings: []analysisRatingEvent{
			{Platform: "codeforces", NewRating: 1280, RatedAt: now.AddDate(0, 0, -40)},
			{Platform: "codeforces", NewRating: 1300, RatedAt: now.AddDate(0, 0, -2)},
			{Platform: "leetcode", NewRating: 1720, RatedAt: now.AddDate(0, 0, -40)},
			{Platform: "leetcode", NewRating: 1800, RatedAt: now.AddDate(0, 0, -2)},
			{Platform: "codechef", NewRating: 2200, RatedAt: now.AddDate(0, 0, -40)},
			{Platform: "codechef", NewRating: 2100, RatedAt: now.AddDate(0, 0, -2)},
		},
	}

	aggregate := buildProfileAnalysis(data, now, "all")
	if aggregate.RatingAnalysis.PrimaryPlatform != "codeforces" {
		t.Fatalf("expected codeforces to be aggregate primary rating signal, got %q", aggregate.RatingAnalysis.PrimaryPlatform)
	}
	if aggregate.Overview.TotalSolved != 350 {
		t.Fatalf("expected aggregate solved count 350, got %d", aggregate.Overview.TotalSolved)
	}

	leetcodeOnly := buildProfileAnalysis(filterAnalysisData(data, "leetcode"), now, "leetcode")
	if leetcodeOnly.RatingAnalysis.PrimaryPlatform != "leetcode" {
		t.Fatalf("expected leetcode primary rating in leetcode mode, got %q", leetcodeOnly.RatingAnalysis.PrimaryPlatform)
	}
	if len(leetcodeOnly.PlatformBreakdown) != 1 || leetcodeOnly.PlatformBreakdown[0].Platform != "leetcode" {
		t.Fatalf("expected only leetcode platform breakdown, got %#v", leetcodeOnly.PlatformBreakdown)
	}
	if leetcodeOnly.Overview.TotalSolved != 200 {
		t.Fatalf("expected leetcode solved count 200, got %d", leetcodeOnly.Overview.TotalSolved)
	}
	if leetcodeOnly.ModeFocus.Mode != "leetcode" || leetcodeOnly.ModeFocus.Score == 0 || len(leetcodeOnly.ModeFocus.Checklist) == 0 {
		t.Fatalf("expected leetcode mode focus metrics, got %#v", leetcodeOnly.ModeFocus)
	}
}

func TestRecentProblemFromActivityDetailBuildsFallbackQuestionEvidence(t *testing.T) {
	problem, ok := recentProblemFromActivityDetail("leetcode", profilesync.RecentProblemDetail{
		Title:         "Two Sum",
		TitleSlug:     "two-sum",
		StatusDisplay: "Accepted",
		Language:      "golang",
		Difficulty:    "Easy",
		TopicTags:     []string{"array", "hash-table"},
		SubmittedAt:   "2026-05-11T12:30:00Z",
	})
	if !ok {
		t.Fatal("expected leetcode recent detail to be converted")
	}
	if problem.URL != "https://leetcode.com/problems/two-sum/" {
		t.Fatalf("unexpected leetcode URL: %q", problem.URL)
	}
	if problem.Difficulty == nil || *problem.Difficulty != 1 {
		t.Fatalf("expected leetcode Easy difficulty value 1, got %#v", problem.Difficulty)
	}
	if len(problem.Tags) != 2 {
		t.Fatalf("expected topic tags to be preserved, got %#v", problem.Tags)
	}

	codeforces, ok := recentProblemFromActivityDetail("codeforces", profilesync.RecentProblemDetail{
		Title:         "A. Helpful Maths",
		TitleSlug:     "339:A",
		StatusDisplay: "OK",
		Difficulty:    "<=1200",
		SubmittedAt:   "2026-05-10T10:00:00Z",
	})
	if !ok {
		t.Fatal("expected codeforces recent detail to be converted")
	}
	if codeforces.URL != "https://codeforces.com/problemset/problem/339/A" {
		t.Fatalf("unexpected codeforces URL: %q", codeforces.URL)
	}
	if codeforces.Difficulty == nil || *codeforces.Difficulty != 1200 {
		t.Fatalf("expected codeforces bucket to become 1200, got %#v", codeforces.Difficulty)
	}
}

func TestTopicWeaknessUsesLevelExpectationsInsteadOfNicheLowCounts(t *testing.T) {
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	codeforcesRating := 1650
	data := &profileAnalysisData{
		Platforms: []platformAnalysisData{
			{
				Platform:       "codeforces",
				Handle:         "cf_user",
				Status:         "active",
				DataConfidence: "high",
				TotalSolved:    260,
				TopicStats: []analysisTopicStat{
					{Name: "greedy", Solved: 90},
					{Name: "math", Solved: 75},
					{Name: "implementation", Solved: 70},
					{Name: "dp", Solved: 8},
					{Name: "graphs", Solved: 4},
					{Name: "communication", Solved: 1},
					{Name: "rolling hash", Solved: 1},
				},
				ContestRanking: analysisContestRanking{CurrentRating: &codeforcesRating},
			},
		},
	}

	result := buildProfileAnalysis(data, now, "codeforces")
	weakTopics := append(append([]TopicSignalDetail{}, result.TopicAnalysis.Weak...), result.TopicAnalysis.Gaps...)

	if containsTopic(weakTopics, "Communication") || containsTopic(weakTopics, "Rolling Hash") {
		t.Fatalf("expected niche low-count tags to be ignored as weaknesses, got weak=%#v gaps=%#v", result.TopicAnalysis.Weak, result.TopicAnalysis.Gaps)
	}
	if !containsTopic(weakTopics, "Dynamic Programming") || !containsTopic(weakTopics, "Graphs") {
		t.Fatalf("expected under-covered core topics as weaknesses, got weak=%#v gaps=%#v", result.TopicAnalysis.Weak, result.TopicAnalysis.Gaps)
	}
}

func TestApplyAICoachPrependsAIOutputWithoutDroppingDeterministicSignals(t *testing.T) {
	result := &ProfileAnalysisResponse{
		Recommendations: []AnalysisRecommendation{{ID: "deterministic", Title: "Train around 1200-1400"}},
		AIInsights:      []AIInsight{{Title: "Deterministic insight", Insight: "Use synced metrics.", Evidence: "10 solved", Confidence: 70}},
	}
	service := NewService(nil, staticCoachProvider{
		response: AICoachResponse{
			Insights: []AIInsight{
				{Title: "AI focus", Insight: "Prioritize graph recognition.", Evidence: "Graphs has 4 solved vs 40 greedy.", Confidence: 84},
			},
			ProfileNarrative: ProfileNarrative{
				Strengths: []ProfileNarrativeItem{
					{Title: "Rating base", Detail: "The rating is meaningful.", Evidence: "1540 current rating.", Confidence: 82},
				},
			},
			FlexCard: FlexCard{
				Title:   "Metric Ace",
				Trait:   "Pattern Brain",
				Tagline: "1540 rating with math-heavy strengths and a clear graph gap.",
			},
			Recommendations: []AnalysisRecommendation{
				{
					ID:         "ai-coach-primary",
					Priority:   "high",
					Title:      "Run a graph block",
					Reason:     "Graph evidence is low relative to stronger topics.",
					Actions:    []string{"Solve two graph problems in the target band."},
					Confidence: 82,
				},
			},
		},
	})

	service.applyAICoach(context.Background(), result)

	if len(result.AIInsights) != 2 || result.AIInsights[0].Title != "AI focus" {
		t.Fatalf("expected AI insight to be prepended, got %#v", result.AIInsights)
	}
	if len(result.Recommendations) != 2 || result.Recommendations[0].ID != "ai-coach-primary" {
		t.Fatalf("expected AI recommendation to be prepended, got %#v", result.Recommendations)
	}
	if result.ProfileNarrative.Source != "ai" || len(result.ProfileNarrative.Strengths) != 1 {
		t.Fatalf("expected AI profile narrative to replace fallback, got %#v", result.ProfileNarrative)
	}
	if result.FlexCard.Source != "ai-polished" || result.FlexCard.Title != "Metric Ace" || result.FlexCard.Trait != "Pattern Brain" {
		t.Fatalf("expected AI flex card copy to polish deterministic card, got %#v", result.FlexCard)
	}
}

func TestDecodeCoachJSONRepairsLiteralNewlinesInsideStrings(t *testing.T) {
	coach, err := decodeCoachJSON(`{
		"insights": [
			{
				"title": "Rhythm",
				"insight": "Line one
line two",
				"evidence": "10 active days",
				"confidence": 80
			}
		],
		"profileNarrative": {
			"strengths": [],
			"weaknesses": [],
			"behaviorPatterns": []
		},
		"flexCard": {},
		"recommendations": []
	}`)
	if err != nil {
		t.Fatalf("expected decoder to repair literal newline in string, got %v", err)
	}
	if len(coach.Insights) != 1 || coach.Insights[0].Insight != "Line one\nline two" {
		t.Fatalf("unexpected decoded coach response: %#v", coach)
	}
}

func TestDecodeCoachJSONCoercesSchemaAdjacentOpenRouterOutput(t *testing.T) {
	coach, err := decodeCoachJSON(`{
		"insights": {
			"overallPerformance": "You have solved 757 problems with a current rating of 1619."
		},
		"profileNarrative": {
			"strengths": [
				"Strong proficiency in Math with 82 solved problems.",
				"High volume is visible from 757 total solves."
			],
			"weaknesses": [
				"No solved problems in Heap: 0 solved vs 10 expected.",
				"Only 10 active days in the last 30 days."
			],
			"behaviorPatterns": [
				"Practice appears bursty with 10 active days in 30.",
				"Rating growth is modest at +30 over 90 days."
			]
		},
		"flexCard": {
			"title": "Math Maestro",
			"trait": "Pattern Brain",
			"tagline": "757 solved and 1619 rating with a clear consistency gap."
		},
		"recommendations": [
			"Allocate focused sessions on Heap to close the 0 vs 10 expected gap."
		]
	}`)
	if err != nil {
		t.Fatalf("expected decoder to coerce schema-adjacent AI output, got %v", err)
	}

	sanitized := sanitizeCoachResponse(coach)
	if len(sanitized.Insights) != 1 || sanitized.Insights[0].Title != "Overall Performance" {
		t.Fatalf("expected coerced insight, got %#v", sanitized.Insights)
	}
	if len(sanitized.ProfileNarrative.Strengths) != 2 || len(sanitized.ProfileNarrative.Weaknesses) != 2 || len(sanitized.ProfileNarrative.BehaviorPatterns) != 2 {
		t.Fatalf("expected coerced narrative items, got %#v", sanitized.ProfileNarrative)
	}
	if sanitized.FlexCard.Title != "Math Maestro" || sanitized.FlexCard.Trait != "Pattern Brain" {
		t.Fatalf("expected flex card copy to be preserved, got %#v", sanitized.FlexCard)
	}
	if len(sanitized.Recommendations) != 1 || len(sanitized.Recommendations[0].Actions) == 0 {
		t.Fatalf("expected coerced recommendation, got %#v", sanitized.Recommendations)
	}
}

func TestSanitizeCoachResponseKeepsTwoInsightsAndThreeRecommendations(t *testing.T) {
	coach := AICoachResponse{
		Insights: []AIInsight{
			{Title: "First", Insight: "First insight", Evidence: "1 signal", Confidence: 80},
			{Title: "Second", Insight: "Second insight", Evidence: "2 signal", Confidence: 80},
			{Title: "Third", Insight: "Third insight", Evidence: "3 signal", Confidence: 80},
		},
		Recommendations: []AnalysisRecommendation{
			{ID: "primary", Priority: "high", Title: "One", Reason: "Reason 1", Actions: []string{"Action 1"}, Confidence: 80},
			{ID: "secondary", Priority: "medium", Title: "Two", Reason: "Reason 2", Actions: []string{"Action 2"}, Confidence: 80},
			{ID: "tertiary", Priority: "low", Title: "Three", Reason: "Reason 3", Actions: []string{"Action 3"}, Confidence: 80},
			{ID: "extra", Priority: "low", Title: "Four", Reason: "Reason 4", Actions: []string{"Action 4"}, Confidence: 80},
		},
	}

	sanitized := sanitizeCoachResponse(coach)
	if len(sanitized.Insights) != 2 {
		t.Fatalf("expected two insights, got %#v", sanitized.Insights)
	}
	if len(sanitized.Recommendations) != 3 {
		t.Fatalf("expected three recommendations, got %#v", sanitized.Recommendations)
	}
	if sanitized.Recommendations[0].ID != "ai-primary" || sanitized.Recommendations[2].ID != "ai-tertiary" {
		t.Fatalf("expected recommendation ids to be normalized, got %#v", sanitized.Recommendations)
	}
}

func TestOpenRouterCoachProviderModelOrderDeduplicatesFallbacks(t *testing.T) {
	provider := NewOpenRouterCoachProvider("test-key", "deepseek/deepseek-v4-flash:free", nil)
	models := provider.coachModelOrder()

	if len(models) != 2 {
		t.Fatalf("expected primary plus one deduplicated fallback, got %#v", models)
	}
	if models[0] != "deepseek/deepseek-v4-flash:free" || models[1] != "openai/gpt-oss-20b:free" {
		t.Fatalf("unexpected model order: %#v", models)
	}
}

func TestOpenRouterCoachProviderPrioritizesStableFallbacksBeforeAuto(t *testing.T) {
	provider := NewOpenRouterCoachProvider("test-key", "openrouter/auto:free", nil)
	models := provider.coachModelOrder()

	if len(models) != 3 {
		t.Fatalf("expected two stable models plus auto fallback, got %#v", models)
	}
	if models[0] != "deepseek/deepseek-v4-flash:free" || models[1] != "openai/gpt-oss-20b:free" || models[2] != "openrouter/auto:free" {
		t.Fatalf("unexpected model order for auto: %#v", models)
	}
}

func TestApplyAICoachDoesNotOverwritePersistedFlexCard(t *testing.T) {
	result := &ProfileAnalysisResponse{
		FlexCard: FlexCard{
			Title:   "Stable Card",
			Trait:   "Saved Trait",
			Tagline: "Saved tagline.",
			Source:  "persisted",
		},
	}
	service := NewService(nil, staticCoachProvider{
		response: AICoachResponse{
			FlexCard: FlexCard{
				Title:   "New Card",
				Trait:   "New Trait",
				Tagline: "New tagline.",
			},
		},
	})

	service.applyAICoach(context.Background(), result)

	if result.FlexCard.Title != "Stable Card" || result.FlexCard.Trait != "Saved Trait" || result.FlexCard.Tagline != "Saved tagline." || result.FlexCard.Source != "persisted" {
		t.Fatalf("expected persisted flex card copy to remain stable, got %#v", result.FlexCard)
	}
}

func intPtr(value int) *int {
	return &value
}

func scoreForMetric(card FlexCard, name string) int {
	for _, metric := range card.Metrics {
		if metric.Name == name {
			return metric.Score
		}
	}
	return 0
}

func touristLikeRatingEvents(now time.Time) []analysisRatingEvent {
	events := make([]analysisRatingEvent, 0, 303)
	for index := 0; index < 303; index++ {
		rating := 1700 + index*6
		rank := 35
		if index%9 == 0 {
			rank = 1
		} else if index > 282 {
			rank = 10
		}
		events = append(events, analysisRatingEvent{
			Platform:  "codeforces",
			NewRating: rating,
			Rank:      rank,
			RatedAt:   now.AddDate(-8, 0, index),
		})
	}
	events[250].NewRating = 4009
	events[len(events)-1].NewRating = 3428
	events[len(events)-1].RatedAt = now.AddDate(0, 0, -120)
	return events
}

func activeSpecialistRatingEvents(now time.Time) []analysisRatingEvent {
	events := make([]analysisRatingEvent, 0, 42)
	for index := 0; index < 42; index++ {
		events = append(events, analysisRatingEvent{
			Platform:  "codeforces",
			NewRating: 1200 + index*10,
			Rank:      500 - index*4,
			RatedAt:   now.AddDate(0, -10, index*7),
		})
	}
	events[33].NewRating = 1520
	events[len(events)-1].NewRating = 1600
	events[len(events)-1].Rank = 260
	events[len(events)-1].RatedAt = now.AddDate(0, 0, -6)
	return events
}

func activeDailyActivity(now time.Time, days int, submitted int, accepted int) []profilesync.DailyActivity {
	activity := make([]profilesync.DailyActivity, 0, days)
	for offset := days - 1; offset >= 0; offset-- {
		activity = append(activity, profilesync.DailyActivity{
			Date:      now.AddDate(0, 0, -offset).Format("2006-01-02"),
			Submitted: submitted,
			Accepted:  accepted,
		})
	}
	return activity
}

func TestSoftAICoachErrorsDoNotReplaceDeterministicSignals(t *testing.T) {
	result := &ProfileAnalysisResponse{
		Recommendations: []AnalysisRecommendation{{ID: "deterministic", Title: "Train around 1200-1400"}},
		AIInsights:      []AIInsight{{Title: "Deterministic insight", Insight: "Use synced metrics.", Evidence: "10 solved", Confidence: 70}},
	}
	service := NewService(nil, staticCoachProvider{err: context.Canceled})

	service.applyAICoach(context.Background(), result)

	if len(result.AIInsights) != 1 || result.AIInsights[0].Title != "Deterministic insight" {
		t.Fatalf("expected deterministic insight to remain unchanged, got %#v", result.AIInsights)
	}
	if len(result.Recommendations) != 1 || result.Recommendations[0].ID != "deterministic" {
		t.Fatalf("expected deterministic recommendation to remain unchanged, got %#v", result.Recommendations)
	}
	if !isSoftAICoachError(context.Canceled) {
		t.Fatal("expected context cancellation to be classified as soft AI coach error")
	}
	if isSoftAICoachError(context.DeadlineExceeded) {
		t.Fatal("expected deadline exceeded to be logged as an AI availability failure")
	}
}

type staticCoachProvider struct {
	response AICoachResponse
	err      error
}

func (provider staticCoachProvider) GenerateCoach(ctx context.Context, result *ProfileAnalysisResponse) (AICoachResponse, error) {
	return provider.response, provider.err
}

func containsTopic(topics []TopicSignalDetail, topic string) bool {
	for _, item := range topics {
		if item.Topic == topic {
			return true
		}
	}
	return false
}
