package comparison

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
)

type LeetCodeClient interface {
	FetchProfile(ctx context.Context, handle string) (*leetcode.Profile, error)
}

type CodeforcesClient interface {
	FetchProfile(ctx context.Context, handle string) (*codeforces.Profile, error)
}

type CodeChefClient interface {
	FetchProfile(ctx context.Context, handle string) (*codechef.Profile, error)
}

type Service struct {
	analysisSvc *analysis.Service
	aiCoach     *AICoachProvider
	leetcode    LeetCodeClient
	codeforces  CodeforcesClient
	codechef    CodeChefClient
}

func NewService(
	analysisSvc *analysis.Service,
	aiCoach *AICoachProvider,
	leetcode LeetCodeClient,
	codeforces CodeforcesClient,
	codechef CodeChefClient,
) *Service {
	return &Service{
		analysisSvc: analysisSvc,
		aiCoach:     aiCoach,
		leetcode:    leetcode,
		codeforces:  codeforces,
		codechef:    codechef,
	}
}

func (s *Service) CompareProfiles(ctx context.Context, userAId, userBId, userAName, userBName, platform string) (*ComparisonResponse, error) {
	var metricsA, metricsB extractedMetrics
	var err error

	if platform == "all" {
		dataA, err := s.analysisSvc.GetProfileAnalysis(ctx, userAId, platform)
		if err != nil {
			return nil, fmt.Errorf("get analysis for user A: %w", err)
		}
		dataB, err := s.analysisSvc.GetProfileAnalysis(ctx, userBId, platform)
		if err != nil {
			return nil, fmt.Errorf("get analysis for user B: %w", err)
		}

		metricsA = extractMetrics(dataA)
		metricsB = extractMetrics(dataB)
	} else {
		metricsA, err = s.fetchLiveMetrics(ctx, userAId, platform)
		if err != nil {
			return nil, fmt.Errorf("fetch live metrics for user A: %w", err)
		}
		metricsB, err = s.fetchLiveMetrics(ctx, userBId, platform)
		if err != nil {
			return nil, fmt.Errorf("fetch live metrics for user B: %w", err)
		}
	}

	resp := &ComparisonResponse{
		UserA:             userAName,
		UserB:             userBName,
		Platform:          platform,
		CategoryScores:    CategoryScores{},
		MetricComparisons: []MetricComparison{},
	}

	formatInt := func(v float64) string { return fmt.Sprintf("%d", int(v)) }
	formatPct := func(v float64) string { return fmt.Sprintf("%.1f%%", v) }
	formatFloat := func(v float64) string { return fmt.Sprintf("%.2f", v) }

	hasAIResult := false
	if s.aiCoach != nil {
		ctxTimeout, cancel := context.WithTimeout(ctx, 35*time.Second)
		defer cancel()
		aiResp, err := s.aiCoach.GenerateComparisonInsights(ctxTimeout, userAName, userBName, platform, metricsA, metricsB)
		if err == nil && aiResp != nil {
			resp.MetricComparisons = aiResp.MetricComparisons
			resp.CategoryScores = aiResp.CategoryScores
			resp.AIInsights = aiResp.Insights
			resp.Narrative = aiResp.Narrative
			resp.WinnerHighlights = aiResp.WinnerHighlights
			hasAIResult = true
		}
	}

	// Fallback to mathematical comparison logic if AI client fails or is unconfigured
	if !hasAIResult {
		addMetric := func(name string, valA, valB float64, format func(float64) string, weight int, category string, explanation string) {
			winner := "Tie"
			pointsA := 0
			pointsB := 0

			if math.Abs(valA-valB) > 0.001 {
				if valA > valB {
					winner = "A"
					pointsA = weight
				} else {
					winner = "B"
					pointsB = weight
				}
			} else {
				pointsA = weight / 2
				pointsB = weight / 2
			}

			resp.MetricComparisons = append(resp.MetricComparisons, MetricComparison{
				MetricName:     name,
				UserAValue:     valA,
				UserBValue:     valB,
				UserAFormatted: format(valA),
				UserBFormatted: format(valB),
				Winner:         winner,
				PointsAwarded:  weight,
				Explanation:    explanation,
			})

			switch category {
			case "ProblemSolving":
				resp.CategoryScores.ProblemSolving.UserA += pointsA
				resp.CategoryScores.ProblemSolving.UserB += pointsB
			case "Contest":
				resp.CategoryScores.Contest.UserA += pointsA
				resp.CategoryScores.Contest.UserB += pointsB
			case "Consistency":
				resp.CategoryScores.Consistency.UserA += pointsA
				resp.CategoryScores.Consistency.UserB += pointsB
			case "Efficiency":
				resp.CategoryScores.Efficiency.UserA += pointsA
				resp.CategoryScores.Efficiency.UserB += pointsB
			case "LearningDepth":
				resp.CategoryScores.LearningDepth.UserA += pointsA
				resp.CategoryScores.LearningDepth.UserB += pointsB
			case "Growth":
				resp.CategoryScores.Growth.UserA += pointsA
				resp.CategoryScores.Growth.UserB += pointsB
			}
		}

		// Problem Quality Score
		qualityA := float64(metricsA.EasySolved*1 + metricsA.MediumSolved*3 + metricsA.HardSolved*5)
		qualityB := float64(metricsB.EasySolved*1 + metricsB.MediumSolved*3 + metricsB.HardSolved*5)
		addMetric("Problem Quality Score", qualityA, qualityB, formatInt, 30, "ProblemSolving", "Evaluates weighted complexity depth rather than farming easy tasks.")

		// Contest Power
		contestPowerA := float64(metricsA.CurrentRating)*0.6 + float64(metricsA.MaxRating)*0.4 + float64(metricsA.ActiveDays30)*10.0
		contestPowerB := float64(metricsB.CurrentRating)*0.6 + float64(metricsB.MaxRating)*0.4 + float64(metricsB.ActiveDays30)*10.0
		addMetric("Contest Power", contestPowerA, contestPowerB, formatInt, 30, "Contest", "Represents actual competitive tournament strength.")

		// Efficiency Index
		efficiencyA := metricsA.AcceptanceRate
		if metricsA.SubmissionsPerActiveDay > 0 {
			efficiencyA = metricsA.AcceptanceRate * (metricsA.AcceptedPerActiveDay / metricsA.SubmissionsPerActiveDay)
		}
		efficiencyB := metricsB.AcceptanceRate
		if metricsB.SubmissionsPerActiveDay > 0 {
			efficiencyB = metricsB.AcceptanceRate * (metricsB.AcceptedPerActiveDay / metricsB.SubmissionsPerActiveDay)
		}
		addMetric("Efficiency Index", efficiencyA, efficiencyB, formatPct, 20, "Efficiency", "Measures clean problem solving versus brute force submissions.")

		// Growth Momentum
		growthValA := 2.0
		if metricsA.AcceptedPerActiveDay > 3.0 {
			growthValA = 3.0
		} else if metricsA.AcceptedPerActiveDay < 0.5 {
			growthValA = 1.0
		}
		growthValB := 2.0
		if metricsB.AcceptedPerActiveDay > 3.0 {
			growthValB = 3.0
		} else if metricsB.AcceptedPerActiveDay < 0.5 {
			growthValB = 1.0
		}
		formatGrowth := func(v float64) string {
			if v >= 3.0 { return "Rising" }
			if v >= 2.0 { return "Stable" }
			return "Declining"
		}
		addMetric("Growth Momentum", growthValA, growthValB, formatGrowth, 15, "Growth", "Measures velocity and active improvement direction.")

		// Clutch Factor
		clutchA := (float64(metricsA.HardSolved) / (float64(metricsA.TotalSolved) + 1.0)) * 500.0
		if clutchA > 100.0 { clutchA = 100.0 }
		clutchB := (float64(metricsB.HardSolved) / (float64(metricsB.TotalSolved) + 1.0)) * 500.0
		if clutchB > 100.0 { clutchB = 100.0 }
		addMetric("Clutch Factor", clutchA, clutchB, formatFloat, 20, "LearningDepth", "Quantifies the propensity to resolve high-tier challenges above expected rating.")

		// Consistency Index
		consistencyA := (float64(metricsA.ActiveDays30)/30.0)*60.0 + (float64(metricsA.Streak30)/30.0)*40.0
		if consistencyA > 100.0 { consistencyA = 100.0 }
		consistencyB := (float64(metricsB.ActiveDays30)/30.0)*60.0 + (float64(metricsB.Streak30)/30.0)*40.0
		if consistencyB > 100.0 { consistencyB = 100.0 }
		addMetric("Consistency Index", consistencyA, consistencyB, formatFloat, 25, "Consistency", "Reflects regularity and active calendar distribution.")

		// Versatility Score
		calcVersatility := func(easy, medium, hard, total int) float64 {
			if total == 0 { return 50.0 }
			t := float64(total)
			pe := float64(easy) / t
			pm := float64(medium) / t
			ph := float64(hard) / t
			score := 100.0 * (1.0 - math.Abs(pe-0.4) - math.Abs(pm-0.4) - math.Abs(ph-0.2))
			if score < 30.0 { score = 30.0 }
			if score > 100.0 { score = 100.0 }
			return score
		}
		versatilityA := calcVersatility(metricsA.EasySolved, metricsA.MediumSolved, metricsA.HardSolved, metricsA.TotalSolved)
		versatilityB := calcVersatility(metricsB.EasySolved, metricsB.MediumSolved, metricsB.HardSolved, metricsB.TotalSolved)
		addMetric("Versatility Score", versatilityA, versatilityB, formatPct, 15, "LearningDepth", "Examines the breadth and balance of topics.")
		resp.Narrative = "Calculated using deterministic scouting algorithms."
		resp.WinnerHighlights = "Analysis derived from static historical metric ratios."
	}

	// Always append the raw helper metrics to the comparison slice with PointsAwarded = 0.
	// This makes sure the UI cards, splits, and achievement badges function perfectly,
	// while keeping scoring entirely driven by the AI-evaluated derived metrics!
	appendRawHelper := func(name string, valA, valB float64, format func(float64) string) {
		winner := "Tie"
		if math.Abs(valA-valB) > 0.001 {
			if valA > valB {
				winner = "A"
			} else {
				winner = "B"
			}
		}
		resp.MetricComparisons = append(resp.MetricComparisons, MetricComparison{
			MetricName:     name,
			UserAValue:     valA,
			UserBValue:     valB,
			UserAFormatted: format(valA),
			UserBFormatted: format(valB),
			Winner:         winner,
			PointsAwarded:  0,
			Explanation:    "",
		})
	}

	appendRawHelper("Total Solved", float64(metricsA.TotalSolved), float64(metricsB.TotalSolved), formatInt)
	appendRawHelper("Easy Solved", float64(metricsA.EasySolved), float64(metricsB.EasySolved), formatInt)
	appendRawHelper("Medium Solved", float64(metricsA.MediumSolved), float64(metricsB.MediumSolved), formatInt)
	appendRawHelper("Hard Solved", float64(metricsA.HardSolved), float64(metricsB.HardSolved), formatInt)
	appendRawHelper("Acceptance Rate", metricsA.AcceptanceRate, metricsB.AcceptanceRate, formatPct)
	
	if metricsA.CurrentRating > 0 || metricsB.CurrentRating > 0 {
		appendRawHelper("Current Rating", float64(metricsA.CurrentRating), float64(metricsB.CurrentRating), formatInt)
	}
	if metricsA.MaxRating > 0 || metricsB.MaxRating > 0 {
		appendRawHelper("Max Rating", float64(metricsA.MaxRating), float64(metricsB.MaxRating), formatInt)
	}

	appendRawHelper("Active Days (30d)", float64(metricsA.ActiveDays30), float64(metricsB.ActiveDays30), formatInt)
	appendRawHelper("Max Streak (30d)", float64(metricsA.Streak30), float64(metricsB.Streak30), formatInt)
	appendRawHelper("Submissions / Active Day", metricsA.SubmissionsPerActiveDay, metricsB.SubmissionsPerActiveDay, formatFloat)
	appendRawHelper("Accepted / Active Day", metricsA.AcceptedPerActiveDay, metricsB.AcceptedPerActiveDay, formatFloat)

	// Normalize category scores to max 100
	normalize := func(scores *UserScores, maxPossible int) {
		if maxPossible > 0 {
			scores.UserA = int(math.Round((float64(scores.UserA) / float64(maxPossible)) * 100))
			scores.UserB = int(math.Round((float64(scores.UserB) / float64(maxPossible)) * 100))
		}
	}

	normalize(&resp.CategoryScores.ProblemSolving, 30) // Problem Quality Score (30)
	normalize(&resp.CategoryScores.Contest, 30)        // Contest Power (30)
	normalize(&resp.CategoryScores.Consistency, 25)    // Consistency Index (25)
	normalize(&resp.CategoryScores.Efficiency, 20)     // Efficiency Index (20)
	normalize(&resp.CategoryScores.LearningDepth, 35)  // Versatility (15) + Clutch (20)
	normalize(&resp.CategoryScores.Growth, 15)         // Growth Momentum (15)

	// Calculate total score based on the normalized scores
	resp.TotalScore.UserA = resp.CategoryScores.ProblemSolving.UserA + resp.CategoryScores.Contest.UserA + resp.CategoryScores.Consistency.UserA + resp.CategoryScores.Efficiency.UserA + resp.CategoryScores.LearningDepth.UserA + resp.CategoryScores.Growth.UserA
	resp.TotalScore.UserB = resp.CategoryScores.ProblemSolving.UserB + resp.CategoryScores.Contest.UserB + resp.CategoryScores.Consistency.UserB + resp.CategoryScores.Efficiency.UserB + resp.CategoryScores.LearningDepth.UserB + resp.CategoryScores.Growth.UserB

	if resp.TotalScore.UserA > resp.TotalScore.UserB {
		resp.TotalScore.Winner = "A"
	} else if resp.TotalScore.UserB > resp.TotalScore.UserA {
		resp.TotalScore.Winner = "B"
	} else {
		resp.TotalScore.Winner = "Tie"
	}

	return resp, nil
}

