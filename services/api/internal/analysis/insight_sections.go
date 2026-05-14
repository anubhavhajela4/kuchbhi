package analysis

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func aggregateTopicStats(rows []platformAnalysisData) map[string]*topicAggregate {
	aggregates := map[string]*topicAggregate{}
	for _, row := range rows {
		if row.Status != "active" {
			continue
		}

		for _, topic := range row.TopicStats {
			name := canonicalTopicName(topic.Name)
			if name == "" || topic.Solved <= 0 {
				continue
			}

			key := strings.ToLower(name)
			if aggregates[key] == nil {
				aggregates[key] = &topicAggregate{name: name, platforms: map[string]struct{}{}}
			}
			aggregates[key].solved += topic.Solved
			aggregates[key].platforms[row.Platform] = struct{}{}
		}
	}

	return aggregates
}

func buildBenchmarkAnalysis(rows []platformAnalysisData, mode string) BenchmarkAnalysis {
	expectations := expectedTopicsForMode(mode, rows)
	aggregates := aggregateTopicStats(rows)
	topics := make([]TopicBenchmark, 0, len(expectations))
	totalExpected := 0
	totalCovered := 0

	for _, expectation := range expectations {
		if expectation.expected <= 0 {
			continue
		}

		actual := 0
		if item := aggregates[strings.ToLower(expectation.name)]; item != nil {
			actual = item.solved
		}
		coverage := percent(actual, expectation.expected)
		totalExpected += expectation.expected
		totalCovered += min(actual, expectation.expected)

		topics = append(topics, TopicBenchmark{
			Topic:           expectation.name,
			ExpectedSolved:  expectation.expected,
			ActualSolved:    actual,
			CoveragePercent: coverage,
			Status:          topicCoverageStatus(coverage),
			Importance:      topicImportance(expectation.expected),
			Reason:          fmt.Sprintf("%d solved vs %d expected for the current %s benchmark.", actual, expectation.expected, benchmarkModeLabel(mode)),
		})
	}

	sort.SliceStable(topics, func(i, j int) bool {
		leftRank := topicStatusRank(topics[i].Status)
		rightRank := topicStatusRank(topics[j].Status)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		if topics[i].CoveragePercent == topics[j].CoveragePercent {
			return topics[i].ExpectedSolved > topics[j].ExpectedSolved
		}
		return topics[i].CoveragePercent < topics[j].CoveragePercent
	})

	return BenchmarkAnalysis{
		Mode:         mode,
		LevelLabel:   benchmarkLevelLabel(rows, mode),
		Basis:        benchmarkBasis(rows, mode),
		Explanation:  benchmarkExplanation(mode),
		CoreCoverage: percent(totalCovered, totalExpected),
		Topics:       topics,
	}
}

func buildEvidenceAnalysis(benchmark BenchmarkAnalysis, topics TopicAnalysis, recent []analysisRecentProblem) EvidenceAnalysis {
	focus := firstTopic(topics.Gaps, topics.Weak)
	if focus.Topic == "" {
		for _, item := range benchmark.Topics {
			if item.Status == "weak" || item.Status == "gap" || item.Status == "watch" {
				focus.Topic = item.Topic
				break
			}
		}
	}

	items := make([]TopicEvidence, 0, min(4, len(benchmark.Topics)))
	for _, benchmarkTopic := range benchmark.Topics {
		if benchmarkTopic.Status != "gap" && benchmarkTopic.Status != "weak" && benchmarkTopic.Status != "watch" {
			continue
		}

		problems := matchingEvidenceProblems(recent, benchmarkTopic.Topic, 3)
		reason := benchmarkTopic.Reason
		if len(problems) == 0 {
			reason += " No recent submitted problem with this tag was found, so this is a profile-wide coverage signal rather than a recent-submission signal."
		}

		items = append(items, TopicEvidence{
			Topic:           benchmarkTopic.Topic,
			ExpectedSolved:  benchmarkTopic.ExpectedSolved,
			ActualSolved:    benchmarkTopic.ActualSolved,
			CoveragePercent: benchmarkTopic.CoveragePercent,
			Status:          benchmarkTopic.Status,
			Reason:          reason,
			RecentProblems:  problems,
		})
		if len(items) == 4 {
			break
		}
	}

	return EvidenceAnalysis{FocusTopic: focus.Topic, Items: items}
}

