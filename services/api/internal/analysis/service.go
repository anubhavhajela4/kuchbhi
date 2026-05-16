package analysis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
)

type Service struct {
	repository *Repository
	coach      CoachProvider
	logger     *slog.Logger
}

func NewService(repository *Repository, coach ...CoachProvider) *Service {
	service := &Service{repository: repository}
	if len(coach) > 0 {
		service.coach = coach[0]
	}
	return service
}

func (s *Service) WithLogger(logger *slog.Logger) *Service {
	s.logger = logger
	return s
}

func (s *Service) Recompute(ctx context.Context, userID string) (*Summary, error) {
	result, err := s.GetProfileAnalysis(ctx, userID, "all")
	if err != nil {
		return nil, err
	}

	return &Summary{
		ConsistencyScore:      result.Consistency.Score,
		StrongTopics:          topicNames(result.TopicAnalysis.Strong),
		WeakTopics:            topicNames(result.TopicAnalysis.Weak),
		RecommendedDifficulty: result.DifficultyAnalysis.RecommendedBand,
	}, nil
}

func (s *Service) GetProfileAnalysis(ctx context.Context, userID string, mode string) (*ProfileAnalysisResponse, error) {
	data, err := s.repository.LoadProfileAnalysisData(ctx, userID)
	if err != nil {
		return nil, err
	}

	normalizedMode := normalizeAnalysisMode(mode)
	result := buildProfileAnalysis(filterAnalysisData(data, normalizedMode), time.Now().UTC(), normalizedMode)
	s.applyAICoach(ctx, result)

	return result, nil
}

func (s *Service) GetCodeforcesTags(ctx context.Context, userID string, limit int) (*CodeforcesTagsResponse, error) {
	totalSolved, tags, err := s.repository.CodeforcesTagDistribution(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	return &CodeforcesTagsResponse{
		Platform:         "codeforces",
		TotalSolved:      totalSolved,
		DistinctTagCount: len(tags),
		TagDistribution:  tags,
	}, nil
}

func (s *Service) ListCodeforcesSolvedProblems(ctx context.Context, userID string, filters SolvedProblemFilters) (*CodeforcesSolvedProblemsResponse, error) {
	total, items, err := s.repository.CodeforcesSolvedProblems(ctx, userID, filters)
	if err != nil {
		return nil, err
	}

	return &CodeforcesSolvedProblemsResponse{
		Platform: "codeforces",
		Total:    total,
		Items:    items,
	}, nil
}

func (s *Service) GetCodeforcesSummary(ctx context.Context, userID string) (*CodeforcesSummaryResponse, error) {
	return s.repository.CodeforcesSummary(ctx, userID)
}

type topicAggregate struct {
	name      string
	solved    int
	platforms map[string]struct{}
}

type topicExpectation struct {
	name     string
	expected int
}

func normalizeAnalysisMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "leetcode", "lc":
		return "leetcode"
	case "codeforces", "cf":
		return "codeforces"
	default:
		return "all"
	}
}

func filterAnalysisData(data *profileAnalysisData, mode string) *profileAnalysisData {
	if mode == "all" {
		return data
	}

	filtered := &profileAnalysisData{
		Platforms:      []platformAnalysisData{},
		Ratings:        []analysisRatingEvent{},
		RecentProblems: []analysisRecentProblem{},
	}
	for _, platform := range data.Platforms {
		if platform.Platform == mode {
			filtered.Platforms = append(filtered.Platforms, platform)
		}
	}
	for _, rating := range data.Ratings {
		if rating.Platform == mode {
			filtered.Ratings = append(filtered.Ratings, rating)
		}
	}
	for _, problem := range data.RecentProblems {
		if problem.Platform == mode {
			filtered.RecentProblems = append(filtered.RecentProblems, problem)
		}
	}
	return filtered
}

func analysisModeFocus(mode string) string {
	switch mode {
	case "leetcode":
		return "DSA-focused interview readiness from LeetCode topic, difficulty, and consistency data."
	case "codeforces":
		return "CP-focused contest readiness from Codeforces rating, tags, volume, and difficulty data."
	default:
		return "Aggregate training analysis across all synced competitive-programming profiles."
	}
}

func buildProfileAnalysis(data *profileAnalysisData, now time.Time, mode string) *ProfileAnalysisResponse {
	ratings := buildPlatformRatingSignals(data.Ratings, now)
	platforms := buildPlatformAnalysis(data.Platforms, ratings)
	topicAnalysis := buildTopicAnalysis(data.Platforms, mode)
	difficulty := buildDifficultyAnalysis(platforms, ratings)
	consistency := buildConsistencyAnalysis(data.Platforms)
	rating := buildRatingAnalysis(ratings, mode)
	velocity := buildVelocityAnalysis(platforms, consistency)
	growth := buildGrowthAnalysis(rating, consistency)
	overview := buildAnalysisOverview(platforms, topicAnalysis, difficulty, consistency)

	response := &ProfileAnalysisResponse{
		GeneratedAt:        now.Format(time.RFC3339),
		Mode:               mode,
		Focus:              analysisModeFocus(mode),
		Coverage:           buildCoverage(data.Platforms, platforms),
		Overview:           overview,
		PlatformBreakdown:  platforms,
		TopicAnalysis:      topicAnalysis,
		DifficultyAnalysis: difficulty,
		Consistency:        consistency,
		RatingAnalysis:     rating,
		Velocity:           velocity,
		Growth:             growth,
	}
	response.Benchmark = buildBenchmarkAnalysis(data.Platforms, mode)
	response.Evidence = buildEvidenceAnalysis(response.Benchmark, topicAnalysis, data.RecentProblems)
	response.SplitComparison = buildSplitComparison(data.Platforms)
	response.QuestionQuality = buildQuestionQualityAnalysis(data.RecentProblems, response)
	response.ProfileNarrative = buildProfileNarrative(response)
	response.SkillScores = buildSkillScores(response)
	response.FlexCard = buildFlexCard(response)
	response.Recommendations = buildRecommendations(response)
	response.AIInsights = buildAIInsights(response)

	return response
}

func (s *Service) applyAICoach(ctx context.Context, result *ProfileAnalysisResponse) {
	if s.coach == nil || result == nil {
		return
	}

	coachCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	coach, err := s.coach.GenerateCoach(coachCtx, result)
	if err != nil {
		s.logAICoachFailure(err)
		return
	}

	if len(coach.Insights) > 0 {
		result.AIInsights = append(coach.Insights, result.AIInsights...)
	}
	if hasProfileNarrative(coach.ProfileNarrative) {
		if strings.TrimSpace(coach.ProfileNarrative.Source) == "" {
			coach.ProfileNarrative.Source = "ai"
		}
		result.ProfileNarrative = coach.ProfileNarrative
	}
	if hasFlexCardCopy(coach.FlexCard) {
		applyFlexCardCopy(&result.FlexCard, coach.FlexCard)
	}
	if len(coach.Recommendations) > 0 {
		result.Recommendations = append(coach.Recommendations, result.Recommendations...)
	}
}

func hasProfileNarrative(narrative ProfileNarrative) bool {
	return len(narrative.Strengths) > 0 || len(narrative.Weaknesses) > 0 || len(narrative.BehaviorPatterns) > 0
}