type extractedMetrics struct {
	TotalSolved             int
	EasySolved              int
	MediumSolved            int
	HardSolved              int
	AcceptanceRate          float64
	CurrentRating           int
	MaxRating               int
	ActiveDays30            int
	Streak30                int
	SubmissionsPerActiveDay float64
	AcceptedPerActiveDay    float64
}

func extractMetrics(data *analysis.ProfileAnalysisResponse) extractedMetrics {
	m := extractedMetrics{
		TotalSolved:             data.Overview.TotalSolved,
		AcceptanceRate:          data.Overview.AcceptanceRate30,
		ActiveDays30:            data.Overview.ActiveDays30,
		Streak30:                data.Consistency.CurrentStreakDays,
		SubmissionsPerActiveDay: data.Overview.SubmissionVelocity,
		AcceptedPerActiveDay:    data.Overview.SolveVelocity30,
		EasySolved:              data.DifficultyAnalysis.EasySolved,
		MediumSolved:            data.DifficultyAnalysis.MediumSolved,
		HardSolved:              data.DifficultyAnalysis.HardSolved,
	}

	if data.RatingAnalysis.CurrentRating != nil {
		m.CurrentRating = *data.RatingAnalysis.CurrentRating
	}
	if data.RatingAnalysis.MaxRating != nil {
		m.MaxRating = *data.RatingAnalysis.MaxRating
	}

	return m
}
