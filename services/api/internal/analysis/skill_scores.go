package analysis

import (
	"fmt"
	"math"
	"strconv"
)

func buildSkillScores(result *ProfileAnalysisResponse) []SkillScore {
	if result.Mode == "leetcode" {
		return []SkillScore{
			{
				Name:   "Question volume",
				Score:  clampInt(int(math.Round((float64(min(result.Overview.TotalSolved, 450))/450.0)*100)), 0, 100),
				Value:  fmt.Sprintf("%d solved", result.Overview.TotalSolved),
				Detail: "solved_volume",
			},
			{
				Name:   "Pattern coverage",
				Score:  clampInt(int(math.Round(result.Benchmark.CoreCoverage)), 0, 100),
				Value:  fmt.Sprintf("%.0f%%", result.Benchmark.CoreCoverage),
				Detail: "benchmark_core_coverage",
			},
			{
				Name:   "Medium-hard conversion",
				Score:  clampInt(int(math.Round(result.PlatformBreakdownMediumHardShare())), 0, 100),
				Value:  fmt.Sprintf("%.1f%%", result.PlatformBreakdownMediumHardShare()),
				Detail: "medium_hard_share",
			},
			{
				Name:   "Consistency",
				Score:  result.Consistency.Score,
				Value:  fmt.Sprintf("%d active days", result.Consistency.ActiveDays30),
				Detail: "active_days_30",
			},
			{
				Name:   "Solve speed",
				Score:  result.Velocity.Score,
				Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
				Detail: "accepted_per_active_day_30",
			},
		}
	}

	if result.Mode == "codeforces" {
		return []SkillScore{
			{
				Name:   "Rating pressure",
				Score:  clampInt(int(math.Round(ratingPowerScore(result.RatingAnalysis.CurrentRating))), 0, 100),
				Value:  optionalRatingText(result.RatingAnalysis.CurrentRating),
				Detail: "current_rating",
			},
			{
				Name:   "Contest speed",
				Score:  result.Velocity.Score,
				Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
				Detail: "accepted_per_active_day_30",
			},
			{
				Name:   "Accuracy",
				Score:  clampInt(int(math.Round(result.Overview.AcceptanceRate30)), 0, 100),
				Value:  fmt.Sprintf("%.1f%%", result.Overview.AcceptanceRate30),
				Detail: "recent_acceptance",
			},
			{
				Name:   "CP tag pressure",
				Score:  clampInt((len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak))*16-len(result.TopicAnalysis.Gaps)*4, 0, 100),
				Value:  fmt.Sprintf("%d signals", len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak)),
				Detail: "contest_tag_signals",
			},
		}
	}

	return []SkillScore{
		{
			Name:   "Consistency",
			Score:  result.Consistency.Score,
			Value:  fmt.Sprintf("%d active days", result.Consistency.ActiveDays30),
			Detail: "cross_platform_active_days_30",
		},
		{
			Name:   "Velocity",
			Score:  result.Velocity.Score,
			Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
			Detail: "accepted_per_active_day_30",
		},
		{
			Name:   "Topic coverage",
			Score:  clampInt((len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak))*12, 0, 100),
			Value:  fmt.Sprintf("%d signals", len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak)),
			Detail: "topic_signal_count",
		},
		{
			Name:   "Growth",
			Score:  result.Growth.Score,
			Value:  result.Growth.Label,
			Detail: "rating_activity_growth",
		},
	}
}

func optionalRatingText(rating *int) string {
	if rating == nil {
		return "unknown"
	}
	return strconv.Itoa(*rating)
}