func hasFlexCardCopy(card FlexCard) bool {
	return strings.TrimSpace(card.Title) != "" || strings.TrimSpace(card.Trait) != "" || strings.TrimSpace(card.Tagline) != ""
}

func applyFlexCardCopy(target *FlexCard, copy FlexCard) {
	if target == nil {
		return
	}
	if title := strings.TrimSpace(copy.Title); title != "" {
		target.Title = title
	}
	if trait := strings.TrimSpace(copy.Trait); trait != "" {
		target.Trait = trait
	}
	if tagline := strings.TrimSpace(copy.Tagline); tagline != "" {
		target.Tagline = tagline
	}
	target.Source = "ai-polished"
}

func (s *Service) logAICoachFailure(err error) {
	if s == nil || s.logger == nil || err == nil {
		return
	}
	if isSoftAICoachError(err) {
		s.logger.Debug("ai coach generation skipped", "error", err)
		return
	}
	s.logger.Warn("ai coach generation failed", "error", err)
}

func isSoftAICoachError(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	message := err.Error()
	return strings.Contains(message, "decode ai coach json")
}

func buildPlatformAnalysis(rows []platformAnalysisData, ratings map[string]PlatformRatingSignal) []PlatformAnalysis {
	result := make([]PlatformAnalysis, 0, len(rows))
	for _, row := range rows {
		topics := topTopicScores(row.TopicStats, 4)
		signal := ratings[row.Platform]
		currentRating := firstIntPointer(signal.CurrentRating, row.ContestRanking.CurrentRating)
		maxRating := firstIntPointer(signal.MaxRating, row.ContestRanking.MaxRating)
		lastSyncedAt := formatOptionalTime(row.LastSyncedAt)

		result = append(result, PlatformAnalysis{
			Platform:                row.Platform,
			Handle:                  row.Handle,
			Status:                  row.Status,
			DataConfidence:          row.DataConfidence,
			LastSyncedAt:            lastSyncedAt,
			TotalSolved:             row.TotalSolved,
			EasySolved:              row.EasySolved,
			MediumSolved:            row.MediumSolved,
			HardSolved:              row.HardSolved,
			Accepted30:              row.Window30Days.AcceptedSubmissions,
			Submissions30:           row.Window30Days.Submissions,
			ActiveDays30:            row.Window30Days.ActiveDays,
			AcceptanceRate30:        percent(row.Window30Days.AcceptedSubmissions, row.Window30Days.Submissions),
			AcceptedPerActiveDay:    ratio(row.Window30Days.AcceptedSubmissions, row.Window30Days.ActiveDays),
			SubmissionsPerActiveDay: ratio(row.Window30Days.Submissions, row.Window30Days.ActiveDays),
			MediumHardShare:         percent(row.MediumSolved+row.HardSolved, row.EasySolved+row.MediumSolved+row.HardSolved),
			TopicDiversity:          len(topics),
			CurrentRating:           currentRating,
			MaxRating:               maxRating,
			RatingChange90:          signal.Change90Days,
			AvatarURL:               strings.TrimSpace(row.AvatarURL),
			TopTopics:               topics,
			DifficultyMix:           row.DifficultyDistribution,
			DataNotes:               row.DataNotes,
		})
	}

	return result
}

func buildTopicAnalysis(rows []platformAnalysisData, mode string) TopicAnalysis {
	aggregates := aggregateTopicStats(rows)
	expectations := expectedTopicsForMode(mode, rows)
	strong := buildExpectedTopicStrengths(aggregates, expectations)
	weak, gaps := buildExpectedTopicWeaknesses(aggregates, expectations)
	if len(strong) == 0 {
		strong = buildFallbackTopicStrengths(aggregates, expectations)
	}

	return TopicAnalysis{Strong: strong, Weak: weak, Gaps: gaps}
}

func buildExpectedTopicStrengths(aggregates map[string]*topicAggregate, expectations []topicExpectation) []TopicSignalDetail {
	type strengthCandidate struct {
		signal TopicSignalDetail
		ratio  float64
	}

	candidates := []strengthCandidate{}
	for _, expectation := range expectations {
		item := aggregates[strings.ToLower(expectation.name)]
		if item == nil || item.solved <= 0 || expectation.expected <= 0 {
			continue
		}

		ratio := float64(item.solved) / float64(expectation.expected)
		if ratio < 1 {
			continue
		}

		candidates = append(candidates, strengthCandidate{
			signal: expectedTopicSignal(item, expectation, fmt.Sprintf("%s is above the expected evidence for this level: %d solved vs %d expected.", expectation.name, item.solved, expectation.expected)),
			ratio:  ratio,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].ratio == candidates[j].ratio {
			return candidates[i].signal.Solved > candidates[j].signal.Solved
		}
		return candidates[i].ratio > candidates[j].ratio
	})

	strong := make([]TopicSignalDetail, 0, min(4, len(candidates)))
	for _, candidate := range candidates[:min(4, len(candidates))] {
		strong = append(strong, candidate.signal)
	}

	return strong
}

func buildExpectedTopicWeaknesses(aggregates map[string]*topicAggregate, expectations []topicExpectation) ([]TopicSignalDetail, []TopicSignalDetail) {
	type weaknessCandidate struct {
		signal   TopicSignalDetail
		coverage float64
		gap      int
	}

	candidates := []weaknessCandidate{}
	for _, expectation := range expectations {
		if expectation.expected <= 0 {
			continue
		}

		item := aggregates[strings.ToLower(expectation.name)]
		solved := 0
		if item != nil {
			solved = item.solved
		}

		coverage := float64(solved) / float64(expectation.expected)
		if coverage >= 0.78 {
			continue
		}

		signal := expectedTopicSignal(item, expectation, fmt.Sprintf("%s is below the expected evidence for this level: %d solved vs %d expected.", expectation.name, solved, expectation.expected))
		candidates = append(candidates, weaknessCandidate{
			signal:   signal,
			coverage: coverage,
			gap:      expectation.expected - solved,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].coverage == candidates[j].coverage {
			return candidates[i].gap > candidates[j].gap
		}
		return candidates[i].coverage < candidates[j].coverage
	})

	weak := []TopicSignalDetail{}
	gaps := []TopicSignalDetail{}
	for _, candidate := range candidates {
		if candidate.signal.Solved > 0 {
			if len(weak) < 4 {
				weak = append(weak, candidate.signal)
			}
			continue
		}

		if len(gaps) < 4 {
			gaps = append(gaps, candidate.signal)
		}
	}

	if len(weak) < 2 {
		for _, candidate := range candidates {
			if candidate.signal.Solved > 0 || len(weak) == 4 {
				continue
			}
			weak = append(weak, candidate.signal)
		}
	}

	return weak, gaps
}