func matchingEvidenceProblems(recent []analysisRecentProblem, topic string, limit int) []EvidenceProblem {
	matches := []EvidenceProblem{}
	for _, problem := range recent {
		if !problemMatchesTopic(problem, topic) {
			continue
		}
		matches = append(matches, evidenceProblemFromRecent(problem))
		if len(matches) == limit {
			break
		}
	}
	return matches
}

func buildFocusPlan(result *ProfileAnalysisResponse) FocusPlan {
	focus := firstTopic(result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak)
	if focus.Topic == "" {
		focus = firstTopic(result.TopicAnalysis.Strong)
	}
	focusTopic := focus.Topic
	if focusTopic == "" {
		focusTopic = "core topics"
	}

	problemStyle := "problems"
	reviewStyle := "missed pattern"
	switch result.Mode {
	case "leetcode":
		problemStyle = "DSA problems"
		reviewStyle = "pattern"
	case "codeforces":
		problemStyle = "contest problems"
		reviewStyle = "implementation or idea miss"
	}

	return FocusPlan{
		FocusTopic:     focusTopic,
		DifficultyBand: result.DifficultyAnalysis.RecommendedBand,
		Rationale:      fmt.Sprintf("The 7-day block keeps practice around %s while forcing repeated exposure to %s.", result.DifficultyAnalysis.RecommendedBand, focusTopic),
		Days: []FocusPlanDay{
			{Day: 1, Theme: "Baseline", Action: fmt.Sprintf("Review 3 recent %s submissions and tag the exact miss type.", focusTopic), Target: "One written diagnosis"},
			{Day: 2, Theme: "Warmup", Action: fmt.Sprintf("Solve 2 easier %s using %s.", problemStyle, focusTopic), Target: "Accuracy before speed"},
			{Day: 3, Theme: "Target band", Action: fmt.Sprintf("Solve 1 %s in %s with %s as the main idea.", problemStyle, result.DifficultyAnalysis.RecommendedBand, focusTopic), Target: "One clean accepted solve"},
			{Day: 4, Theme: "Upsolve", Action: fmt.Sprintf("Redo the first failed or slow %s problem without looking at the solution.", focusTopic), Target: fmt.Sprintf("Explain the %s", reviewStyle)},
			{Day: 5, Theme: "Timed set", Action: fmt.Sprintf("Run a 45-minute set with 1 warmup and 1 %s target problem.", focusTopic), Target: "Track time to first correct idea"},
			{Day: 6, Theme: "Stretch", Action: fmt.Sprintf("Try 1 problem slightly above %s, then read and summarize the editorial.", result.DifficultyAnalysis.RecommendedBand), Target: "One reusable trick"},
			{Day: 7, Theme: "Audit", Action: "Compare solved count, failed attempts, and notes from the week.", Target: "Keep, drop, or repeat this focus"},
		},
	}
}

func buildSplitComparison(rows []platformAnalysisData) SplitComparison {
	leetcodeRows := filterRowsByPlatform(rows, "leetcode")
	codeforcesRows := filterRowsByPlatform(rows, "codeforces")
	return SplitComparison{
		LeetCode:   buildPlatformFocusComparison(leetcodeRows, "leetcode"),
		Codeforces: buildPlatformFocusComparison(codeforcesRows, "codeforces"),
		Overlap:    buildSplitOverlap(leetcodeRows, codeforcesRows),
	}
}

