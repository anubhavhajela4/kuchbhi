package analysis

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func buildFlexCard(result *ProfileAnalysisResponse) FlexCard {
	primary := primaryFlexPlatform(result)
	metrics := buildFlexCardMetrics(result, primary)
	overall := flexOverallScore(result, metrics)
	form := flexFormScore(result)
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
		FormScore:       form,
		FormLabel:       flexMetricLabel(form),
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
	case "Versatility":
		return fmt.Sprintf("%s All-Rounder", topic)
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
	case "Versatility":
		return "Flexible Builder"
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

func buildFlexCardMetrics(result *ProfileAnalysisResponse, primary PlatformAnalysis) []FlexCardMetric {
	ratingScore := flexBestRatingScore(result)
	speed, speedDetail := flexSpeedScore(result, ratingScore)
	accuracy, accuracyDetail := flexAccuracyScore(result)
	consistency, consistencyDetail := flexCareerConsistencyScore(result)
	power, powerDetail := flexPowerScore(result, ratingScore)
	brains, brainsDetail := flexBrainsScore(result, ratingScore)
	versatility, versatilityDetail := flexVersatilityScore(result, primary)

	return []FlexCardMetric{
		{
			Name:   "Speed",
			Score:  speed,
			Label:  flexMetricLabel(speed),
			Detail: speedDetail,
		},
		{
			Name:   "Accuracy",
			Score:  accuracy,
			Label:  flexMetricLabel(accuracy),
			Detail: accuracyDetail,
		},
		{
			Name:   "Consistency",
			Score:  consistency,
			Label:  flexMetricLabel(consistency),
			Detail: consistencyDetail,
		},
		{
			Name:   "Power",
			Score:  power,
			Label:  flexMetricLabel(power),
			Detail: powerDetail,
		},
		{
			Name:   "Brains",
			Score:  brains,
			Label:  flexMetricLabel(brains),
			Detail: brainsDetail,
		},
		{
			Name:   "Versatility",
			Score:  versatility,
			Label:  flexMetricLabel(versatility),
			Detail: versatilityDetail,
		},
	}
}

func flexOverallScore(result *ProfileAnalysisResponse, metrics []FlexCardMetric) int {
	weights := map[string]float64{
		"Power":       0.30,
		"Brains":      0.17,
		"Consistency": 0.16,
		"Speed":       0.15,
		"Versatility": 0.12,
		"Accuracy":    0.10,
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
	overall := clampInt(int(math.Round(total/weightTotal)), 0, 100)
	return max(overall, flexEliteRatingFloor(result))
}

func ratingPowerScore(rating *int) float64 {
	if rating == nil {
		return 35
	}
	return platformRatingScore("codeforces", *rating)
}

func flexBestRatingScore(result *ProfileAnalysisResponse) float64 {
	best := 0.0
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		score := flexPlatformRatingComposite(platform)
		if score > best {
			best = score
		}
	}
	if best == 0 && result.RatingAnalysis.CurrentRating != nil {
		best = platformRatingScore(result.RatingAnalysis.PrimaryPlatform, *result.RatingAnalysis.CurrentRating)
	}
	return best
}

func flexPlatformRatingComposite(platform PlatformAnalysis) float64 {
	current := 0.0
	peak := 0.0
	if platform.CurrentRating != nil {
		current = platformRatingScore(platform.Platform, *platform.CurrentRating)
	}
	if platform.MaxRating != nil {
		peak = platformRatingScore(platform.Platform, *platform.MaxRating)
	}
	switch {
	case current > 0 && peak > 0:
		return current*0.62 + peak*0.38
	case current > 0:
		return current
	case peak > 0:
		return peak
	default:
		return 0
	}
}

func platformRatingScore(platform string, rating int) float64 {
	if rating <= 0 {
		return 0
	}

	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "codeforces":
		return piecewiseScore(float64(rating), []scorePoint{
			{Value: 800, Score: 20},
			{Value: 1200, Score: 35},
			{Value: 1400, Score: 45},
			{Value: 1600, Score: 55},
			{Value: 1900, Score: 65},
			{Value: 2100, Score: 72},
			{Value: 2300, Score: 80},
			{Value: 2400, Score: 85},
			{Value: 2600, Score: 90},
			{Value: 3000, Score: 95},
			{Value: 3500, Score: 98},
			{Value: 4000, Score: 100},
		})
	case "leetcode":
		return piecewiseScore(float64(rating), []scorePoint{
			{Value: 1400, Score: 35},
			{Value: 1600, Score: 50},
			{Value: 1800, Score: 65},
			{Value: 2000, Score: 75},
			{Value: 2200, Score: 84},
			{Value: 2400, Score: 91},
			{Value: 2600, Score: 96},
			{Value: 2800, Score: 99},
			{Value: 3000, Score: 100},
		})
	case "codechef":
		return piecewiseScore(float64(rating), []scorePoint{
			{Value: 1000, Score: 25},
			{Value: 1200, Score: 35},
			{Value: 1400, Score: 45},
			{Value: 1600, Score: 60},
			{Value: 1800, Score: 72},
			{Value: 2000, Score: 82},
			{Value: 2200, Score: 90},
			{Value: 2400, Score: 96},
			{Value: 2600, Score: 99},
		})
	default:
		return piecewiseScore(float64(rating), []scorePoint{
			{Value: 900, Score: 25},
			{Value: 1200, Score: 40},
			{Value: 1500, Score: 55},
			{Value: 1800, Score: 70},
			{Value: 2100, Score: 82},
			{Value: 2400, Score: 92},
			{Value: 2800, Score: 98},
		})
	}
}

