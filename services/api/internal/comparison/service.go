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

	addMetric := func(name string, valA, valB float64, format func(float64) string, weight int, category string, inverse bool) {
		winner := "Tie"
		pointsA := 0
		pointsB := 0

		if math.Abs(valA-valB) > 0.001 { // Account for float precision
			if (valA > valB && !inverse) || (valA < valB && inverse) {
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

	formatInt := func(v float64) string { return fmt.Sprintf("%d", int(v)) }
	formatPct := func(v float64) string { return fmt.Sprintf("%.1f%%", v) }
	formatFloat := func(v float64) string { return fmt.Sprintf("%.2f", v) }

	addMetric("Total Solved", float64(metricsA.TotalSolved), float64(metricsB.TotalSolved), formatInt, 20, "ProblemSolving", false)
	addMetric("Easy Solved", float64(metricsA.EasySolved), float64(metricsB.EasySolved), formatInt, 10, "ProblemSolving", false)
	addMetric("Medium Solved", float64(metricsA.MediumSolved), float64(metricsB.MediumSolved), formatInt, 15, "LearningDepth", false)
	addMetric("Hard Solved", float64(metricsA.HardSolved), float64(metricsB.HardSolved), formatInt, 25, "LearningDepth", false)
	addMetric("Acceptance Rate", metricsA.AcceptanceRate, metricsB.AcceptanceRate, formatPct, 15, "Efficiency", false)
	
	if metricsA.CurrentRating > 0 || metricsB.CurrentRating > 0 {
		addMetric("Current Rating", float64(metricsA.CurrentRating), float64(metricsB.CurrentRating), formatInt, 25, "Contest", false)
	}
	if metricsA.MaxRating > 0 || metricsB.MaxRating > 0 {
		addMetric("Max Rating", float64(metricsA.MaxRating), float64(metricsB.MaxRating), formatInt, 20, "Contest", false)
	}

	addMetric("Active Days (30d)", float64(metricsA.ActiveDays30), float64(metricsB.ActiveDays30), formatInt, 20, "Consistency", false)
	addMetric("Max Streak (30d)", float64(metricsA.Streak30), float64(metricsB.Streak30), formatInt, 15, "Consistency", false)
	addMetric("Submissions / Active Day", metricsA.SubmissionsPerActiveDay, metricsB.SubmissionsPerActiveDay, formatFloat, 15, "Growth", false)
	addMetric("Accepted / Active Day", metricsA.AcceptedPerActiveDay, metricsB.AcceptedPerActiveDay, formatFloat, 15, "Growth", false)

	// Normalize category scores to max 100
	normalize := func(scores *UserScores, maxPossible int) {
		if maxPossible > 0 {
			scores.UserA = int(math.Round((float64(scores.UserA) / float64(maxPossible)) * 100))
			scores.UserB = int(math.Round((float64(scores.UserB) / float64(maxPossible)) * 100))
		}
	}

	normalize(&resp.CategoryScores.ProblemSolving, 30) // Total (20) + Easy (10)
	normalize(&resp.CategoryScores.LearningDepth, 40) // Medium (15) + Hard (25)
	normalize(&resp.CategoryScores.Efficiency, 15) // Acceptance Rate (15)
	
	contestMax := 0
	if metricsA.CurrentRating > 0 || metricsB.CurrentRating > 0 { contestMax += 25 }
	if metricsA.MaxRating > 0 || metricsB.MaxRating > 0 { contestMax += 20 }
	if contestMax > 0 {
		normalize(&resp.CategoryScores.Contest, contestMax)
	}

	normalize(&resp.CategoryScores.Consistency, 35) // Active Days (20) + Streak (15)
	normalize(&resp.CategoryScores.Growth, 30) // Subs (15) + Accepted (15)

	// Calculate total score
	resp.TotalScore.UserA = resp.CategoryScores.ProblemSolving.UserA + resp.CategoryScores.Contest.UserA + resp.CategoryScores.Consistency.UserA + resp.CategoryScores.Efficiency.UserA + resp.CategoryScores.LearningDepth.UserA + resp.CategoryScores.Growth.UserA
	resp.TotalScore.UserB = resp.CategoryScores.ProblemSolving.UserB + resp.CategoryScores.Contest.UserB + resp.CategoryScores.Consistency.UserB + resp.CategoryScores.Efficiency.UserB + resp.CategoryScores.LearningDepth.UserB + resp.CategoryScores.Growth.UserB

	if resp.TotalScore.UserA > resp.TotalScore.UserB {
		resp.TotalScore.Winner = "A"
	} else if resp.TotalScore.UserB > resp.TotalScore.UserA {
		resp.TotalScore.Winner = "B"
	} else {
		resp.TotalScore.Winner = "Tie"
	}

	if s.aiCoach != nil {
		ctxTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		aiResp, err := s.aiCoach.GenerateComparisonInsights(ctxTimeout, resp)
		if err == nil && aiResp != nil {
			resp.AIInsights = aiResp.Insights
			for i, metric := range resp.MetricComparisons {
				if explanation, ok := aiResp.MetricExplanations[metric.MetricName]; ok {
					resp.MetricComparisons[i].Explanation = explanation
				}
			}
		}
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