func buildPlatformFocusComparison(rows []platformAnalysisData, mode string) PlatformFocusComparison {
	if !hasActivePlatform(rows, mode) {
		return PlatformFocusComparison{
			Available: false,
			Summary:   platformDisplayName(mode) + " is not synced in this analysis view.",
		}
	}

	analysis := buildTopicAnalysis(rows, mode)
	strengths := topicNames(analysis.Strong)
	weaknesses := topicNames(append(append([]TopicSignalDetail{}, analysis.Weak...), analysis.Gaps...))
	if len(strengths) > 3 {
		strengths = strengths[:3]
	}
	if len(weaknesses) > 3 {
		weaknesses = weaknesses[:3]
	}

	return PlatformFocusComparison{
		Available:  true,
		Summary:    fmt.Sprintf("%s has %d solved problems in the synced profile data.", platformDisplayName(mode), platformSolved(rows, mode)),
		Strengths:  strengths,
		Weaknesses: weaknesses,
	}
}

func buildSplitOverlap(leetcodeRows []platformAnalysisData, codeforcesRows []platformAnalysisData) []SplitOverlap {
	lcAggregates := aggregateTopicStats(leetcodeRows)
	cfAggregates := aggregateTopicStats(codeforcesRows)
	topics := []string{"Dynamic Programming", "Graphs", "Trees", "Binary Search", "Data Structures"}
	result := make([]SplitOverlap, 0, len(topics))

	for _, topic := range topics {
		lcSolved := topicSolvedWithAliases(lcAggregates, topic)
		cfSolved := topicSolvedWithAliases(cfAggregates, topic)
		result = append(result, SplitOverlap{
			Topic:            topic,
			LeetCodeSolved:   lcSolved,
			CodeforcesSolved: cfSolved,
			Signal:           splitSignal(topic, lcSolved, cfSolved),
		})
	}

	return result
}

func buildWeaknessTrend(mode string, topics TopicAnalysis, snapshots []analysisSnapshot) WeaknessTrend {
	current := append(append([]TopicSignalDetail{}, topics.Weak...), topics.Gaps...)
	if len(current) == 0 {
		return WeaknessTrend{
			Status:  "stable",
			Summary: "No current core weakness is visible from the synced benchmark.",
			Items:   []WeaknessTrendItem{},
		}
	}

	items := make([]WeaknessTrendItem, 0, min(4, len(current)))
	if mode != "all" || len(snapshots) == 0 {
		for _, topic := range current[:min(4, len(current))] {
			items = append(items, WeaknessTrendItem{
				Topic:        topic.Topic,
				CurrentScore: topic.Score,
				Direction:    "baseline",
				Evidence:     "This is the current baseline. Trend becomes meaningful after analysis snapshots are saved over time.",
			})
		}
		return WeaknessTrend{
			Status:  "baseline",
			Summary: "Trend tracking needs historical aggregate analysis snapshots; current weaknesses are shown as the baseline.",
			Items:   items,
		}
	}

	previous := map[string]snapshotTopicSignal{}
	for _, topic := range snapshots[0].WeakTopics {
		previous[strings.ToLower(canonicalTopicName(topic.Topic))] = topic
	}

	for _, topic := range current[:min(4, len(current))] {
		prev, ok := previous[strings.ToLower(canonicalTopicName(topic.Topic))]
		item := WeaknessTrendItem{
			Topic:        topic.Topic,
			CurrentScore: topic.Score,
			Direction:    "new",
			Evidence:     "This topic was not present in the latest stored weakness snapshot.",
		}
		if ok {
			item.Direction = "persistent"
			item.Evidence = "This topic is still present in the latest stored weakness snapshot."
			if prev.HasScore {
				previousScore := prev.Score
				item.PreviousScore = &previousScore
				switch {
				case topic.Score >= prev.Score+10:
					item.Direction = "improving"
					item.Evidence = fmt.Sprintf("Coverage score moved from %d to %d.", prev.Score, topic.Score)
				case topic.Score <= prev.Score-10:
					item.Direction = "worsening"
					item.Evidence = fmt.Sprintf("Coverage score moved from %d to %d.", prev.Score, topic.Score)
				}
			}
		}
		items = append(items, item)
	}

	return WeaknessTrend{
		Status:  "tracked",
		Summary: "Current weak topics are compared with the latest stored aggregate analysis snapshot.",
		Items:   items,
	}
}

