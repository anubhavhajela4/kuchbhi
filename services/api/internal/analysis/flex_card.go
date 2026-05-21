package analysis

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func buildFlexCard(result *ProfileAnalysisResponse) FlexCard {
	metrics := buildFlexCardMetrics(result)
	overall := flexOverallScore(metrics)
	primary := primaryFlexPlatform(result)
	handle := flexCardHandle(primary, result)
	title := flexCardTitle(result, metrics)
	trait := flexCardTrait(result, metrics)
	photoURL, photoSource := flexCardPhoto(primary, title, trait, handle)

	return FlexCard{
		Title:           title,
		Trait:           trait,
		Tagline:         flexCardTagline(result, metrics),
		Handle:          handle,
		PrimaryPlatform: primary.Platform,
		PhotoURL:        photoURL,
		PhotoSource:     photoSource,
		PhotoAlt:        fmt.Sprintf("%s flex card visual", title),
		AccentColor:     flexAccentColor(primary.Platform),
		OverallScore:    overall,
		RankLabel:       flexRankLabel(overall),
		Metrics:         metrics,
		Badges:          buildFlexBadges(result),
		SignatureStats:  buildFlexSignatureStats(result, primary),
		Source:          "deterministic",
	}
}

func flexCardTitle(result *ProfileAnalysisResponse, metrics []FlexCardMetric) string {
	topic := canonicalTopicName(firstTopic(result.TopicAnalysis.Strong, result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak).Topic)
	if topic == "" {
		topic = "Problem Solving"
	}

	switch topFlexMetric(metrics).Name {
	case "Speed":
		return fmt.Sprintf("%s Sprinter", topic)
	case "Accuracy":
		return fmt.Sprintf("%s Finisher", topic)
	case "Consistency":
		return fmt.Sprintf("%s Grinder", topic)
	case "Power":
		return fmt.Sprintf("%s Climber", topic)
	case "Brains":
		return fmt.Sprintf("%s Strategist", topic)
	case "Growth":
		return fmt.Sprintf("%s Riser", topic)
	default:
		return fmt.Sprintf("%s Specialist", topic)
	}
}

func flexCardTrait(result *ProfileAnalysisResponse, metrics []FlexCardMetric) string {
	topic := canonicalTopicName(firstTopic(result.TopicAnalysis.Strong).Topic)
	if topic == "" {
		topic = "Core DSA"
	}

	switch topFlexMetric(metrics).Name {
	case "Speed":
		return "Fast Solver"
	case "Accuracy":
		return "Clean Submitter"
	case "Consistency":
		return "Daily Grinder"
	case "Power":
		return "Hard Problem Hunter"
	case "Brains":
		return topic + " Reader"
	case "Growth":
		return "Momentum Builder"
	default:
		return "Data-backed CP card"
	}
}

func flexCardTagline(result *ProfileAnalysisResponse, metrics []FlexCardMetric) string {
	topMetric := topFlexMetric(metrics)
	topic := canonicalTopicName(firstTopic(result.TopicAnalysis.Strong, result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak).Topic)
	if topic == "" {
		topic = "your strongest tracked area"
	}

	return fmt.Sprintf("%s leads this card: %s, backed by %d solved problems.", topMetric.Name, topic, result.Overview.TotalSolved)
}

func topFlexMetric(metrics []FlexCardMetric) FlexCardMetric {
	if len(metrics) == 0 {
		return FlexCardMetric{Name: "Brains"}
	}

	best := metrics[0]
	for _, metric := range metrics[1:] {
		if metric.Score > best.Score {
			best = metric
		}
	}
	return best
}