func buildFallbackTopicStrengths(aggregates map[string]*topicAggregate, expectations []topicExpectation) []TopicSignalDetail {
	expected := map[string]topicExpectation{}
	for _, expectation := range expectations {
		expected[strings.ToLower(expectation.name)] = expectation
	}

	all := make([]*topicAggregate, 0, len(aggregates))
	for _, item := range aggregates {
		if _, ok := expected[strings.ToLower(item.name)]; !ok {
			continue
		}
		all = append(all, item)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].solved == all[j].solved {
			return all[i].name < all[j].name
		}
		return all[i].solved > all[j].solved
	})

	strong := make([]TopicSignalDetail, 0, min(4, len(all)))
	for _, item := range all[:min(4, len(all))] {
		expectation := expected[strings.ToLower(item.name)]
		strong = append(strong, expectedTopicSignal(item, expectation, fmt.Sprintf("%s is the strongest core-topic evidence available: %d solved vs %d expected.", item.name, item.solved, expectation.expected)))
	}

	return strong
}

func buildDifficultyAnalysis(platforms []PlatformAnalysis, ratings map[string]PlatformRatingSignal) DifficultyAnalysis {
	var easy int
	var medium int
	var hard int
	var unknown int
	var highestRating *int
	for _, platform := range platforms {
		if platform.Status != "active" {
			continue
		}
		easy += platform.EasySolved
		medium += platform.MediumSolved
		hard += platform.HardSolved
		for label, count := range platform.DifficultyMix {
			if strings.EqualFold(label, "unknown") {
				unknown += count
			}
		}
		highestRating = higherPointer(highestRating, platform.CurrentRating)
	}
	for _, signal := range ratings {
		highestRating = higherPointer(highestRating, signal.CurrentRating)
	}

	band := recommendedDifficultyBand(highestRating)
	reason := "Use the recommended band to stretch without turning practice into random hard grinding."
	if hard == 0 && easy+medium > 0 {
		reason = "Hard-problem evidence is still thin, so the next band should build controlled exposure above comfort level."
	} else if medium < easy/2 && easy > 0 {
		reason = "Medium coverage is low relative to easy solves, so medium-rated practice should be the next stable target."
	}

	return DifficultyAnalysis{
		EasySolved:      easy,
		MediumSolved:    medium,
		HardSolved:      hard,
		UnknownSolved:   unknown,
		RecommendedBand: band,
		Reason:          reason,
	}
}

func buildConsistencyAnalysis(rows []platformAnalysisData) ConsistencyAnalysis {
	active30 := map[string]struct{}{}
	accepted30 := 0
	submissions30 := 0
	currentStreak := 0

	for _, row := range rows {
		if row.Status != "active" {
			continue
		}
		addActiveDates(active30, row.Window30Days.DailyActivity)
		accepted30 += row.Window30Days.AcceptedSubmissions
		submissions30 += row.Window30Days.Submissions
		currentStreak = max(currentStreak, row.Window30Days.CurrentStreakDays)
	}

	acceptance := percent(accepted30, submissions30)
	score := clampInt(int(math.Round((float64(len(active30))/30.0)*55+float64(currentStreak)*4+acceptance*0.25)), 0, 100)
	label := "Needs rhythm"
	switch {
	case score >= 80:
		label = "Contest ready rhythm"
	case score >= 60:
		label = "Stable practice rhythm"
	case score >= 40:
		label = "Building consistency"
	}

	return ConsistencyAnalysis{
		Score:             score,
		ActiveDays30:      len(active30),
		Accepted30:        accepted30,
		CurrentStreakDays: currentStreak,
		Label:             label,
		Reason:            fmt.Sprintf("%d active days in 30 days, %d accepted submissions, %.1f%% recent acceptance.", len(active30), accepted30, acceptance),
	}
}

func buildRatingAnalysis(ratings map[string]PlatformRatingSignal, mode string) RatingAnalysis {
	items := make([]PlatformRatingSignal, 0, len(ratings))
	for _, item := range ratings {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if mode == "all" {
			leftRank := aggregateRatingPlatformRank(items[i].Platform)
			rightRank := aggregateRatingPlatformRank(items[j].Platform)
			if leftRank != rightRank {
				return leftRank < rightRank
			}
		}

		left := intValue(items[i].CurrentRating)
		right := intValue(items[j].CurrentRating)
		if left == right {
			return items[i].Platform < items[j].Platform
		}
		return left > right
	})

	result := RatingAnalysis{ByPlatform: items, Momentum: "unrated"}
	if len(items) == 0 {
		return result
	}

	primary := items[0]
	result.PrimaryPlatform = primary.Platform
	result.CurrentRating = primary.CurrentRating
	result.MaxRating = primary.MaxRating
	result.Change90Days = primary.Change90Days
	result.Momentum = ratingMomentum(primary.Change90Days)
	return result
}

func aggregateRatingPlatformRank(platform string) int {
	switch platform {
	case "codeforces":
		return 0
	case "leetcode":
		return 1
	case "codechef":
		return 2
	default:
		return 3
	}
}

func buildVelocityAnalysis(platforms []PlatformAnalysis, consistency ConsistencyAnalysis) VelocityAnalysis {
	accepted := 0
	submissions := 0
	for _, platform := range platforms {
		if platform.Status != "active" {
			continue
		}
		accepted += platform.Accepted30
		submissions += platform.Submissions30
	}

	acceptedPerDay := ratio(accepted, consistency.ActiveDays30)
	submissionsPerDay := ratio(submissions, consistency.ActiveDays30)
	activeRate := percent(consistency.ActiveDays30, 30)
	score := clampInt(int(math.Round(activeRate*0.45+minFloat(acceptedPerDay, 4)*10+minFloat(submissionsPerDay, 8)*3)), 0, 100)
	label := "Low recent velocity"
	switch {
	case score >= 80:
		label = "High training velocity"
	case score >= 60:
		label = "Healthy training velocity"
	case score >= 40:
		label = "Moderate training velocity"
	}

	return VelocityAnalysis{
		Score:                   score,
		Label:                   label,
		AcceptedPerActiveDay30:  acceptedPerDay,
		SubmissionsPerActiveDay: submissionsPerDay,
		ActiveDayRate30:         activeRate,
		Reason:                  fmt.Sprintf("%.1f accepted and %.1f submissions per active day over %d active days.", acceptedPerDay, submissionsPerDay, consistency.ActiveDays30),
	}
}

func buildGrowthAnalysis(rating RatingAnalysis, consistency ConsistencyAnalysis) GrowthAnalysis {
	change := rating.Change90Days
	score := 45 + int(math.Round(float64(change)/2.0)) + consistency.Score/5
	if rating.CurrentRating != nil && rating.MaxRating != nil && *rating.MaxRating > 0 {
		score += int(math.Round((float64(*rating.CurrentRating) / float64(*rating.MaxRating)) * 15))
	}
	score = clampInt(score, 0, 100)

	label := "No rating signal yet"
	if rating.CurrentRating != nil {
		label = "Stable rating base"
		switch {
		case change >= 80:
			label = "Fast rating growth"
		case change >= 30:
			label = "Positive rating growth"
		case change <= -80:
			label = "Sharp rating drop"
		case change <= -30:
			label = "Rating pressure"
		}
	}

	return GrowthAnalysis{
		Score:          score,
		Label:          label,
		RatingChange90: change,
		CurrentRating:  rating.CurrentRating,
		MaxRating:      rating.MaxRating,
		Reason:         fmt.Sprintf("Rating momentum is %s with a 90-day change of %+d.", rating.Momentum, change),
	}
}