type scorePoint struct {
	Value float64
	Score float64
}

func piecewiseScore(value float64, points []scorePoint) float64 {
	if len(points) == 0 {
		return 0
	}
	if value <= points[0].Value {
		return points[0].Score
	}
	for index := 1; index < len(points); index++ {
		left := points[index-1]
		right := points[index]
		if value > right.Value {
			continue
		}
		rangeWidth := right.Value - left.Value
		if rangeWidth <= 0 {
			return right.Score
		}
		ratio := (value - left.Value) / rangeWidth
		return left.Score + (right.Score-left.Score)*ratio
	}
	return points[len(points)-1].Score
}

func flexSpeedScore(result *ProfileAnalysisResponse, ratingScore float64) (int, string) {
	rankScore, ok := flexContestRankSpeedScore(result)
	if ok {
		score := clampInt(int(math.Round(rankScore*0.68+ratingScore*0.22+float64(flexCareerAccuracyScore(result))*0.10)), 0, 100)
		return score, "Contest rank history proxy for solve speed"
	}

	difficultyScore := flexDifficultyStrengthScore(result)
	score := clampInt(int(math.Round(ratingScore*0.45+difficultyScore*0.35+float64(flexCareerAccuracyScore(result))*0.20)), 0, 100)
	return score, "Rating and difficulty proxy; contest rank history unavailable"
}

func flexContestRankSpeedScore(result *ProfileAnalysisResponse) (float64, bool) {
	bestScore := 0.0
	found := false
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		parts := []float64{}
		if platform.AverageRecentRank != nil && *platform.AverageRecentRank > 0 {
			parts = append(parts, contestRankScore(*platform.AverageRecentRank)*0.62)
		}
		if platform.BestContestRank != nil && *platform.BestContestRank > 0 {
			parts = append(parts, contestRankScore(float64(*platform.BestContestRank))*0.38)
		}
		if len(parts) == 0 {
			continue
		}

		score := 0.0
		weight := 0.0
		if platform.AverageRecentRank != nil && *platform.AverageRecentRank > 0 {
			score += contestRankScore(*platform.AverageRecentRank) * 0.62
			weight += 0.62
		}
		if platform.BestContestRank != nil && *platform.BestContestRank > 0 {
			score += contestRankScore(float64(*platform.BestContestRank)) * 0.38
			weight += 0.38
		}
		if weight > 0 {
			score /= weight
			found = true
			if score > bestScore {
				bestScore = score
			}
		}
	}
	return bestScore, found
}

func contestRankScore(rank float64) float64 {
	if rank <= 1 {
		return 100
	}
	return maxFloat(25, minFloat(100, 100-math.Log10(rank)*12))
}

func flexAccuracyScore(result *ProfileAnalysisResponse) (int, string) {
	score := flexCareerAccuracyScore(result)
	if totalAccepted, totalSubmissions := flexCareerSubmissionTotals(result); totalSubmissions > 0 {
		return score, fmt.Sprintf("%.1f%% career acceptance across %d submissions", percent(totalAccepted, totalSubmissions), totalSubmissions)
	}
	return score, fmt.Sprintf("%.1f%% recent acceptance fallback", result.Overview.AcceptanceRate30)
}