func buildFlexCardMetrics(result *ProfileAnalysisResponse) []FlexCardMetric {
	speed := clampInt(result.Velocity.Score, 0, 100)

	accuracyBase := result.Overview.AcceptanceRate30
	if result.Overview.TotalSubmissions30 == 0 && result.Overview.TotalSolved > 0 {
		accuracyBase = 55
	}
	accuracy := clampInt(int(math.Round(accuracyBase*0.86+minFloat(float64(result.Overview.Accepted30), 20)*0.7)), 0, 100)

	consistency := clampInt(result.Consistency.Score, 0, 100)
	power := clampInt(int(math.Round(result.PlatformBreakdownMediumHardShare()*0.52+ratingPowerScore(result.RatingAnalysis.CurrentRating)*0.32+minFloat(float64(result.DifficultyAnalysis.HardSolved), 35)*0.45)), 0, 100)
	brains := clampInt(int(math.Round(result.Benchmark.CoreCoverage*0.56+float64(len(result.TopicAnalysis.Strong))*9+flexTopicBrainBonus(result.TopicAnalysis.Strong))), 0, 100)
	growth := clampInt(result.Growth.Score, 0, 100)

	return []FlexCardMetric{
		{
			Name:   "Speed",
			Score:  speed,
			Label:  flexMetricLabel(speed),
			Detail: fmt.Sprintf("%.1f accepted per active day", result.Velocity.AcceptedPerActiveDay30),
		},
		{
			Name:   "Accuracy",
			Score:  accuracy,
			Label:  flexMetricLabel(accuracy),
			Detail: fmt.Sprintf("%.1f%% recent acceptance", result.Overview.AcceptanceRate30),
		},
		{
			Name:   "Consistency",
			Score:  consistency,
			Label:  flexMetricLabel(consistency),
			Detail: fmt.Sprintf("%d active days in 30 days", result.Consistency.ActiveDays30),
		},
		{
			Name:   "Power",
			Score:  power,
			Label:  flexMetricLabel(power),
			Detail: fmt.Sprintf("%.1f%% medium/hard share", result.PlatformBreakdownMediumHardShare()),
		},
		{
			Name:   "Brains",
			Score:  brains,
			Label:  flexMetricLabel(brains),
			Detail: fmt.Sprintf("%.0f%% benchmark coverage", result.Benchmark.CoreCoverage),
		},
		{
			Name:   "Growth",
			Score:  growth,
			Label:  flexMetricLabel(growth),
			Detail: fmt.Sprintf("%+d rating in 90 days", result.Growth.RatingChange90),
		},
	}
}

func flexOverallScore(metrics []FlexCardMetric) int {
	weights := map[string]float64{
		"Speed":       0.16,
		"Accuracy":    0.15,
		"Consistency": 0.18,
		"Power":       0.18,
		"Brains":      0.19,
		"Growth":      0.14,
	}
	total := 0.0
	weightTotal := 0.0
	for _, metric := range metrics {
		weight := weights[metric.Name]
		if weight <= 0 {
			continue
		}
		total += float64(metric.Score) * weight
		weightTotal += weight
	}
	if weightTotal == 0 {
		return 0
	}
	return clampInt(int(math.Round(total/weightTotal)), 0, 100)
}

func ratingPowerScore(rating *int) float64 {
	if rating == nil {
		return 35
	}
	return minFloat(100, maxFloat(25, (float64(*rating)-800)/12.0))
}

func flexTopicBrainBonus(topics []TopicSignalDetail) float64 {
	names := topicNames(topics)
	bonus := 0.0
	if containsAnyTopic(names, "Math", "Number Theory", "Combinatorics") {
		bonus += 10
	}
	if containsAnyTopic(names, "Dynamic Programming", "Graphs") {
		bonus += 8
	}
	if containsAnyTopic(names, "Implementation", "Greedy") {
		bonus += 5
	}
	return bonus
}

func containsAnyTopic(topics []string, expected ...string) bool {
	for _, topic := range topics {
		for _, item := range expected {
			if strings.EqualFold(topic, item) {
				return true
			}
		}
	}
	return false
}

func primaryFlexPlatform(result *ProfileAnalysisResponse) PlatformAnalysis {
	if result.RatingAnalysis.PrimaryPlatform != "" {
		for _, platform := range result.PlatformBreakdown {
			if platform.Platform == result.RatingAnalysis.PrimaryPlatform {
				return platform
			}
		}
	}

	bestIndex := -1
	for index, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		if bestIndex < 0 || platform.TotalSolved > result.PlatformBreakdown[bestIndex].TotalSolved {
			bestIndex = index
		}
	}
	if bestIndex >= 0 {
		return result.PlatformBreakdown[bestIndex]
	}
	if len(result.PlatformBreakdown) > 0 {
		return result.PlatformBreakdown[0]
	}
	return PlatformAnalysis{Platform: result.Mode}
}