func buildAnalysisOverview(platforms []PlatformAnalysis, topics TopicAnalysis, difficulty DifficultyAnalysis, consistency ConsistencyAnalysis) AnalysisOverview {
	totalSolved := 0
	submissions30 := 0
	accepted30 := 0
	for _, platform := range platforms {
		if platform.Status != "active" {
			continue
		}
		totalSolved += platform.TotalSolved
		submissions30 += platform.Submissions30
		accepted30 += platform.Accepted30
	}

	return AnalysisOverview{
		TotalSolved:        totalSolved,
		TotalSubmissions30: submissions30,
		Accepted30:         accepted30,
		AcceptanceRate30:   percent(accepted30, submissions30),
		SolveVelocity30:    ratio(accepted30, consistency.ActiveDays30),
		SubmissionVelocity: ratio(submissions30, consistency.ActiveDays30),
		ActiveDays30:       consistency.ActiveDays30,
		StrongTopicCount:   len(topics.Strong),
		WeakTopicCount:     len(topics.Weak) + len(topics.Gaps),
		RecommendedBand:    difficulty.RecommendedBand,
	}
}

func buildCoverage(rows []platformAnalysisData, platforms []PlatformAnalysis) AnalysisCoverage {
	connected := make([]string, 0, len(rows))
	included := []string{}
	missing := []string{}
	lowestConfidence := "high"
	for _, row := range rows {
		connected = append(connected, row.Platform)
		if row.Status == "active" && row.TotalSolved > 0 {
			included = append(included, row.Platform)
		} else {
			missing = append(missing, fmt.Sprintf("%s needs a successful sync", platformDisplayName(row.Platform)))
		}
		lowestConfidence = lowerConfidence(lowestConfidence, row.DataConfidence)
	}
	if len(platforms) == 0 {
		lowestConfidence = "low"
	}

	return AnalysisCoverage{
		ConnectedPlatforms: connected,
		IncludedPlatforms:  included,
		MissingData:        missing,
		DataConfidence:     lowestConfidence,
	}
}

func (analysis TopicAnalysis) StrongTopicCount() int {
	return len(analysis.Strong)
}

func (result *ProfileAnalysisResponse) PlatformBreakdownMediumHardShare() float64 {
	easy := 0
	medium := 0
	hard := 0
	for _, platform := range result.PlatformBreakdown {
		if platform.Status != "active" {
			continue
		}
		easy += platform.EasySolved
		medium += platform.MediumSolved
		hard += platform.HardSolved
	}

	return percent(medium+hard, easy+medium+hard)
}

func buildProfileNarrative(result *ProfileAnalysisResponse) ProfileNarrative {
	strengths := []ProfileNarrativeItem{}
	weaknesses := []ProfileNarrativeItem{}
	behaviors := []ProfileNarrativeItem{}

	if result.RatingAnalysis.CurrentRating != nil {
		strengths = append(strengths, ProfileNarrativeItem{
			Title:      "Rating base is real",
			Detail:     fmt.Sprintf("%s rating signal is strong enough to treat this as a trained profile, not a beginner baseline.", platformDisplayName(result.RatingAnalysis.PrimaryPlatform)),
			Evidence:   fmt.Sprintf("Current rating %d, max rating %s, 90-day change %+d.", *result.RatingAnalysis.CurrentRating, optionalRatingText(result.RatingAnalysis.MaxRating), result.RatingAnalysis.Change90Days),
			Confidence: 84,
		})
	}

	if len(result.TopicAnalysis.Strong) > 0 {
		topics := topicNames(result.TopicAnalysis.Strong)
		if len(topics) > 3 {
			topics = topics[:3]
		}
		title := "Topic strengths are visible"
		if containsAnyTopic(topics, "Math", "Implementation", "Greedy") {
			title = "CP/math instincts show up"
		}
		strengths = append(strengths, ProfileNarrativeItem{
			Title:      title,
			Detail:     "Your strongest solved-topic evidence is not random volume; it clusters around repeatable CP/DSA patterns.",
			Evidence:   fmt.Sprintf("Top strength signals: %s.", strings.Join(topics, ", ")),
			Confidence: 82,
		})
	}

	if len(strengths) == 0 {
		strengths = append(strengths, ProfileNarrativeItem{
			Title:      "Solved volume exists",
			Detail:     "There is enough synced solved-problem evidence to produce a personalized training readout.",
			Evidence:   fmt.Sprintf("%d total solved across included profiles.", result.Overview.TotalSolved),
			Confidence: 70,
		})
	}

	if result.Consistency.Score < 70 {
		weaknesses = append(weaknesses, ProfileNarrativeItem{
			Title:      "Consistency is the main limiter",
			Detail:     "The current data points more to rhythm risk than raw ability risk.",
			Evidence:   result.Consistency.Reason,
			Confidence: 86,
		})
	}

	weakFocus := firstTopic(result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak)
	if weakFocus.Topic != "" {
		weaknesses = append(weaknesses, ProfileNarrativeItem{
			Title:      "Topic variety needs work",
			Detail:     fmt.Sprintf("%s is under the expected coverage for your benchmark level.", weakFocus.Topic),
			Evidence:   weakFocus.Reason,
			Confidence: 82,
		})
	}

	if len(weaknesses) == 0 {
		weaknesses = append(weaknesses, ProfileNarrativeItem{
			Title:      "Next weakness needs more evidence",
			Detail:     "No severe core weakness is visible, so the next improvement should come from deliberate benchmark tracking.",
			Evidence:   fmt.Sprintf("%d weak/gap topics found in this view.", result.Overview.WeakTopicCount),
			Confidence: 64,
		})
	}

	if result.Consistency.ActiveDays30 > 0 && result.Consistency.ActiveDays30 <= 10 && result.Consistency.Accepted30 >= 10 {
		behaviors = append(behaviors, ProfileNarrativeItem{
			Title:      "Bursty practice pattern",
			Detail:     "You tend to generate meaningful accepted volume on relatively few active days instead of distributing practice.",
			Evidence:   fmt.Sprintf("%d accepted submissions across only %d active days in the last 30 days.", result.Consistency.Accepted30, result.Consistency.ActiveDays30),
			Confidence: 84,
		})
	}

	if result.Overview.TotalSubmissions30 > 0 {
		attemptsPerAccepted := ratio(result.Overview.TotalSubmissions30, max(1, result.Overview.Accepted30))
		if result.Overview.AcceptanceRate30 >= 65 && attemptsPerAccepted <= 1.8 {
			behaviors = append(behaviors, ProfileNarrativeItem{
				Title:      "Low revisit signal",
				Detail:     "Recent submissions look like quick conversions; add explicit upsolve/revisit notes so one-pass solves still create learning.",
				Evidence:   fmt.Sprintf("%.1f%% recent acceptance with %.1f submissions per accepted problem.", result.Overview.AcceptanceRate30, attemptsPerAccepted),
				Confidence: 72,
			})
		}
	}

	if totalRatingContestCount(result.RatingAnalysis.ByPlatform) > 0 && result.RatingAnalysis.Change90Days == 0 {
		behaviors = append(behaviors, ProfileNarrativeItem{
			Title:      "Rated contest signal is flat",
			Detail:     "The current rating timeline does not show recent movement, so contest cadence should be tracked separately.",
			Evidence:   fmt.Sprintf("%d synced rating events and %+d rating change over 90 days.", totalRatingContestCount(result.RatingAnalysis.ByPlatform), result.RatingAnalysis.Change90Days),
			Confidence: 68,
		})
	}

	if len(behaviors) == 0 {
		behaviors = append(behaviors, ProfileNarrativeItem{
			Title:      "Behavior signal is still forming",
			Detail:     "Recent synced activity is not enough to confidently separate habits from one-off practice sessions.",
			Evidence:   fmt.Sprintf("%d active days and %d accepted submissions in the last 30 days.", result.Consistency.ActiveDays30, result.Consistency.Accepted30),
			Confidence: 60,
		})
	}

	return ProfileNarrative{
		Strengths:        limitNarrativeItems(strengths, 3),
		Weaknesses:       limitNarrativeItems(weaknesses, 3),
		BehaviorPatterns: limitNarrativeItems(behaviors, 3),
		Source:           "deterministic",
	}
}