func flexCareerAccuracyScore(result *ProfileAnalysisResponse) int {
	totalAccepted, totalSubmissions := flexCareerSubmissionTotals(result)
	acceptance := result.Overview.AcceptanceRate30
	if totalSubmissions > 0 {
		acceptance = percent(totalAccepted, totalSubmissions)
	} else if result.Overview.TotalSubmissions30 == 0 && result.Overview.TotalSolved > 0 {
		acceptance = 62
	}
	volumeScore := logScaledScore(totalAccepted, 900)
	return clampInt(int(math.Round(acceptance*0.86+float64(volumeScore)*0.14)), 0, 100)
}

func flexCareerSubmissionTotals(result *ProfileAnalysisResponse) (int, int) {
	totalAccepted := 0
	totalSubmissions := 0
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		totalAccepted += platform.TotalAccepted
		totalSubmissions += platform.TotalSubmissions
	}
	if totalAccepted == 0 && result.Overview.TotalSolved > 0 {
		totalAccepted = result.Overview.TotalSolved
	}
	if totalSubmissions == 0 && result.Overview.TotalSubmissions30 > 0 {
		totalSubmissions = result.Overview.TotalSubmissions30
	}
	return totalAccepted, totalSubmissions
}

func flexCareerConsistencyScore(result *ProfileAnalysisResponse) (int, string) {
	activeDays := 0
	contestCount := 0
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		activeDays += platform.CareerActiveDays
		contestCount += platform.ContestCount
	}

	activeDaysScore := logScaledScore(activeDays, 700)
	contestScore := logScaledScore(contestCount, 250)
	solvedScore := logScaledScore(result.Overview.TotalSolved, 1200)
	if activeDays == 0 {
		score := clampInt(int(math.Round(float64(contestScore)*0.55+float64(solvedScore)*0.45)), 0, 100)
		return score, fmt.Sprintf("%d rated contests and %d solved problems", contestCount, result.Overview.TotalSolved)
	}

	score := clampInt(int(math.Round(float64(activeDaysScore)*0.50+float64(contestScore)*0.30+float64(solvedScore)*0.20)), 0, 100)
	return score, fmt.Sprintf("%d career active days and %d rated contests", activeDays, contestCount)
}

func flexPowerScore(result *ProfileAnalysisResponse, ratingScore float64) (int, string) {
	difficultyScore := flexDifficultyStrengthScore(result)
	hardVolumeScore := logScaledScore(result.DifficultyAnalysis.HardSolved, 180)
	if ratingScore > 0 {
		score := clampInt(int(math.Round(ratingScore*0.72+difficultyScore*0.18+float64(hardVolumeScore)*0.10)), 0, 100)
		return score, flexRatingDetail(result)
	}

	score := clampInt(int(math.Round(difficultyScore*0.68+float64(logScaledScore(result.Overview.TotalSolved, 900))*0.32)), 0, 100)
	return score, "Difficulty mix and solved volume; rating unavailable"
}

func flexRatingDetail(result *ProfileAnalysisResponse) string {
	if result.RatingAnalysis.CurrentRating != nil && result.RatingAnalysis.MaxRating != nil {
		return fmt.Sprintf("%s rating %d, peak %d", platformDisplayName(result.RatingAnalysis.PrimaryPlatform), *result.RatingAnalysis.CurrentRating, *result.RatingAnalysis.MaxRating)
	}
	if result.RatingAnalysis.CurrentRating != nil {
		return fmt.Sprintf("%s rating %d", platformDisplayName(result.RatingAnalysis.PrimaryPlatform), *result.RatingAnalysis.CurrentRating)
	}
	return "Platform-calibrated rating strength"
}

func flexDifficultyStrengthScore(result *ProfileAnalysisResponse) float64 {
	mediumHardShare := result.PlatformBreakdownMediumHardShare()
	mediumVolumeScore := logScaledScore(result.DifficultyAnalysis.MediumSolved, 500)
	hardVolumeScore := logScaledScore(result.DifficultyAnalysis.HardSolved, 180)
	return maxFloat(0, minFloat(100, mediumHardShare*0.28+float64(mediumVolumeScore)*0.28+float64(hardVolumeScore)*0.44))
}

func flexBrainsScore(result *ProfileAnalysisResponse, ratingScore float64) (int, string) {
	benchmarkScore := clampInt(int(math.Round(result.Benchmark.CoreCoverage)), 0, 100)
	topicScore := clampInt(len(result.TopicAnalysis.Strong)*18+len(result.TopicAnalysis.Weak)*4+int(math.Round(flexTopicBrainBonus(result.TopicAnalysis.Strong))), 0, 100)
	score := clampInt(int(math.Round(float64(benchmarkScore)*0.45+float64(topicScore)*0.30+ratingScore*0.25)), 0, 100)
	return score, fmt.Sprintf("%.0f%% benchmark coverage with %d strong topics", result.Benchmark.CoreCoverage, len(result.TopicAnalysis.Strong))
}