func buildQuestionQualityAnalysis(recent []analysisRecentProblem, result *ProfileAnalysisResponse) QuestionQualityAnalysis {
	if len(recent) == 0 {
		return QuestionQualityAnalysis{
			Label:   "No recent question data",
			Score:   0,
			Summary: "Sync recent submissions to judge whether the latest practice was productive, routine, or review-heavy.",
			Items:   []QuestionQualityItem{},
		}
	}

	limit := min(10, len(recent))
	items := make([]QuestionQualityItem, 0, limit)
	totalScore := 0
	for _, problem := range recent[:limit] {
		quality, score, reason := classifyQuestionQuality(problem, result)
		totalScore += score
		item := QuestionQualityItem{
			Platform:    problem.Platform,
			Title:       problem.Title,
			Verdict:     problem.Verdict,
			Difficulty:  formatProblemDifficulty(problem.Platform, problem.Difficulty),
			Rating:      problem.Difficulty,
			SubmittedAt: problem.SubmittedAt.UTC().Format(timeFormatRFC3339),
			Quality:     quality,
			Reason:      reason,
			URL:         problem.URL,
			Tags:        normalizeProblemTags(problem.Tags),
		}
		items = append(items, item)
	}

	score := int(math.Round(float64(totalScore) / float64(limit)))
	label := "Low-signal practice"
	switch {
	case score >= 82:
		label = "High-value practice"
	case score >= 65:
		label = "Productive practice"
	case score >= 50:
		label = "Mixed practice quality"
	}

	return QuestionQualityAnalysis{
		Label:   label,
		Score:   score,
		Summary: fmt.Sprintf("The last %d submissions were scored by acceptance, target difficulty, and whether they touched current weak topics.", limit),
		Items:   items,
	}
}

func classifyQuestionQuality(problem analysisRecentProblem, result *ProfileAnalysisResponse) (string, int, string) {
	weakTopic := matchingCurrentWeakTopic(problem, result.TopicAnalysis)
	accepted := isAcceptedVerdict(problem.Verdict)
	inBand := problemInRecommendedBand(problem.Platform, problem.Difficulty, result.DifficultyAnalysis.RecommendedBand)
	belowBand := problemBelowRecommendedBand(problem.Platform, problem.Difficulty, result.DifficultyAnalysis.RecommendedBand)

	if !accepted && weakTopic != "" {
		return "review needed", 72, fmt.Sprintf("The attempt touched %s but was not accepted, so it is useful only if you upsolve and record the miss.", weakTopic)
	}
	if !accepted {
		return "review needed", 60, "The submission was not accepted; value depends on whether you revisit the failed idea."
	}
	if weakTopic != "" && inBand {
		return "high-value", 95, fmt.Sprintf("Accepted, near target difficulty, and directly touches current weak topic %s.", weakTopic)
	}
	if weakTopic != "" {
		return "productive", 84, fmt.Sprintf("Accepted and touches current weak topic %s.", weakTopic)
	}
	if inBand {
		return "productive", 78, "Accepted in the recommended difficulty band."
	}
	if belowBand {
		return "routine", 45, "Accepted below the recommended band; useful as warmup, but low stretch value."
	}
	if problem.Difficulty == nil {
		return "low-evidence", 42, "Difficulty is unknown, so the analysis cannot confirm whether this was stretch practice."
	}

	return "stretch", 74, "Accepted above the current target band; count it as useful only if the pattern was reusable."
}

func evidenceProblemFromRecent(problem analysisRecentProblem) EvidenceProblem {
	return EvidenceProblem{
		Platform:    problem.Platform,
		Title:       problem.Title,
		Verdict:     problem.Verdict,
		Difficulty:  formatProblemDifficulty(problem.Platform, problem.Difficulty),
		Rating:      problem.Difficulty,
		SubmittedAt: problem.SubmittedAt.UTC().Format(timeFormatRFC3339),
		URL:         problem.URL,
		Tags:        normalizeProblemTags(problem.Tags),
	}
}