func buildFlexCard(result *ProfileAnalysisResponse) FlexCard {
	metrics := buildFlexCardMetrics(result)
	overall := flexOverallScore(metrics)
	primary := primaryFlexPlatform(result)
	title := deterministicFlexTitle(result, metrics)
	trait := deterministicFlexTrait(result, metrics)
	handle := flexCardHandle(primary, result)
	photoURL, photoSource := flexCardPhoto(primary, title, trait, handle)

	return FlexCard{
		Title:           title,
		Trait:           trait,
		Tagline:         deterministicFlexTagline(result, title, trait),
		Handle:          handle,
		PrimaryPlatform: primary.Platform,
		PhotoURL:        photoURL,
		PhotoSource:     photoSource,
		PhotoAlt:        fmt.Sprintf("%s flex card visual", title),
		AccentColor:     flexAccentColor(primary.Platform, title),
		OverallScore:    overall,
		RankLabel:       flexRankLabel(overall),
		Metrics:         metrics,
		Badges:          buildFlexBadges(result),
		SignatureStats:  buildFlexSignatureStats(result, primary),
		Source:          "deterministic",
	}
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

func deterministicFlexTitle(result *ProfileAnalysisResponse, metrics []FlexCardMetric) string {
	topics := topicNames(result.TopicAnalysis.Strong)
	switch {
	case flexMetricScore(metrics, "Consistency") >= 88:
		return "Consistency God"
	case containsAnyTopic(topics, "Math", "Number Theory", "Combinatorics") && flexMetricScore(metrics, "Brains") >= 62:
		return "Math Maestro"
	case containsAnyTopic(topics, "Graphs"):
		return "Graph Guardian"
	case containsAnyTopic(topics, "Dynamic Programming"):
		return "DP Architect"
	case flexMetricScore(metrics, "Speed") >= 82:
		return "Speed Solver"
	case flexMetricScore(metrics, "Power") >= 78:
		return "Hard Mode"
	case result.RatingAnalysis.CurrentRating != nil && *result.RatingAnalysis.CurrentRating >= 1600:
		return "Contest Ace"
	default:
		return "Pattern Builder"
	}
}

func deterministicFlexTrait(result *ProfileAnalysisResponse, metrics []FlexCardMetric) string {
	switch {
	case flexMetricScore(metrics, "Speed") >= 75 && result.Consistency.Score < 60:
		return "Burst Finisher"
	case flexMetricScore(metrics, "Brains") >= 75:
		return "Pattern Brain"
	case flexMetricScore(metrics, "Accuracy") >= 75:
		return "Clean Solver"
	case flexMetricScore(metrics, "Power") >= 75:
		return "Heavy Hitter"
	case result.Consistency.Score >= 75:
		return "Steady Climber"
	default:
		return "Core Builder"
	}
}

func deterministicFlexTagline(result *ProfileAnalysisResponse, title string, trait string) string {
	focus := firstTopic(result.TopicAnalysis.Strong)
	if focus.Topic != "" {
		return fmt.Sprintf("%s with %d solved, %s as a visible strength, and %s as the next flex lever.", title, result.Overview.TotalSolved, focus.Topic, strings.ToLower(result.Consistency.Label))
	}
	return fmt.Sprintf("%s profile with %d solved, %s rating momentum, and %s training rhythm.", trait, result.Overview.TotalSolved, result.RatingAnalysis.Momentum, strings.ToLower(result.Consistency.Label))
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

	seed := flexCardSeed(title + "-" + trait + "-" + handle)
	tag := flexPhotoTag(title, trait)
	return fmt.Sprintf("https://api.dicebear.com/9.x/shapes/svg?seed=%s&backgroundColor=0b1020,111827,1f2937", seed), "generated:" + tag
}

func flexPhotoTag(title string, trait string) string {
	search := strings.ToLower(title + " " + trait)
	switch {
	case strings.Contains(search, "math"):
		return "numbers"
	case strings.Contains(search, "graph"):
		return "network"
	case strings.Contains(search, "speed") || strings.Contains(search, "burst"):
		return "velocity"
	case strings.Contains(search, "hard") || strings.Contains(search, "heavy"):
		return "power"
	default:
		return "patterns"
	}
}

func flexCardSeed(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		default:
			if builder.Len() > 0 && builder.String()[builder.Len()-1] != '-' {
				builder.WriteByte('-')
			}
		}
	}
	seed := strings.Trim(builder.String(), "-")
	if seed == "" {
		return "cp-flex-card"
	}
	return seed
}

