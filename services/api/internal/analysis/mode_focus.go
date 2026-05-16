package analysis

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type topicChecklistSpec struct {
	id       string
	label    string
	aliases  []string
	weight   int
	expected int
}

var leetcodeChecklist = []topicChecklistSpec{
	{id: "arrays", label: "Arrays", aliases: []string{"Arrays", "Array"}, weight: 1, expected: 5},
	{id: "strings", label: "Strings", aliases: []string{"Strings", "String"}, weight: 1, expected: 5},
	{id: "hash_table", label: "Hash Table", aliases: []string{"Hash Table", "Hashmap", "Hash Map"}, weight: 1, expected: 5},
	{id: "two_pointers", label: "Two Pointers", aliases: []string{"Two Pointers"}, weight: 1, expected: 5},
	{id: "sliding_window", label: "Sliding Window", aliases: []string{"Sliding Window"}, weight: 1, expected: 5},
	{id: "binary_search", label: "Binary Search", aliases: []string{"Binary Search"}, weight: 1, expected: 5},
	{id: "trees", label: "Trees", aliases: []string{"Trees", "Tree"}, weight: 1, expected: 5},
	{id: "graphs", label: "Graphs", aliases: []string{"Graphs", "Graph"}, weight: 1, expected: 5},
	{id: "dynamic_programming", label: "Dynamic Programming", aliases: []string{"Dynamic Programming", "DP"}, weight: 1, expected: 5},
	{id: "heap", label: "Heap", aliases: []string{"Heap", "Priority Queue"}, weight: 1, expected: 5},
	{id: "greedy", label: "Greedy", aliases: []string{"Greedy"}, weight: 1, expected: 5},
	{id: "data_structures", label: "Data Structures", aliases: []string{"Data Structures", "Stack", "Queue", "Linked List"}, weight: 1, expected: 5},
}

var codeforcesChecklist = []topicChecklistSpec{
	{id: "implementation", label: "Implementation", aliases: []string{"Implementation"}, weight: 3, expected: 5},
	{id: "math", label: "Math", aliases: []string{"Math", "Number Theory", "Combinatorics"}, weight: 3, expected: 5},
	{id: "greedy", label: "Greedy", aliases: []string{"Greedy"}, weight: 3, expected: 5},
	{id: "constructive", label: "Constructive", aliases: []string{"Constructive Algorithms", "Constructive"}, weight: 2, expected: 5},
	{id: "binary_search", label: "Binary Search", aliases: []string{"Binary Search"}, weight: 2, expected: 5},
	{id: "dynamic_programming", label: "Dynamic Programming", aliases: []string{"Dynamic Programming", "DP"}, weight: 1, expected: 5},
	{id: "graphs", label: "Graphs", aliases: []string{"Graphs", "Graph"}, weight: 1, expected: 5},
	{id: "data_structures", label: "Data Structures", aliases: []string{"Data Structures"}, weight: 1, expected: 5},
}

func buildModeFocusAnalysis(result *ProfileAnalysisResponse) ModeFocusAnalysis {
	switch result.Mode {
	case "leetcode":
		return buildLeetCodeModeFocus(result)
	case "codeforces":
		return buildCodeforcesModeFocus(result)
	default:
		return ModeFocusAnalysis{
			Mode:      result.Mode,
			Stats:     []ModeFocusStat{},
			Weights:   []ModeFocusWeight{},
			Checklist: []ModeFocusChecklistItem{},
		}
	}
}