func flexVersatilityScore(result *ProfileAnalysisResponse, primary PlatformAnalysis) (int, string) {
	activePlatforms := 0
	topicEvidence := map[string]struct{}{}
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		activePlatforms++
		for _, topic := range platform.TopTopics {
			name := canonicalTopicName(topic.Name)
			if name != "" {
				topicEvidence[name] = struct{}{}
			}
		}
	}
	for _, topic := range append(append([]TopicSignalDetail{}, result.TopicAnalysis.Strong...), result.TopicAnalysis.Weak...) {
		name := canonicalTopicName(topic.Topic)
		if name != "" {
			topicEvidence[name] = struct{}{}
		}
	}

	topicScore := clampInt(int(math.Round((float64(min(len(topicEvidence), 12))/12.0)*100)), 0, 100)
	platformScore := clampInt(activePlatforms*32, 0, 100)
	difficultySpread := flexDifficultySpreadScore(result)
	score := clampInt(int(math.Round(float64(topicScore)*0.44+float64(difficultySpread)*0.36+float64(platformScore)*0.20)), 0, 100)
	return score, fmt.Sprintf("%d tracked topics on %s", len(topicEvidence), platformDisplayName(primary.Platform))
}

func flexDifficultySpreadScore(result *ProfileAnalysisResponse) int {
	easy := result.DifficultyAnalysis.EasySolved
	medium := result.DifficultyAnalysis.MediumSolved
	hard := result.DifficultyAnalysis.HardSolved
	total := easy + medium + hard
	if total <= 0 {
		return 0
	}
	coveredBuckets := 0
	for _, value := range []int{easy, medium, hard} {
		if value > 0 {
			coveredBuckets++
		}
	}
	mediumHardShare := percent(medium+hard, total)
	return clampInt(int(math.Round(float64(coveredBuckets)*22+mediumHardShare*0.34+float64(logScaledScore(hard, 120))*0.22)), 0, 100)
}

func flexFormScore(result *ProfileAnalysisResponse) int {
	activeDaysScore := clampInt(int(math.Round((float64(min(result.Consistency.ActiveDays30, 20))/20.0)*100)), 0, 100)
	volumeScore := logScaledScore(result.Overview.Accepted30, 80)
	accuracyScore := 0
	if result.Overview.TotalSubmissions30 > 0 {
		accuracyScore = clampInt(int(math.Round(result.Overview.AcceptanceRate30)), 0, 100)
	}
	momentumScore := clampInt(50+result.RatingAnalysis.Change90Days/2, 0, 100)
	if result.RatingAnalysis.CurrentRating == nil && result.Overview.TotalSubmissions30 == 0 {
		momentumScore = 0
	}
	return clampInt(int(math.Round(float64(activeDaysScore)*0.36+float64(volumeScore)*0.26+float64(accuracyScore)*0.18+float64(momentumScore)*0.20)), 0, 100)
}

func logScaledScore(value int, reference int) int {
	if value <= 0 || reference <= 0 {
		return 0
	}
	score := (math.Log1p(float64(value)) / math.Log1p(float64(reference))) * 100
	return clampInt(int(math.Round(score)), 0, 100)
}

func flexEliteRatingFloor(result *ProfileAnalysisResponse) int {
	floor := 0
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		current := intValue(platform.CurrentRating)
		peak := max(current, intValue(platform.MaxRating))
		switch strings.ToLower(platform.Platform) {
		case "codeforces":
			switch {
			case peak >= 3500:
				floor = max(floor, 98)
			case peak >= 3000:
				floor = max(floor, 95)
			case peak >= 2600:
				floor = max(floor, 90)
			case peak >= 2400:
				floor = max(floor, 85)
			}
		case "leetcode":
			switch {
			case peak >= 2800:
				floor = max(floor, 96)
			case peak >= 2500:
				floor = max(floor, 92)
			case peak >= 2200:
				floor = max(floor, 84)
			}
		case "codechef":
			switch {
			case peak >= 2500:
				floor = max(floor, 97)
			case peak >= 2200:
				floor = max(floor, 90)
			case peak >= 2000:
				floor = max(floor, 82)
			}
		}
	}
	return floor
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
	case score >= 96:
		return "world class"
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
	case score >= 98:
		return "Legend card"
	case score >= 95:
		return "World class"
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