func flexAccentColor(platform string, title string) string {
	search := strings.ToLower(title)
	if strings.Contains(search, "math") {
		return "#2fd9f4"
	}
	if strings.Contains(search, "consistency") {
		return "#64f4ac"
	}
	if strings.Contains(search, "hard") {
		return "#ff6b6b"
	}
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

func flexMetricScore(metrics []FlexCardMetric, name string) int {
	for _, metric := range metrics {
		if metric.Name == name {
			return metric.Score
		}
	}
	return 0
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

func optionalRatingText(rating *int) string {
	if rating == nil {
		return "unknown"
	}
	return strconv.Itoa(*rating)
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

func totalRatingContestCount(items []PlatformRatingSignal) int {
	total := 0
	for _, item := range items {
		total += item.ContestCount
	}
	return total
}

func limitNarrativeItems(items []ProfileNarrativeItem, limit int) []ProfileNarrativeItem {
	if len(items) <= limit {
		return items
	}
	return items[:limit]
}

func buildSkillScores(result *ProfileAnalysisResponse) []SkillScore {
	if result.Mode == "leetcode" {
		return []SkillScore{
			{
				Name:   "Question volume",
				Score:  clampInt(int(math.Round((float64(min(result.Overview.TotalSolved, 450))/450.0)*100)), 0, 100),
				Value:  fmt.Sprintf("%d solved", result.Overview.TotalSolved),
				Detail: "LeetCode DSA confidence weights solved volume heavily.",
			},
			{
				Name:   "Pattern coverage",
				Score:  clampInt(int(math.Round(result.Benchmark.CoreCoverage)), 0, 100),
				Value:  fmt.Sprintf("%.0f%%", result.Benchmark.CoreCoverage),
				Detail: "Coverage across standard DSA pattern families.",
			},
			{
				Name:   "Medium-hard conversion",
				Score:  clampInt(int(math.Round(result.PlatformBreakdownMediumHardShare())), 0, 100),
				Value:  fmt.Sprintf("%.1f%%", result.PlatformBreakdownMediumHardShare()),
				Detail: "Share of solved problems above easy level.",
			},
			{
				Name:   "Consistency",
				Score:  result.Consistency.Score,
				Value:  fmt.Sprintf("%d active days", result.Consistency.ActiveDays30),
				Detail: "Recent DSA practice rhythm.",
			},
			{
				Name:   "Solve speed",
				Score:  result.Velocity.Score,
				Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
				Detail: "Accepted problems per active day.",
			},
		}
	}

	if result.Mode == "codeforces" {
		return []SkillScore{
			{
				Name:   "Rating pressure",
				Score:  clampInt(int(math.Round(ratingPowerScore(result.RatingAnalysis.CurrentRating))), 0, 100),
				Value:  optionalRatingText(result.RatingAnalysis.CurrentRating),
				Detail: "Current Codeforces rating strength.",
			},
			{
				Name:   "Contest speed",
				Score:  result.Velocity.Score,
				Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
				Detail: "Accepted Codeforces problems per active day.",
			},
			{
				Name:   "Accuracy",
				Score:  clampInt(int(math.Round(result.Overview.AcceptanceRate30)), 0, 100),
				Value:  fmt.Sprintf("%.1f%%", result.Overview.AcceptanceRate30),
				Detail: "Recent accepted share under CP-style submissions.",
			},
			{
				Name:   "CP tag pressure",
				Score:  clampInt((len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak))*16-len(result.TopicAnalysis.Gaps)*4, 0, 100),
				Value:  fmt.Sprintf("%d signals", len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak)),
				Detail: "Implementation, math, greedy, constructive, binary search, and related contest tags.",
			},
		}
	}

	return []SkillScore{
		{
			Name:   "Consistency",
			Score:  result.Consistency.Score,
			Value:  fmt.Sprintf("%d active days", result.Consistency.ActiveDays30),
			Detail: "Cross-platform practice rhythm.",
		},
		{
			Name:   "Velocity",
			Score:  result.Velocity.Score,
			Value:  fmt.Sprintf("%.1f AC/day", result.Velocity.AcceptedPerActiveDay30),
			Detail: "Accepted submissions per active day.",
		},
		{
			Name:   "Topic coverage",
			Score:  clampInt((len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak))*12, 0, 100),
			Value:  fmt.Sprintf("%d signals", len(result.TopicAnalysis.Strong)+len(result.TopicAnalysis.Weak)),
			Detail: "Number of meaningful topic signals found.",
		},
		{
			Name:   "Growth",
			Score:  result.Growth.Score,
			Value:  result.Growth.Label,
			Detail: "Rating and activity trend combined.",
		},
	}
}

func buildRecommendations(result *ProfileAnalysisResponse) []AnalysisRecommendation {
	recommendations := []AnalysisRecommendation{}
	focus := firstTopic(result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak)
	if focus.Topic != "" {
		problemType := "problems"
		if result.Mode == "leetcode" {
			problemType = "DSA problems"
		}
		if result.Mode == "codeforces" {
			problemType = "contest-style problems"
		}
		recommendations = append(recommendations, AnalysisRecommendation{
			ID:       "topic-focus",
			Priority: "high",
			Title:    "Focus the next practice block on " + focus.Topic,
			Reason:   focus.Reason,
			Actions: []string{
				"Pick 2 " + problemType + " in " + result.DifficultyAnalysis.RecommendedBand + " that explicitly use " + focus.Topic + ".",
				"After each solve, write the missed pattern in one sentence.",
			},
			Confidence: max(65, focus.Score),
		})
	}

	if result.Consistency.Score < 70 {
		recommendations = append(recommendations, AnalysisRecommendation{
			ID:       "consistency",
			Priority: "medium",
			Title:    "Stabilize weekly practice rhythm",
			Reason:   result.Consistency.Reason,
			Actions: []string{
				"Target 4 active days this week instead of one long session.",
				"Keep one warmup problem below the recommended band before the stretch problem.",
			},
			Confidence: 80,
		})
	}

	if result.Mode == "codeforces" && result.Growth.CurrentRating != nil {
		recommendations = append(recommendations, AnalysisRecommendation{
			ID:       "rating-growth",
			Priority: "medium",
			Title:    "Protect rating growth with targeted upsolving",
			Reason:   result.Growth.Reason,
			Actions: []string{
				"After every contest, upsolve the first unsolved problem within 200 rating points of your current rating.",
				"Track whether failed problems are implementation misses, topic gaps, or speed misses.",
			},
			Confidence: 78,
		})
	}

	if result.Mode == "leetcode" {
		recommendations = append(recommendations, AnalysisRecommendation{
			ID:       "dsa-breadth",
			Priority: "medium",
			Title:    "Balance DSA breadth before hard-only grinding",
			Reason:   "LeetCode improvement usually depends on covering recurring DSA patterns, not only increasing difficulty.",
			Actions: []string{
				"Keep a weekly rotation across arrays/strings, trees/graphs, dynamic programming, and binary search.",
				"Mark each solved problem by pattern so repeated misses become visible.",
			},
			Confidence: 76,
		})
	}

	recommendations = append(recommendations, AnalysisRecommendation{
		ID:       "difficulty-band",
		Priority: "medium",
		Title:    "Train around " + result.DifficultyAnalysis.RecommendedBand,
		Reason:   result.DifficultyAnalysis.Reason,
		Actions: []string{
			"Solve one comfortable problem first, then one problem in the target band.",
			"Do not count random much-harder problems as productive volume unless they produce a reusable pattern.",
		},
		Confidence: 75,
	})

	return recommendations
}

func buildAIInsights(result *ProfileAnalysisResponse) []AIInsight {
	focus := firstTopic(result.TopicAnalysis.Gaps, result.TopicAnalysis.Weak)
	focusText := "No major topic gap is visible yet. Sync more data before making aggressive changes."
	evidence := "No synced weak-topic signal found."
	if focus.Topic != "" {
		focusText = fmt.Sprintf("The next coaching priority should be %s because the solved evidence is weaker than the user's stronger topics.", focus.Topic)
		evidence = focus.Reason
	}
	if result.Mode == "leetcode" && focus.Topic != "" {
		focusText = fmt.Sprintf("For LeetCode, the DSA priority is %s because interview-style readiness depends on repeated pattern coverage.", focus.Topic)
	}
	if result.Mode == "codeforces" && focus.Topic != "" {
		focusText = fmt.Sprintf("For Codeforces, the CP priority is %s because contest performance depends on fast recognition plus implementation under time pressure.", focus.Topic)
	}

	return []AIInsight{
		{
			Title:      "Training diagnosis",
			Insight:    focusText,
			Evidence:   evidence,
			Confidence: 78,
		},
		{
			Title:      "Speed and rhythm",
			Insight:    fmt.Sprintf("The user is in the '%s' velocity band. Keep the schedule measurable before increasing difficulty.", result.Velocity.Label),
			Evidence:   result.Velocity.Reason,
			Confidence: 82,
		},
		{
			Title:      "Difficulty control",
			Insight:    "The recommended band should be used as a controlled stretch target, not as a hard lower bound.",
			Evidence:   result.DifficultyAnalysis.Reason,
			Confidence: 74,
		},
	}
}

