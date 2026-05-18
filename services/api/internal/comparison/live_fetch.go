package comparison

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
)

func (s *Service) fetchLiveMetrics(ctx context.Context, handle, platform string) (extractedMetrics, error) {
	switch strings.ToLower(platform) {
	case "leetcode":
		profile, err := s.leetcode.FetchProfile(ctx, handle)
		if err != nil {
			return extractedMetrics{}, fmt.Errorf("leetcode live fetch: %w", err)
		}
		return extractLiveLeetCodeMetrics(profile), nil

	case "codeforces":
		profile, err := s.codeforces.FetchProfile(ctx, handle)
		if err != nil {
			return extractedMetrics{}, fmt.Errorf("codeforces live fetch: %w", err)
		}
		return extractLiveCodeforcesMetrics(profile), nil

	case "codechef":
		profile, err := s.codechef.FetchProfile(ctx, handle)
		if err != nil {
			return extractedMetrics{}, fmt.Errorf("codechef live fetch: %w", err)
		}
		return extractLiveCodeChefMetrics(profile), nil

	default:
		return extractedMetrics{}, fmt.Errorf("unsupported platform for live fetch: %s", platform)
	}
}

func extractLiveLeetCodeMetrics(profile *leetcode.Profile) extractedMetrics {
	m := extractedMetrics{
		TotalSolved:  profile.TotalSolved,
		EasySolved:   profile.EasySolved,
		MediumSolved: profile.MediumSolved,
		HardSolved:   profile.HardSolved,
	}

	if profile.ContestRanking != nil {
		m.CurrentRating = int(profile.ContestRanking.Rating)
	}

	maxRating := 0
	for _, contest := range profile.ContestHistory {
		r := int(contest.Rating)
		if r > maxRating {
			maxRating = r
		}
	}
	if maxRating > 0 {
		m.MaxRating = maxRating
	} else {
		m.MaxRating = m.CurrentRating
	}

	// Compute activity window in last 30 days
	now := time.Now().UTC()
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	activeDates := make(map[string]struct{})
	var totalSubmissions, acceptedSubmissions int

	for _, sub := range profile.RecentSubmissions {
		if sub.Timestamp <= 0 {
			continue
		}
		subTime := time.Unix(sub.Timestamp, 0).UTC()
		if subTime.Before(thirtyDaysAgo) {
			continue
		}
		dateStr := subTime.Format("2006-01-02")
		activeDates[dateStr] = struct{}{}
		totalSubmissions++
		if strings.EqualFold(sub.StatusDisplay, "accepted") {
			acceptedSubmissions++
		}
	}

	m.ActiveDays30 = len(activeDates)
	if totalSubmissions > 0 {
		m.AcceptanceRate = (float64(acceptedSubmissions) / float64(totalSubmissions)) * 100.0
	} else {
		m.AcceptanceRate = 0.0
	}

	if m.ActiveDays30 > 0 {
		m.SubmissionsPerActiveDay = float64(totalSubmissions) / float64(m.ActiveDays30)
		m.AcceptedPerActiveDay = float64(acceptedSubmissions) / float64(m.ActiveDays30)
	}

	// Compute Streak
	streak := 0
	for d := 0; d < 30; d++ {
		checkDate := now.AddDate(0, 0, -d).Format("2006-01-02")
		if _, exists := activeDates[checkDate]; exists {
			streak++
		} else {
			break
		}
	}
	m.Streak30 = streak

	return m
}