func filterRowsByPlatform(rows []platformAnalysisData, platform string) []platformAnalysisData {
	filtered := []platformAnalysisData{}
	for _, row := range rows {
		if row.Platform == platform {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func benchmarkLevelLabel(rows []platformAnalysisData, mode string) string {
	switch mode {
	case "codeforces":
		rating := platformRating(rows, "codeforces")
		if rating > 0 {
			return fmt.Sprintf("Codeforces %s benchmark", ratingBucket(rating))
		}
		return fmt.Sprintf("Codeforces inferred %s benchmark", ratingBucket(inferredCodeforcesRating(platformSolved(rows, "codeforces"))))
	case "leetcode":
		return fmt.Sprintf("LeetCode %s solved benchmark", solvedBucket(platformSolved(rows, "leetcode")))
	default:
		parts := []string{}
		if hasActivePlatform(rows, "codeforces") {
			parts = append(parts, benchmarkLevelLabel(rows, "codeforces"))
		}
		if hasActivePlatform(rows, "leetcode") {
			parts = append(parts, benchmarkLevelLabel(rows, "leetcode"))
		}
		if len(parts) == 0 {
			return "No benchmark available"
		}
		return strings.Join(parts, " + ")
	}
}

func benchmarkBasis(rows []platformAnalysisData, mode string) string {
	switch mode {
	case "codeforces":
		rating := platformRating(rows, "codeforces")
		if rating > 0 {
			return fmt.Sprintf("Based on current Codeforces rating %d and %d synced solves.", rating, platformSolved(rows, "codeforces"))
		}
		return fmt.Sprintf("Based on %d synced Codeforces solves because no rating signal is available.", platformSolved(rows, "codeforces"))
	case "leetcode":
		return fmt.Sprintf("Based on %d synced LeetCode solves and profile-wide tag counts.", platformSolved(rows, "leetcode"))
	default:
		return "Based on the strongest available Codeforces and LeetCode benchmark signals; CodeChef is included in totals but not used for core-topic expectations yet."
	}
}

func benchmarkExplanation(mode string) string {
	switch mode {
	case "leetcode":
		return "A weakness means profile-wide DSA pattern coverage is below what is expected for the solved-count tier."
	case "codeforces":
		return "A weakness means core contest-topic coverage is below what is expected around the current or inferred rating tier."
	default:
		return "The aggregate benchmark merges LC DSA coverage with CF contest-topic expectations and highlights the lowest core coverage first."
	}
}

func benchmarkModeLabel(mode string) string {
	if mode == "all" {
		return "aggregate"
	}
	return platformDisplayName(mode)
}

func ratingBucket(rating int) string {
	switch {
	case rating < 1200:
		return "<1200"
	case rating < 1400:
		return "1200-1399"
	case rating < 1600:
		return "1400-1599"
	case rating < 1800:
		return "1600-1799"
	case rating < 2000:
		return "1800-1999"
	default:
		return "2000+"
	}
}

func solvedBucket(totalSolved int) string {
	switch {
	case totalSolved < 100:
		return "<100"
	case totalSolved < 300:
		return "100-299"
	case totalSolved < 600:
		return "300-599"
	default:
		return "600+"
	}
}

func topicCoverageStatus(coverage float64) string {
	switch {
	case coverage >= 115:
		return "ahead"
	case coverage >= 80:
		return "on_track"
	case coverage >= 55:
		return "watch"
	case coverage > 0:
		return "weak"
	default:
		return "gap"
	}
}

func topicStatusRank(status string) int {
	switch status {
	case "gap":
		return 0
	case "weak":
		return 1
	case "watch":
		return 2
	case "on_track":
		return 3
	case "ahead":
		return 4
	default:
		return 5
	}
}

func topicImportance(expected int) string {
	switch {
	case expected >= 45:
		return "core"
	case expected >= 20:
		return "high"
	default:
		return "supporting"
	}
}

func problemMatchesTopic(problem analysisRecentProblem, topic string) bool {
	for _, tag := range problem.Tags {
		if topicAliasMatch(topic, tag) {
			return true
		}
	}
	return false
}

func topicAliasMatch(topic string, tag string) bool {
	target := canonicalTopicName(topic)
	value := canonicalTopicName(tag)
	if target == "" || value == "" {
		return false
	}
	if target == value {
		return true
	}
	if target == "Data Structures" {
		return value == "Hash Table" || value == "Heap" || value == "Arrays" || value == "Strings"
	}
	if target == "Graphs" {
		return value == "Trees"
	}
	return false
}

func topicSolvedWithAliases(aggregates map[string]*topicAggregate, topic string) int {
	total := 0
	for _, item := range aggregates {
		if topicAliasMatch(topic, item.name) {
			total += item.solved
		}
	}
	return total
}

func matchingCurrentWeakTopic(problem analysisRecentProblem, topics TopicAnalysis) string {
	for _, topic := range append(append([]TopicSignalDetail{}, topics.Gaps...), topics.Weak...) {
		if problemMatchesTopic(problem, topic.Topic) {
			return topic.Topic
		}
	}
	return ""
}

func splitSignal(topic string, lcSolved int, cfSolved int) string {
	switch {
	case lcSolved == 0 && cfSolved == 0:
		return "No synced evidence on either side."
	case lcSolved > 0 && cfSolved == 0:
		return fmt.Sprintf("%s exists in DSA practice, but contest-side transfer is not visible yet.", topic)
	case lcSolved == 0 && cfSolved > 0:
		return fmt.Sprintf("%s appears in contest practice, but the DSA pattern base is thin.", topic)
	case lcSolved >= cfSolved*2:
		return "DSA-side evidence is stronger; add timed contest applications."
	case cfSolved >= lcSolved*2:
		return "Contest-side evidence is stronger; add pattern-focused DSA reinforcement."
	default:
		return "Balanced evidence across DSA and contest practice."
	}
}

func formatProblemDifficulty(platform string, difficulty *int) string {
	if difficulty == nil || *difficulty <= 0 {
		return "Unknown"
	}
	if platform == "leetcode" {
		switch *difficulty {
		case 1:
			return "Easy"
		case 2:
			return "Medium"
		case 3:
			return "Hard"
		}
	}
	return strconv.Itoa(*difficulty)
}

func normalizeProblemTags(tags []string) []string {
	result := []string{}
	seen := map[string]struct{}{}
	for _, tag := range tags {
		tag = canonicalTopicName(tag)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, tag)
	}
	return result
}

func isAcceptedVerdict(verdict string) bool {
	normalized := strings.ToLower(strings.TrimSpace(verdict))
	switch normalized {
	case "accepted", "ac", "ok", "correct", "correct answer", "passed":
		return true
	default:
		return false
	}
}

func problemInRecommendedBand(platform string, difficulty *int, band string) bool {
	if difficulty == nil || *difficulty <= 0 {
		return false
	}
	if platform == "leetcode" {
		return *difficulty == 2 || *difficulty == 3
	}

	low, high := parseRatingBand(band)
	if low == 0 && high == 0 {
		return false
	}
	if high == 0 {
		return *difficulty >= low
	}
	return *difficulty >= low && *difficulty <= high
}

func problemBelowRecommendedBand(platform string, difficulty *int, band string) bool {
	if difficulty == nil || *difficulty <= 0 {
		return false
	}
	if platform == "leetcode" {
		return *difficulty == 1
	}

	low, _ := parseRatingBand(band)
	return low > 0 && *difficulty < low
}

func parseRatingBand(band string) (int, int) {
	band = strings.TrimSpace(strings.TrimSuffix(band, "+"))
	if strings.Contains(band, "-") {
		parts := strings.SplitN(band, "-", 2)
		low, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		high, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		return low, high
	}

	low, _ := strconv.Atoi(strings.TrimSpace(band))
	return low, 0
}

const timeFormatRFC3339 = "2006-01-02T15:04:05Z07:00"