func buildPlatformRatingSignals(events []analysisRatingEvent, now time.Time) map[string]PlatformRatingSignal {
	grouped := map[string][]analysisRatingEvent{}
	for _, event := range events {
		grouped[event.Platform] = append(grouped[event.Platform], event)
	}

	result := map[string]PlatformRatingSignal{}
	cutoff := now.AddDate(0, 0, -90)
	for platform, platformEvents := range grouped {
		sort.Slice(platformEvents, func(i, j int) bool {
			return platformEvents[i].RatedAt.Before(platformEvents[j].RatedAt)
		})
		if len(platformEvents) == 0 {
			continue
		}

		current := platformEvents[len(platformEvents)-1].NewRating
		maxRating := current
		var first90 *int
		var last90 *int
		for _, event := range platformEvents {
			maxRating = max(maxRating, event.NewRating)
			if !event.RatedAt.Before(cutoff) {
				if first90 == nil {
					value := event.NewRating
					first90 = &value
				}
				value := event.NewRating
				last90 = &value
			}
		}
		change90 := 0
		if first90 != nil && last90 != nil {
			change90 = *last90 - *first90
		}

		result[platform] = PlatformRatingSignal{
			Platform:      platform,
			CurrentRating: &current,
			MaxRating:     &maxRating,
			Change90Days:  change90,
			ContestCount:  len(platformEvents),
		}
	}

	return result
}

func topTopicScores(topics []analysisTopicStat, limit int) []TopicScore {
	copyTopics := append([]analysisTopicStat(nil), topics...)
	sort.Slice(copyTopics, func(i, j int) bool {
		if copyTopics[i].Solved == copyTopics[j].Solved {
			return copyTopics[i].Name < copyTopics[j].Name
		}
		return copyTopics[i].Solved > copyTopics[j].Solved
	})
	result := make([]TopicScore, 0, min(limit, len(copyTopics)))
	for _, topic := range copyTopics[:min(limit, len(copyTopics))] {
		result = append(result, TopicScore{Name: canonicalTopicName(topic.Name), Solved: topic.Solved})
	}
	return result
}

func expectedTopicsForMode(mode string, rows []platformAnalysisData) []topicExpectation {
	switch mode {
	case "codeforces":
		if !hasActivePlatform(rows, "codeforces") {
			return []topicExpectation{}
		}
		return codeforcesTopicExpectations(platformRating(rows, "codeforces"), platformSolved(rows, "codeforces"))
	case "leetcode":
		if !hasActivePlatform(rows, "leetcode") {
			return []topicExpectation{}
		}
		return leetcodeTopicExpectations(platformSolved(rows, "leetcode"))
	default:
		groups := [][]topicExpectation{}
		if hasActivePlatform(rows, "codeforces") {
			groups = append(groups, codeforcesTopicExpectations(platformRating(rows, "codeforces"), platformSolved(rows, "codeforces")))
		}
		if hasActivePlatform(rows, "leetcode") {
			groups = append(groups, leetcodeTopicExpectations(platformSolved(rows, "leetcode")))
		}
		return mergeTopicExpectations(groups...)
	}
}

func codeforcesTopicExpectations(rating int, totalSolved int) []topicExpectation {
	if rating <= 0 {
		rating = inferredCodeforcesRating(totalSolved)
	}

	switch {
	case rating < 1200:
		return []topicExpectation{
			{name: "Implementation", expected: 18},
			{name: "Greedy", expected: 14},
			{name: "Math", expected: 10},
			{name: "Binary Search", expected: 5},
			{name: "Data Structures", expected: 5},
			{name: "Dynamic Programming", expected: 4},
			{name: "Graphs", expected: 3},
		}
	case rating < 1400:
		return []topicExpectation{
			{name: "Implementation", expected: 35},
			{name: "Greedy", expected: 28},
			{name: "Math", expected: 22},
			{name: "Binary Search", expected: 12},
			{name: "Data Structures", expected: 12},
			{name: "Dynamic Programming", expected: 10},
			{name: "Graphs", expected: 8},
			{name: "Trees", expected: 5},
		}
	case rating < 1600:
		return []topicExpectation{
			{name: "Implementation", expected: 55},
			{name: "Greedy", expected: 45},
			{name: "Math", expected: 35},
			{name: "Binary Search", expected: 24},
			{name: "Data Structures", expected: 22},
			{name: "Dynamic Programming", expected: 20},
			{name: "Graphs", expected: 16},
			{name: "Trees", expected: 10},
			{name: "Constructive Algorithms", expected: 14},
		}
	case rating < 1800:
		return []topicExpectation{
			{name: "Implementation", expected: 80},
			{name: "Greedy", expected: 65},
			{name: "Math", expected: 52},
			{name: "Binary Search", expected: 36},
			{name: "Data Structures", expected: 34},
			{name: "Dynamic Programming", expected: 32},
			{name: "Graphs", expected: 28},
			{name: "Trees", expected: 18},
			{name: "Constructive Algorithms", expected: 25},
			{name: "Number Theory", expected: 14},
		}
	default:
		return []topicExpectation{
			{name: "Implementation", expected: 110},
			{name: "Greedy", expected: 90},
			{name: "Math", expected: 75},
			{name: "Binary Search", expected: 55},
			{name: "Data Structures", expected: 55},
			{name: "Dynamic Programming", expected: 50},
			{name: "Graphs", expected: 45},
			{name: "Trees", expected: 32},
			{name: "Constructive Algorithms", expected: 40},
			{name: "Number Theory", expected: 25},
		}
	}
}

func leetcodeTopicExpectations(totalSolved int) []topicExpectation {
	switch {
	case totalSolved < 100:
		return []topicExpectation{
			{name: "Arrays", expected: 15},
			{name: "Strings", expected: 10},
			{name: "Hash Table", expected: 8},
			{name: "Two Pointers", expected: 8},
			{name: "Binary Search", expected: 5},
			{name: "Trees", expected: 4},
			{name: "Dynamic Programming", expected: 3},
			{name: "Graphs", expected: 3},
		}
	case totalSolved < 300:
		return []topicExpectation{
			{name: "Arrays", expected: 45},
			{name: "Strings", expected: 25},
			{name: "Hash Table", expected: 25},
			{name: "Two Pointers", expected: 20},
			{name: "Sliding Window", expected: 15},
			{name: "Binary Search", expected: 18},
			{name: "Trees", expected: 18},
			{name: "Graphs", expected: 14},
			{name: "Dynamic Programming", expected: 18},
			{name: "Heap", expected: 10},
		}
	case totalSolved < 600:
		return []topicExpectation{
			{name: "Arrays", expected: 80},
			{name: "Strings", expected: 45},
			{name: "Hash Table", expected: 45},
			{name: "Two Pointers", expected: 35},
			{name: "Sliding Window", expected: 25},
			{name: "Binary Search", expected: 32},
			{name: "Trees", expected: 35},
			{name: "Graphs", expected: 30},
			{name: "Dynamic Programming", expected: 35},
			{name: "Heap", expected: 22},
		}
	default:
		return []topicExpectation{
			{name: "Arrays", expected: 120},
			{name: "Strings", expected: 70},
			{name: "Hash Table", expected: 70},
			{name: "Two Pointers", expected: 55},
			{name: "Sliding Window", expected: 40},
			{name: "Binary Search", expected: 50},
			{name: "Trees", expected: 55},
			{name: "Graphs", expected: 50},
			{name: "Dynamic Programming", expected: 55},
			{name: "Heap", expected: 35},
		}
	}
}