func buildLeetCodeModeFocus(result *ProfileAnalysisResponse) ModeFocusAnalysis {
	mediumHard := result.DifficultyAnalysis.MediumSolved + result.DifficultyAnalysis.HardSolved
	mediumHardShare := int(math.Round(percent(mediumHard, max(1, result.Overview.TotalSolved))))
	volumeScore := clampInt(int(math.Round((float64(min(result.Overview.TotalSolved, 450))/450.0)*100)), 0, 100)
	coverageScore := clampInt(int(math.Round(result.Benchmark.CoreCoverage)), 0, 100)
	checklist := buildModeChecklist(result, leetcodeChecklist)
	covered := countChecklistState(checklist, "covered")
	score := clampInt(int(math.Round(float64(volumeScore)*0.38+float64(coverageScore)*0.27+float64(mediumHardShare)*0.20+float64(result.Consistency.Score)*0.15)), 0, 100)

	return ModeFocusAnalysis{
		Mode:  "leetcode",
		Score: score,
		Stats: []ModeFocusStat{
			{ID: "question_volume", Value: strconv.Itoa(result.Overview.TotalSolved), Number: float64(result.Overview.TotalSolved), Context: "solved_count"},
			{ID: "medium_hard", Value: strconv.Itoa(mediumHard), Number: float64(mediumHard), Context: fmt.Sprintf("%d_percent_above_easy", mediumHardShare)},
			{ID: "pattern_coverage", Value: fmt.Sprintf("%d/%d", covered, len(checklist)), Number: float64(covered), Context: fmt.Sprintf("%d_percent_benchmark", coverageScore)},
			{ID: "practice_rhythm", Value: strconv.Itoa(result.Consistency.ActiveDays30), Number: float64(result.Consistency.ActiveDays30), Context: "active_days_30"},
		},
		Weights: []ModeFocusWeight{
			{ID: "solved_volume", Weight: 38, Context: "problem_amount"},
			{ID: "pattern_coverage", Weight: 27, Context: "dsa_variety"},
			{ID: "medium_hard_depth", Weight: 20, Context: "difficulty_depth"},
			{ID: "consistency", Weight: 15, Context: "practice_rhythm"},
		},
		Checklist: checklist,
	}
}

func buildCodeforcesModeFocus(result *ProfileAnalysisResponse) ModeFocusAnalysis {
	codeforcesRating := platformRatingSignal(result.RatingAnalysis.ByPlatform, "codeforces")
	currentRating := firstIntPointer(codeforcesRating.CurrentRating, result.RatingAnalysis.CurrentRating)
	ratingScore := 0
	if currentRating != nil {
		ratingScore = clampInt(int(math.Round((float64(*currentRating-800)/1200.0)*100)), 0, 100)
	}
	accuracyScore := clampInt(int(math.Round(result.Overview.AcceptanceRate30)), 0, 100)
	checklist := buildModeChecklist(result, codeforcesChecklist)
	cpTagScore := weightedChecklistCoverage(checklist)
	score := clampInt(int(math.Round(float64(ratingScore)*0.34+float64(result.Velocity.Score)*0.24+float64(accuracyScore)*0.20+float64(cpTagScore)*0.12+float64(result.Consistency.Score)*0.10)), 0, 100)

	ratingValue := "Unrated"
	if currentRating != nil {
		ratingValue = strconv.Itoa(*currentRating)
	}
	ratingChange := strconv.Itoa(result.RatingAnalysis.Change90Days)
	if result.RatingAnalysis.Change90Days > 0 {
		ratingChange = "+" + ratingChange
	}

	return ModeFocusAnalysis{
		Mode:  "codeforces",
		Score: score,
		Stats: []ModeFocusStat{
			{ID: "rating", Value: ratingValue, Number: float64(intValue(currentRating)), Context: fmt.Sprintf("%d_rated_events", codeforcesRating.ContestCount)},
			{ID: "rating_90d", Value: ratingChange, Number: float64(result.RatingAnalysis.Change90Days), Context: result.RatingAnalysis.Momentum},
			{ID: "speed", Value: fmt.Sprintf("%.1f/day", result.Velocity.AcceptedPerActiveDay30), Number: result.Velocity.AcceptedPerActiveDay30, Context: "accepted_per_active_day"},
			{ID: "accuracy", Value: fmt.Sprintf("%.1f%%", result.Overview.AcceptanceRate30), Number: result.Overview.AcceptanceRate30, Context: "recent_acceptance"},
		},
		Weights: []ModeFocusWeight{
			{ID: "rating_contests", Weight: 34, Context: "rating_and_contests"},
			{ID: "speed", Weight: 24, Context: "accepted_per_active_day"},
			{ID: "accuracy", Weight: 20, Context: "recent_acceptance"},
			{ID: "cp_tags", Weight: 12, Context: "contest_tag_coverage"},
			{ID: "consistency", Weight: 10, Context: "practice_rhythm"},
		},
		Checklist: checklist,
	}
}