func flexCardHandle(primary PlatformAnalysis, result *ProfileAnalysisResponse) string {
	if strings.TrimSpace(primary.Handle) != "" {
		return fmt.Sprintf("%s@%s", strings.TrimSpace(primary.Handle), platformDisplayName(primary.Platform))
	}
	for _, platform := range result.PlatformBreakdown {
		if strings.TrimSpace(platform.Handle) != "" {
			return fmt.Sprintf("%s@%s", strings.TrimSpace(platform.Handle), platformDisplayName(platform.Platform))
		}
	}
	return "unsynced profile"
}

func flexCardPhoto(primary PlatformAnalysis, title string, trait string, handle string) (string, string) {
	if strings.TrimSpace(primary.AvatarURL) != "" {
		return strings.TrimSpace(primary.AvatarURL), platformDisplayName(primary.Platform) + " avatar"
	}

	return generatedFlexCardPhoto(title, trait, handle), "generated"
}

func refreshFlexCardCopyPresentation(card *FlexCard) {
	if card == nil {
		return
	}

	card.PhotoAlt = fmt.Sprintf("%s flex card visual", card.Title)
	if strings.HasPrefix(strings.ToLower(card.PhotoSource), "generated") || strings.Contains(card.PhotoURL, "api.dicebear.com") {
		card.PhotoURL = generatedFlexCardPhoto(card.Title, card.Trait, card.Handle)
		card.PhotoSource = "generated"
	}
}

func generatedFlexCardPhoto(title string, trait string, handle string) string {
	seed := flexCardSeed(title + "-" + trait + "-" + handle)
	return fmt.Sprintf("https://api.dicebear.com/9.x/shapes/svg?seed=%s&backgroundColor=0b1020,111827,1f2937", seed)
}

func flexCardSeed(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastHyphen := false
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
			lastHyphen = false
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastHyphen = false
		default:
			if builder.Len() > 0 && !lastHyphen {
				builder.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	seed := strings.Trim(builder.String(), "-")
	if seed == "" {
		return "cp-flex-card"
	}
	return seed
}

func flexAccentColor(platform string) string {
	switch platform {
	case "leetcode":
		return "#f5a623"
	case "codeforces":
		return "#adc6ff"
	case "codechef":
		return "#ddb7ff"
	default:
		return "#2fd9f4"
	}
}

func buildFlexBadges(result *ProfileAnalysisResponse) []string {
	badges := []string{}
	if result.RatingAnalysis.CurrentRating != nil {
		badges = append(badges, fmt.Sprintf("%s %d", platformDisplayName(result.RatingAnalysis.PrimaryPlatform), *result.RatingAnalysis.CurrentRating))
	}
	if result.Overview.TotalSolved > 0 {
		badges = append(badges, fmt.Sprintf("%d solved", result.Overview.TotalSolved))
	}
	if focus := firstTopic(result.TopicAnalysis.Strong); focus.Topic != "" {
		badges = append(badges, focus.Topic)
	}
	if result.Consistency.ActiveDays30 > 0 {
		badges = append(badges, fmt.Sprintf("%d active days", result.Consistency.ActiveDays30))
	}
	if len(badges) == 0 {
		badges = append(badges, "sync data needed")
	}
	if len(badges) > 4 {
		return badges[:4]
	}
	return badges
}

func buildFlexSignatureStats(result *ProfileAnalysisResponse, primary PlatformAnalysis) []FlexCardStat {
	rating := "Unrated"
	if result.RatingAnalysis.CurrentRating != nil {
		rating = strconv.Itoa(*result.RatingAnalysis.CurrentRating)
	}
	topTopic := "Pending"
	if focus := firstTopic(result.TopicAnalysis.Strong); focus.Topic != "" {
		topTopic = focus.Topic
	}
	platform := platformDisplayName(primary.Platform)
	if primary.Platform == "" {
		platform = "Profile"
	}

	return []FlexCardStat{
		{Label: "Rating", Value: rating},
		{Label: "Solved", Value: strconv.Itoa(result.Overview.TotalSolved)},
		{Label: "Top Skill", Value: topTopic},
		{Label: "Main Arena", Value: platform},
	}
}

func flexMetricLabel(score int) string {
	switch {
	case score >= 90:
		return "elite"
	case score >= 75:
		return "strong"
	case score >= 60:
		return "solid"
	case score >= 40:
		return "building"
	default:
		return "raw"
	}
}

func flexRankLabel(score int) string {
	switch {
	case score >= 90:
		return "S tier"
	case score >= 80:
		return "A tier"
	case score >= 68:
		return "B tier"
	case score >= 52:
		return "C tier"
	default:
		return "Rookie card"
	}
}