func mergeTopicExpectations(groups ...[]topicExpectation) []topicExpectation {
	merged := map[string]topicExpectation{}
	order := []string{}
	for _, group := range groups {
		for _, expectation := range group {
			key := strings.ToLower(expectation.name)
			if _, ok := merged[key]; !ok {
				order = append(order, key)
				merged[key] = expectation
				continue
			}
			if expectation.expected > merged[key].expected {
				merged[key] = expectation
			}
		}
	}

	result := make([]topicExpectation, 0, len(order))
	for _, key := range order {
		result = append(result, merged[key])
	}
	return result
}

func expectedTopicSignal(item *topicAggregate, expectation topicExpectation, reason string) TopicSignalDetail {
	solved := 0
	platforms := []string{}
	if item != nil {
		solved = item.solved
		platforms = platformSetToSortedSlice(item.platforms)
	}

	score := 0
	if expectation.expected > 0 {
		score = int(math.Round((float64(solved) / float64(expectation.expected)) * 100))
	}
	return TopicSignalDetail{
		Topic:           expectation.name,
		Score:           clampInt(score, 0, 100),
		Solved:          solved,
		ExpectedSolved:  expectation.expected,
		CoveragePercent: percent(solved, expectation.expected),
		Status:          topicCoverageStatus(percent(solved, expectation.expected)),
		Importance:      topicImportance(expectation.expected),
		Platforms:       platforms,
		Reason:          reason,
	}
}

func platformRating(rows []platformAnalysisData, platform string) int {
	for _, row := range rows {
		if row.Platform != platform || row.Status != "active" {
			continue
		}
		if row.ContestRanking.CurrentRating != nil {
			return *row.ContestRanking.CurrentRating
		}
		if row.ContestRanking.MaxRating != nil {
			return *row.ContestRanking.MaxRating
		}
	}
	return 0
}

func hasActivePlatform(rows []platformAnalysisData, platform string) bool {
	for _, row := range rows {
		if row.Platform == platform && row.Status == "active" {
			return true
		}
	}
	return false
}

func platformSolved(rows []platformAnalysisData, platform string) int {
	total := 0
	for _, row := range rows {
		if row.Platform == platform && row.Status == "active" {
			total += row.TotalSolved
		}
	}
	return total
}

func inferredCodeforcesRating(totalSolved int) int {
	switch {
	case totalSolved >= 500:
		return 1700
	case totalSolved >= 300:
		return 1500
	case totalSolved >= 150:
		return 1300
	case totalSolved >= 50:
		return 1100
	default:
		return 900
	}
}

func addActiveDates(target map[string]struct{}, days []profilesync.DailyActivity) {
	for _, day := range days {
		if day.Submitted <= 0 && day.Accepted <= 0 {
			continue
		}
		if day.Date != "" {
			target[day.Date] = struct{}{}
		}
	}
}

func topicNames(topics []TopicSignalDetail) []string {
	result := make([]string, 0, len(topics))
	for _, topic := range topics {
		result = append(result, topic.Topic)
	}
	return result
}

func firstTopic(groups ...[]TopicSignalDetail) TopicSignalDetail {
	for _, group := range groups {
		if len(group) > 0 {
			return group[0]
		}
	}
	return TopicSignalDetail{}
}

func canonicalTopicName(name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))
	normalized = strings.ReplaceAll(normalized, "_", " ")
	normalized = strings.ReplaceAll(normalized, "-", " ")
	switch normalized {
	case "", "not available":
		return ""
	case "dp", "dynamic programming":
		return "Dynamic Programming"
	case "array", "arrays":
		return "Arrays"
	case "graph", "graphs", "graph theory", "dfs and similar", "shortest paths", "trees":
		if normalized == "trees" {
			return "Trees"
		}
		return "Graphs"
	case "binary search":
		return "Binary Search"
	case "hash table", "hashmap", "hash map":
		return "Hash Table"
	case "heap", "priority queue":
		return "Heap"
	case "sliding window":
		return "Sliding Window"
	case "data structures", "stack", "queue", "linked list":
		return "Data Structures"
	case "number theory":
		return "Number Theory"
	case "math", "combinatorics":
		return "Math"
	case "strings", "string":
		return "Strings"
	case "greedy":
		return "Greedy"
	case "two pointers":
		return "Two Pointers"
	case "constructive algorithms", "constructive":
		return "Constructive Algorithms"
	default:
		return strings.Join(titleWords(strings.Fields(normalized)), " ")
	}
}

func titleWords(words []string) []string {
	for index, word := range words {
		if word == "" {
			continue
		}
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	return words
}

func platformSetToSortedSlice(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func percent(numerator int, denominator int) float64 {
	if denominator <= 0 {
		return 0
	}
	return math.Round((float64(numerator)/float64(denominator))*1000) / 10
}

func ratio(numerator int, denominator int) float64 {
	if denominator <= 0 {
		return 0
	}
	return math.Round((float64(numerator)/float64(denominator))*10) / 10
}

func minFloat(left float64, right float64) float64 {
	if left < right {
		return left
	}
	return right
}

func maxFloat(left float64, right float64) float64 {
	if left > right {
		return left
	}
	return right
}

func formatOptionalTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
}

func firstIntPointer(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func higherPointer(left *int, right *int) *int {
	if right == nil {
		return left
	}
	if left == nil || *right > *left {
		return right
	}
	return left
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func clampInt(value int, minimum int, maximum int) int {
	return min(max(value, minimum), maximum)
}

func ratingMomentum(change int) string {
	switch {
	case change >= 80:
		return "strong upward"
	case change >= 30:
		return "upward"
	case change <= -80:
		return "sharp decline"
	case change <= -30:
		return "declining"
	default:
		return "stable"
	}
}

func lowerConfidence(current string, next string) string {
	rank := map[string]int{"high": 3, "medium": 2, "low": 1}
	if rank[next] == 0 {
		return current
	}
	if rank[current] == 0 || rank[next] < rank[current] {
		return next
	}
	return current
}

func platformDisplayName(platform string) string {
	switch platform {
	case "codeforces":
		return "Codeforces"
	case "leetcode":
		return "LeetCode"
	case "codechef":
		return "CodeChef"
	default:
		return platform
	}
}