func buildModeChecklist(result *ProfileAnalysisResponse, specs []topicChecklistSpec) []ModeFocusChecklistItem {
	items := make([]ModeFocusChecklistItem, 0, len(specs))
	for _, spec := range specs {
		solved, expected, state := modeTopicStatus(result, spec)
		items = append(items, ModeFocusChecklistItem{
			ID:       spec.id,
			Label:    spec.label,
			Solved:   solved,
			Expected: expected,
			State:    state,
			Weight:   spec.weight,
		})
	}
	return items
}

func modeTopicStatus(result *ProfileAnalysisResponse, spec topicChecklistSpec) (int, int, string) {
	signals := make([]TopicSignalDetail, 0, len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak)+len(result.TopicAnalysis.Gaps))
	signals = append(signals, result.TopicAnalysis.Strong...)
	signals = append(signals, result.TopicAnalysis.Weak...)
	signals = append(signals, result.TopicAnalysis.Gaps...)
	for _, signal := range signals {
		if topicMatchesAny(signal.Topic, spec.aliases) {
			return signal.Solved, signal.ExpectedSolved, modeTopicState(signal.Status)
		}
	}

	for _, topic := range result.Benchmark.Topics {
		if topicMatchesAny(topic.Topic, spec.aliases) {
			return topic.ActualSolved, topic.ExpectedSolved, modeTopicState(topic.Status)
		}
	}

	for _, platform := range result.PlatformBreakdown {
		for _, topic := range platform.TopTopics {
			if topicMatchesAny(topic.Name, spec.aliases) {
				return topic.Solved, max(spec.expected, topic.Solved), "covered"
			}
		}
	}

	return 0, spec.expected, "gap"
}

func topicMatchesAny(topic string, aliases []string) bool {
	normalizedTopic := normalizeTopicKey(topic)
	for _, alias := range aliases {
		normalizedAlias := normalizeTopicKey(alias)
		if normalizedTopic == normalizedAlias || strings.Contains(normalizedTopic, normalizedAlias) || strings.Contains(normalizedAlias, normalizedTopic) {
			return true
		}
	}
	return false
}

func normalizeTopicKey(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		case r >= '0' && r <= '9':
			return r
		default:
			return -1
		}
	}, value)
}

func modeTopicState(status string) string {
	switch status {
	case "ahead", "on_track":
		return "covered"
	case "watch", "weak":
		return "watch"
	default:
		return "gap"
	}
}

func countChecklistState(items []ModeFocusChecklistItem, state string) int {
	total := 0
	for _, item := range items {
		if item.State == state {
			total++
		}
	}
	return total
}

func weightedChecklistCoverage(items []ModeFocusChecklistItem) int {
	earned := 0.0
	possible := 0.0
	for _, item := range items {
		weight := float64(max(1, item.Weight))
		possible += weight
		switch item.State {
		case "covered":
			earned += weight
		case "watch":
			earned += weight * 0.5
		}
	}
	if possible == 0 {
		return 0
	}
	return clampInt(int(math.Round((earned/possible)*100)), 0, 100)
}

func platformRatingSignal(items []PlatformRatingSignal, platform string) PlatformRatingSignal {
	for _, item := range items {
		if item.Platform == platform {
			return item
		}
	}
	return PlatformRatingSignal{Platform: platform}
}