func extractLiveCodeforcesMetrics(profile *codeforces.Profile) extractedMetrics {
	m := extractedMetrics{}

	if profile.Rating != nil {
		m.CurrentRating = *profile.Rating
	}
	if profile.MaxRating != nil {
		m.MaxRating = *profile.MaxRating
	}

	// Count unique solved problems and sort by difficulty
	var easy, medium, hard int
	solvedProblems := make(map[string]struct{})
	for _, sub := range profile.Submissions {
		if strings.EqualFold(sub.Verdict, "OK") {
			key := fmt.Sprintf("%d-%s", sub.ContestID, sub.ProblemIndex)
			if _, exists := solvedProblems[key]; !exists {
				solvedProblems[key] = struct{}{}
				if sub.ProblemRating != nil {
					r := *sub.ProblemRating
					if r <= 1200 {
						easy++
					} else if r <= 1800 {
						medium++
					} else {
						hard++
					}
				} else {
					easy++ // fallback
				}
			}
		}
	}

	m.TotalSolved = len(solvedProblems)
	m.EasySolved = easy
	m.MediumSolved = medium
	m.HardSolved = hard

	// Compute activity window in last 30 days
	now := time.Now().UTC()
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	activeDates := make(map[string]struct{})
	var totalSubmissions, acceptedSubmissions int

	for _, sub := range profile.Submissions {
		if sub.CreationTimeSeconds <= 0 {
			continue
		}
		subTime := time.Unix(sub.CreationTimeSeconds, 0).UTC()
		if subTime.Before(thirtyDaysAgo) {
			continue
		}
		dateStr := subTime.Format("2006-01-02")
		activeDates[dateStr] = struct{}{}
		totalSubmissions++
		if strings.EqualFold(sub.Verdict, "OK") {
			acceptedSubmissions++
		}
	}

	m.ActiveDays30 = len(activeDates)
	if totalSubmissions > 0 {
		m.AcceptanceRate = (float64(acceptedSubmissions) / float64(totalSubmissions)) * 100.0
	} else {
		m.AcceptanceRate = 0.0
	}

	if m.ActiveDays30 > 0 {
		m.SubmissionsPerActiveDay = float64(totalSubmissions) / float64(m.ActiveDays30)
		m.AcceptedPerActiveDay = float64(acceptedSubmissions) / float64(m.ActiveDays30)
	}

	// Compute Streak
	streak := 0
	for d := 0; d < 30; d++ {
		checkDate := now.AddDate(0, 0, -d).Format("2006-01-02")
		if _, exists := activeDates[checkDate]; exists {
			streak++
		} else {
			break
		}
	}
	m.Streak30 = streak

	return m
}

func extractLiveCodeChefMetrics(profile *codechef.Profile) extractedMetrics {
	m := extractedMetrics{
		TotalSolved: profile.TotalSolved,
	}

	if profile.Rating != nil {
		m.CurrentRating = *profile.Rating
	}
	if profile.HighestRating != nil {
		m.MaxRating = *profile.HighestRating
	}

	// CodeChef solved problems categorization
	var easy, medium, hard int
	for _, p := range profile.SolvedProblems {
		if p.Rating != nil {
			r := *p.Rating
			if r < 1400 {
				easy++
			} else if r < 1800 {
				medium++
			} else {
				hard++
			}
		} else {
			easy++ // fallback
		}
	}
	m.EasySolved = easy
	m.MediumSolved = medium
	m.HardSolved = hard

	// Compute activity window in last 30 days
	now := time.Now().UTC()
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	activeDates := make(map[string]struct{})
	var totalSubmissions, acceptedSubmissions int

	for _, sub := range profile.RecentSubmissions {
		if sub.SubmittedAtUnix <= 0 {
			continue
		}
		subTime := time.Unix(sub.SubmittedAtUnix, 0).UTC()
		if subTime.Before(thirtyDaysAgo) {
			continue
		}
		dateStr := subTime.Format("2006-01-02")
		activeDates[dateStr] = struct{}{}
		totalSubmissions++
		if strings.EqualFold(sub.Verdict, "AC") || strings.EqualFold(sub.Verdict, "accepted") {
			acceptedSubmissions++
		}
	}

	// Fallback to ActivityHeatmap for active days
	for _, day := range profile.ActivityHeatmap {
		dayTime, err := time.Parse("2006-01-02", day.Date)
		if err != nil || dayTime.Before(thirtyDaysAgo) {
			continue
		}
		if day.Count > 0 {
			activeDates[day.Date] = struct{}{}
		}
	}

	m.ActiveDays30 = len(activeDates)
	if totalSubmissions > 0 {
		m.AcceptanceRate = (float64(acceptedSubmissions) / float64(totalSubmissions)) * 100.0
	} else {
		m.AcceptanceRate = 0.0
	}

	if m.ActiveDays30 > 0 {
		m.SubmissionsPerActiveDay = float64(totalSubmissions) / float64(m.ActiveDays30)
		m.AcceptedPerActiveDay = float64(acceptedSubmissions) / float64(m.ActiveDays30)
	}

	// Compute Streak
	streak := 0
	for d := 0; d < 30; d++ {
		checkDate := now.AddDate(0, 0, -d).Format("2006-01-02")
		if _, exists := activeDates[checkDate]; exists {
			streak++
		} else {
			break
		}
	}
	m.Streak30 = streak

	return m
}
