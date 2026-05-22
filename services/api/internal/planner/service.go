package planner

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
)

type Analyzer interface {
	GetProfileAnalysis(ctx context.Context, userID string, mode string) (*analysis.ProfileAnalysisResponse, error)
}

type PracticeRepository interface {
	LoadPlanSnapshot(ctx context.Context, userID string, planDate string) (*Plan, error)
	LoadPlanSnapshotsBefore(ctx context.Context, userID string, beforeDate string, limit int) ([]*Plan, error)
	StorePlanSnapshot(ctx context.Context, userID string, plan *Plan) error
	LoadPracticeContext(ctx context.Context, userID string, limit int) (PracticeContext, error)
	LoadStoredProblemCandidates(ctx context.Context, userID string, topics []string, low int, high int, limit int) ([]problemCandidate, error)
	LoadCompletions(ctx context.Context, userID string, planDate string) (map[string]*time.Time, error)
	SetCompletion(ctx context.Context, userID string, planDate string, itemID string, completed bool) (*time.Time, error)
}

type Plan struct {
	GeneratedAt    string                `json:"generatedAt"`
	Date           string                `json:"date"`
	FocusTopic     string                `json:"focusTopic"`
	FocusSummary   string                `json:"focusSummary"`
	MicroLesson    TopicMicroLesson      `json:"microLesson"`
	Reason         string                `json:"reason"`
	KeyPoints      []string              `json:"keyPoints"`
	DifficultyBand string                `json:"difficultyBand"`
	DataConfidence string                `json:"dataConfidence"`
	RecentVariety  RecentVarietySignal   `json:"recentVariety"`
	SelectionLogic []string              `json:"selectionLogic"`
	Items          []PlanItem            `json:"items"`
	Videos         []VideoRecommendation `json:"videos"`
	CoachNotes     []string              `json:"coachNotes"`
}

type PlanItem struct {
	ID               string  `json:"id"`
	Title            string  `json:"title"`
	Platform         string  `json:"platform"`
	Topic            string  `json:"topic"`
	Difficulty       string  `json:"difficulty"`
	Rating           *int    `json:"rating"`
	URL              string  `json:"url"`
	Stage            string  `json:"stage"`
	Teaches          string  `json:"teaches"`
	Reason           string  `json:"reason"`
	EstimatedMinutes int     `json:"estimatedMinutes"`
	CompletedAt      *string `json:"completedAt"`
}

type VideoRecommendation struct {
	Title   string `json:"title"`
	Channel string `json:"channel"`
	URL     string `json:"url"`
	Reason  string `json:"reason"`
}

type TopicMicroLesson struct {
	CoreIdea    string   `json:"coreIdea"`
	WhenToUse   string   `json:"whenToUse"`
	CommonTrap  string   `json:"commonTrap"`
	MiniExample string   `json:"miniExample"`
	Checklist   []string `json:"checklist"`
}

type TopicRecommendation struct {
	GeneratedAt    string              `json:"generatedAt"`
	Date           string              `json:"date"`
	FocusTopic     string              `json:"focusTopic"`
	FocusSummary   string              `json:"focusSummary"`
	MicroLesson    TopicMicroLesson    `json:"microLesson"`
	Reason         string              `json:"reason"`
	KeyPoints      []string            `json:"keyPoints"`
	DifficultyBand string              `json:"difficultyBand"`
	DataConfidence string              `json:"dataConfidence"`
	RecentVariety  RecentVarietySignal `json:"recentVariety"`
	CoachNotes     []string            `json:"coachNotes"`
	SelectionLogic []string            `json:"selectionLogic"`
}

type QuestionsRecommendation struct {
	GeneratedAt    string              `json:"generatedAt"`
	Date           string              `json:"date"`
	FocusTopic     string              `json:"focusTopic"`
	DifficultyBand string              `json:"difficultyBand"`
	RecentVariety  RecentVarietySignal `json:"recentVariety"`
	SelectionLogic []string            `json:"selectionLogic"`
	Items          []PlanItem          `json:"items"`
}

type VideosRecommendation struct {
	GeneratedAt string                `json:"generatedAt"`
	Date        string                `json:"date"`
	FocusTopic  string                `json:"focusTopic"`
	Videos      []VideoRecommendation `json:"videos"`
}

type CompletionUpdate struct {
	ItemID      string  `json:"itemId"`
	Completed   bool    `json:"completed"`
	CompletedAt *string `json:"completedAt"`
}

type HistoryResponse struct {
	Days []HistoryDay `json:"days"`
}

type HistoryDay struct {
	Date           string        `json:"date"`
	FocusTopic     string        `json:"focusTopic"`
	CompletedCount int           `json:"completedCount"`
	TotalCount     int           `json:"totalCount"`
	Items          []HistoryItem `json:"items"`
}

type HistoryItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Platform    string  `json:"platform"`
	Topic       string  `json:"topic"`
	Stage       string  `json:"stage"`
	URL         string  `json:"url"`
	Completed   bool    `json:"completed"`
	CompletedAt *string `json:"completedAt"`
}

type RecentVarietySignal struct {
	WindowSize    int              `json:"windowSize"`
	AvoidedTopics []string         `json:"avoidedTopics"`
	TopicMix      []TopicFrequency `json:"topicMix"`
	Summary       string           `json:"summary"`
}

type TopicFrequency struct {
	Topic string `json:"topic"`
	Count int    `json:"count"`
}

type Service struct {
	analyzer   Analyzer
	repository PracticeRepository
	now        func() time.Time
	cacheMu    sync.Mutex
	cache      map[string]cachedPlan
}

type cachedPlan struct {
	expiresAt time.Time
	plan      *Plan
}

func NewService(analyzer Analyzer, repositories ...PracticeRepository) *Service {
	var repository PracticeRepository
	if len(repositories) > 0 {
		repository = repositories[0]
	}
	return &Service{
		analyzer:   analyzer,
		repository: repository,
		now:        time.Now,
		cache:      map[string]cachedPlan{},
	}
}

func (s *Service) Today(ctx context.Context, userID string) (*Plan, error) {
	return s.currentPlan(ctx, userID)
}

func (s *Service) Topic(ctx context.Context, userID string) (*TopicRecommendation, error) {
	plan, err := s.currentPlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &TopicRecommendation{
		GeneratedAt:    plan.GeneratedAt,
		Date:           plan.Date,
		FocusTopic:     plan.FocusTopic,
		FocusSummary:   plan.FocusSummary,
		MicroLesson:    plan.MicroLesson,
		Reason:         plan.Reason,
		KeyPoints:      plan.KeyPoints,
		DifficultyBand: plan.DifficultyBand,
		DataConfidence: plan.DataConfidence,
		RecentVariety:  plan.RecentVariety,
		CoachNotes:     plan.CoachNotes,
		SelectionLogic: plan.SelectionLogic,
	}, nil
}

func (s *Service) Questions(ctx context.Context, userID string) (*QuestionsRecommendation, error) {
	plan, err := s.currentPlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &QuestionsRecommendation{
		GeneratedAt:    plan.GeneratedAt,
		Date:           plan.Date,
		FocusTopic:     plan.FocusTopic,
		DifficultyBand: plan.DifficultyBand,
		RecentVariety:  plan.RecentVariety,
		SelectionLogic: plan.SelectionLogic,
		Items:          plan.Items,
	}, nil
}

func (s *Service) Videos(ctx context.Context, userID string) (*VideosRecommendation, error) {
	plan, err := s.currentPlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &VideosRecommendation{
		GeneratedAt: plan.GeneratedAt,
		Date:        plan.Date,
		FocusTopic:  plan.FocusTopic,
		Videos:      plan.Videos,
	}, nil
}

func (s *Service) History(ctx context.Context, userID string, days int) (*HistoryResponse, error) {
	if days <= 0 || days > 30 {
		days = 7
	}
	if s == nil || s.repository == nil {
		return &HistoryResponse{Days: []HistoryDay{}}, nil
	}

	today := s.currentTime().Format("2006-01-02")
	plans, err := s.repository.LoadPlanSnapshotsBefore(ctx, userID, today, days)
	if err != nil {
		return nil, err
	}

	history := make([]HistoryDay, 0, len(plans))
	for _, plan := range plans {
		if plan == nil {
			continue
		}
		completions, err := s.repository.LoadCompletions(ctx, userID, plan.Date)
		if err != nil {
			return nil, fmt.Errorf("load study plan history completions: %w", err)
		}
		applyCompletions(plan, completions)
		history = append(history, historyDayFromPlan(plan))
	}

	return &HistoryResponse{Days: history}, nil
}

func (s *Service) SetCompletion(ctx context.Context, userID string, itemID string, completed bool) (*CompletionUpdate, error) {
	if s == nil || s.repository == nil {
		return &CompletionUpdate{ItemID: itemID, Completed: completed}, nil
	}

	now := s.currentTime()
	planDate := now.Format("2006-01-02")
	completedAt, err := s.repository.SetCompletion(ctx, userID, planDate, itemID, completed)
	if err != nil {
		return nil, err
	}
	s.invalidateCachedPlan(userID, now)

	var formatted *string
	if completedAt != nil {
		value := completedAt.UTC().Format(time.RFC3339)
		formatted = &value
	}
	return &CompletionUpdate{ItemID: itemID, Completed: completedAt != nil, CompletedAt: formatted}, nil
}

func (s *Service) currentPlan(ctx context.Context, userID string) (*Plan, error) {
	if s == nil || s.analyzer == nil {
		return emptyPlan(s.currentTime(), "Connect and sync a profile to generate a study plan."), nil
	}

	now := s.currentTime()
	if cached := s.cachedPlan(userID, now); cached != nil {
		return cached, nil
	}

	if s.repository != nil {
		snapshot, err := s.repository.LoadPlanSnapshot(ctx, userID, now.Format("2006-01-02"))
		if err != nil {
			return nil, fmt.Errorf("load study plan snapshot: %w", err)
		}
		if snapshot != nil {
			completions, err := s.repository.LoadCompletions(ctx, userID, snapshot.Date)
			if err != nil {
				return nil, fmt.Errorf("load study plan completions: %w", err)
			}
			applyCompletions(snapshot, completions)
			s.storeCachedPlan(userID, now, snapshot)
			return snapshot, nil
		}
	}

	result, err := s.analyzer.GetProfileAnalysis(ctx, userID, "all")
	if err != nil {
		return nil, fmt.Errorf("load analysis for study plan: %w", err)
	}

	practice := PracticeContext{
		SolvedKeys: map[string]struct{}{},
		SolvedURLs: map[string]struct{}{},
	}
	if s.repository != nil {
		loadedPractice, err := s.repository.LoadPracticeContext(ctx, userID, 10)
		if err != nil {
			return nil, fmt.Errorf("load practice context for study plan: %w", err)
		}
		practice = loadedPractice
	}

	focus := chooseFocusTopic(result)
	bandLow, bandHigh := parseRatingBand(result.DifficultyAnalysis.RecommendedBand)
	storedCandidates := []problemCandidate{}
	if s.repository != nil {
		storedCandidates, err = s.repository.LoadStoredProblemCandidates(ctx, userID, candidateTopics(focus.signal.Topic), bandLow, bandHigh, 60)
		if err != nil {
			return nil, fmt.Errorf("load stored candidates for study plan: %w", err)
		}
	}

	plan := buildPlanWithPractice(result, userID, now, practice, storedCandidates)
	if s.repository != nil {
		if err := s.repository.StorePlanSnapshot(ctx, userID, plan); err != nil {
			return nil, fmt.Errorf("store study plan snapshot: %w", err)
		}
		completions, err := s.repository.LoadCompletions(ctx, userID, plan.Date)
		if err != nil {
			return nil, fmt.Errorf("load study plan completions: %w", err)
		}
		applyCompletions(plan, completions)
	}
	s.storeCachedPlan(userID, now, plan)
	return plan, nil
}

func (s *Service) currentTime() time.Time {
	if s == nil || s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func (s *Service) cachedPlan(userID string, now time.Time) *Plan {
	if s == nil {
		return nil
	}
	key := planCacheKey(userID, now)
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	cached, ok := s.cache[key]
	if !ok || now.After(cached.expiresAt) {
		delete(s.cache, key)
		return nil
	}
	return cached.plan
}

func (s *Service) storeCachedPlan(userID string, now time.Time, plan *Plan) {
	if s == nil || plan == nil {
		return
	}
	key := planCacheKey(userID, now)
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.cache[key] = cachedPlan{expiresAt: now.Add(15 * time.Minute), plan: plan}
}

func (s *Service) invalidateCachedPlan(userID string, now time.Time) {
	if s == nil {
		return
	}
	key := planCacheKey(userID, now)
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	delete(s.cache, key)
}

func planCacheKey(userID string, now time.Time) string {
	return userID + ":" + now.Format("2006-01-02")
}

func historyDayFromPlan(plan *Plan) HistoryDay {
	day := HistoryDay{
		Date:       plan.Date,
		FocusTopic: plan.FocusTopic,
		TotalCount: len(plan.Items),
		Items:      make([]HistoryItem, 0, len(plan.Items)),
	}
	for _, item := range plan.Items {
		completed := item.CompletedAt != nil
		if completed {
			day.CompletedCount++
		}
		day.Items = append(day.Items, HistoryItem{
			ID:          item.ID,
			Title:       item.Title,
			Platform:    item.Platform,
			Topic:       item.Topic,
			Stage:       item.Stage,
			URL:         item.URL,
			Completed:   completed,
			CompletedAt: item.CompletedAt,
		})
	}
	return day
}

type topicFocus struct {
	signal analysis.TopicSignalDetail
	source string
}

type problemCandidate struct {
	title      string
	platform   string
	externalID string
	topic      string
	difficulty string
	rating     int
	url        string
	teaches    string
	source     string
}

type planStage struct {
	name        string
	targetDelta int
	fallback    string
	minutes     int
}

var dailyPlanStages = []planStage{
	{name: "Warm-up", targetDelta: -200, fallback: "Easy", minutes: 20},
	{name: "Core", targetDelta: 0, fallback: "Medium", minutes: 35},
	{name: "Stretch", targetDelta: 200, fallback: "Hard", minutes: 50},
}

func buildPlan(result *analysis.ProfileAnalysisResponse, userID string, now time.Time) *Plan {
	return buildPlanWithPractice(result, userID, now, PracticeContext{
		SolvedKeys: map[string]struct{}{},
		SolvedURLs: map[string]struct{}{},
	}, nil)
}

func buildPlanWithPractice(result *analysis.ProfileAnalysisResponse, userID string, now time.Time, practice PracticeContext, storedCandidates []problemCandidate) *Plan {
	if result == nil || len(result.Coverage.IncludedPlatforms) == 0 {
		return emptyPlan(now, "Connect and sync Codeforces or LeetCode before opening the daily plan.")
	}

	focus := chooseFocusTopic(result)
	bandLow, bandHigh := parseRatingBand(result.DifficultyAnalysis.RecommendedBand)
	platforms := includedPlatformSet(result.Coverage.IncludedPlatforms)
	recentVariety := buildRecentVarietySignal(practice)
	items := selectProblems(focus, result, platforms, bandLow, bandHigh, now, userID, practice, storedCandidates)
	videos := topicVideos(focus.signal.Topic)

	return &Plan{
		GeneratedAt:    now.Format(time.RFC3339),
		Date:           now.Format("2006-01-02"),
		FocusTopic:     focus.signal.Topic,
		FocusSummary:   focusSummary(focus.signal.Topic, result.Mode),
		MicroLesson:    topicMicroLesson(focus.signal.Topic, result.Mode),
		Reason:         focusReason(focus),
		KeyPoints:      focusKeyPoints(focus.signal.Topic),
		DifficultyBand: result.DifficultyAnalysis.RecommendedBand,
		DataConfidence: result.Coverage.DataConfidence,
		RecentVariety:  recentVariety,
		SelectionLogic: selectionLogic(result, focus, bandLow, bandHigh, practice),
		Items:          items,
		Videos:         videos,
		CoachNotes:     coachNotes(result),
	}
}

func emptyPlan(now time.Time, reason string) *Plan {
	return &Plan{
		GeneratedAt:    now.Format(time.RFC3339),
		Date:           now.Format("2006-01-02"),
		FocusTopic:     "Pending sync",
		FocusSummary:   "The planner needs synced submissions, topic counts, and rating signals before it can pick useful practice.",
		MicroLesson:    TopicMicroLesson{Checklist: []string{}},
		Reason:         reason,
		KeyPoints:      []string{},
		DifficultyBand: "pending",
		DataConfidence: "low",
		RecentVariety:  RecentVarietySignal{WindowSize: 0, AvoidedTopics: []string{}, TopicMix: []TopicFrequency{}, Summary: "No recent solved history is available yet."},
		SelectionLogic: []string{
			"Connect and sync at least one supported profile.",
			"The first generated plan will use weak-topic coverage, recommended rating band, and recent practice quality.",
		},
		Items:      []PlanItem{},
		Videos:     []VideoRecommendation{},
		CoachNotes: []string{},
	}
}

func chooseFocusTopic(result *analysis.ProfileAnalysisResponse) topicFocus {
	if result == nil {
		return topicFocus{signal: analysis.TopicSignalDetail{Topic: "Pending sync"}, source: "fallback"}
	}

	for _, item := range result.TopicAnalysis.Weak {
		if strings.TrimSpace(item.Topic) != "" && item.Importance != "low" {
			return topicFocus{signal: item, source: "weak topic"}
		}
	}
	for _, item := range result.TopicAnalysis.Gaps {
		if strings.TrimSpace(item.Topic) != "" && item.Importance != "low" {
			return topicFocus{signal: item, source: "core gap"}
		}
	}
	for _, item := range result.TopicAnalysis.Weak {
		if strings.TrimSpace(item.Topic) != "" {
			return topicFocus{signal: item, source: "weak topic"}
		}
	}
	for _, item := range result.TopicAnalysis.Gaps {
		if strings.TrimSpace(item.Topic) != "" {
			return topicFocus{signal: item, source: "core gap"}
		}
	}
	for _, item := range result.TopicAnalysis.Strong {
		if strings.TrimSpace(item.Topic) != "" {
			return topicFocus{signal: item, source: "maintenance topic"}
		}
	}

	return topicFocus{
		signal: analysis.TopicSignalDetail{
			Topic:           "Binary Search",
			ExpectedSolved:  12,
			CoveragePercent: 0,
			Status:          "fallback",
			Reason:          "No specific weak topic was available, so the planner picked a broadly useful CP/DSA topic.",
		},
		source: "fallback",
	}
}

func focusReason(focus topicFocus) string {
	if focus.signal.Reason != "" {
		return fmt.Sprintf("Selected from %s evidence: %s", focus.source, focus.signal.Reason)
	}
	return fmt.Sprintf("Selected from %s evidence in the latest analysis.", focus.source)
}

func selectionLogic(result *analysis.ProfileAnalysisResponse, focus topicFocus, low int, high int, practice PracticeContext) []string {
	band := result.DifficultyAnalysis.RecommendedBand
	if low > 0 && high > 0 {
		band = fmt.Sprintf("%d-%d", low, high)
	}
	if low > 0 && high == 0 {
		band = fmt.Sprintf("%d+", low)
	}

	logic := []string{
		fmt.Sprintf("Focus topic comes from %s signals, not raw lowest solved tags.", focus.source),
		fmt.Sprintf("Target difficulty uses the user's recommended band: %s.", band),
		"Questions are ordered as warm-up, core, and stretch so the session ramps without a cold hard start.",
		"Already solved problems are filtered using submissions joined with the stored problems table.",
		"Stored unsolved problems are preferred first; curated links are used only when the local problem table cannot fill the plan.",
	}
	if len(practice.RecentSolved) > 0 {
		logic = append(logic, "The last 5-10 accepted problems are used as a variety guard so today's plan does not repeat the same topic type too heavily.")
	}
	if len(result.AIInsights) > 0 || len(result.Recommendations) > 0 {
		logic = append(logic, "AI coach output is used as supporting context, while final problem links remain deterministic and curated.")
	}
	return logic
}

func selectProblems(focus topicFocus, result *analysis.ProfileAnalysisResponse, platforms map[string]struct{}, low int, high int, now time.Time, userID string, practice PracticeContext, storedCandidates []problemCandidate) []PlanItem {
	if low == 0 {
		low = 1200
	}
	if high == 0 {
		high = low + 200
	}

	topics := candidateTopics(focus.signal.Topic)
	candidates := mergeCandidates(storedCandidates, candidatesForTopics(topics))
	if len(candidates) == 0 {
		candidates = candidatesForTopics([]string{"Binary Search", "Dynamic Programming", "Graphs"})
	}

	used := map[string]struct{}{}
	usedTopics := map[string]int{}
	items := make([]PlanItem, 0, len(dailyPlanStages))
	seed := dailySeed(now, userID, focus.signal.Topic)
	for index, stage := range dailyPlanStages {
		target := low + ((high - low) / 2) + stage.targetDelta
		pick, ok := chooseCandidate(candidates, platforms, focus, result, target, stage, seed+index, used, usedTopics, practice)
		if !ok {
			continue
		}
		used[pick.url] = struct{}{}
		usedTopics[normalizePracticeTopic(pick.topic)]++
		rating := pick.rating
		items = append(items, PlanItem{
			ID:               fmt.Sprintf("%s-%s-%d", now.Format("20060102"), slugify(pick.title), index+1),
			Title:            pick.title,
			Platform:         pick.platform,
			Topic:            pick.topic,
			Difficulty:       pick.difficulty,
			Rating:           &rating,
			URL:              pick.url,
			Stage:            stage.name,
			Teaches:          pick.teaches,
			Reason:           problemReason(pick, focus, result, stage),
			EstimatedMinutes: stage.minutes,
			CompletedAt:      nil,
		})
	}

	return items
}

func chooseCandidate(candidates []problemCandidate, platforms map[string]struct{}, focus topicFocus, result *analysis.ProfileAnalysisResponse, target int, stage planStage, seed int, used map[string]struct{}, usedTopics map[string]int, practice PracticeContext) (problemCandidate, bool) {
	type scoredCandidate struct {
		item  problemCandidate
		score int
	}

	recentCounts := recentTopicCounts(practice)
	scored := []scoredCandidate{}
	for _, candidate := range candidates {
		if _, exists := used[candidate.url]; exists {
			continue
		}
		if practice.hasSolved(candidate) {
			continue
		}
		if shouldSkipLikelySolvedFallback(candidate, result) {
			continue
		}
		candidateTopic := normalizePracticeTopic(candidate.topic)
		score := int(math.Abs(float64(candidate.rating - target)))
		if _, ok := platforms[candidate.platform]; ok {
			score -= 80
		}
		if strings.EqualFold(candidate.topic, focus.signal.Topic) {
			score -= 70
		}
		if difficultyMatchesStage(candidate, stage) {
			score -= 55
		}
		if candidate.source == "stored-problemset" {
			score -= 35
		}
		score += recentCounts[candidateTopic] * 45
		score += usedTopics[candidateTopic] * 80
		score += stableOffset(seed, candidate.title, 37)
		scored = append(scored, scoredCandidate{item: candidate, score: score})
	}

	if len(scored) == 0 {
		return problemCandidate{}, false
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].item.rating < scored[j].item.rating
		}
		return scored[i].score < scored[j].score
	})

	return scored[0].item, true
}

func difficultyMatchesStage(candidate problemCandidate, stage planStage) bool {
	if candidate.platform == "leetcode" {
		return strings.EqualFold(candidate.difficulty, stage.fallback)
	}
	switch stage.name {
	case "Warm-up":
		return candidate.rating <= 1300
	case "Core":
		return candidate.rating >= 1200 && candidate.rating <= 1700
	case "Stretch":
		return candidate.rating >= 1500
	default:
		return false
	}
}

func problemReason(candidate problemCandidate, focus topicFocus, result *analysis.ProfileAnalysisResponse, stage planStage) string {
	parts := []string{
		fmt.Sprintf("%s step for %s practice.", stage.name, focus.signal.Topic),
	}
	if focus.signal.ExpectedSolved > 0 {
		parts = append(parts, fmt.Sprintf("Current topic coverage is about %s, a %s signal for this level.", analysis.CoverageText(focus.signal.CoveragePercent), analysis.CoverageBand(focus.signal.CoveragePercent)))
	}
	if result != nil && result.DifficultyAnalysis.RecommendedBand != "" {
		parts = append(parts, fmt.Sprintf("It sits near the %s training band.", result.DifficultyAnalysis.RecommendedBand))
	}
	if candidate.platform == "leetcode" {
		parts = append(parts, "LeetCode is used here for pattern clarity.")
	} else if candidate.platform == "codeforces" {
		parts = append(parts, "Codeforces is used here for contest transfer.")
	}
	return strings.Join(parts, " ")
}

func candidateTopics(topic string) []string {
	normalized := strings.ToLower(strings.TrimSpace(topic))
	switch normalized {
	case "dynamic programming", "dp":
		return []string{"Dynamic Programming", "Arrays", "Graphs"}
	case "graphs", "graph":
		return []string{"Graphs", "Trees", "Binary Search"}
	case "trees", "tree":
		return []string{"Trees", "Graphs", "Dynamic Programming"}
	case "binary search":
		return []string{"Binary Search", "Arrays", "Greedy"}
	case "greedy":
		return []string{"Greedy", "Implementation", "Math"}
	case "math", "number theory":
		return []string{"Math", "Number Theory", "Greedy"}
	case "constructive algorithms", "constructive":
		return []string{"Constructive Algorithms", "Greedy", "Implementation"}
	case "data structures":
		return []string{"Data Structures", "Heap", "Hash Table"}
	case "hash table", "hashmap", "hash map":
		return []string{"Hash Table", "Arrays", "Strings"}
	case "two pointers":
		return []string{"Two Pointers", "Arrays", "Strings"}
	case "sliding window":
		return []string{"Sliding Window", "Two Pointers", "Strings"}
	case "heap", "priority queue":
		return []string{"Heap", "Data Structures", "Greedy"}
	case "strings", "string":
		return []string{"Strings", "Hash Table", "Two Pointers"}
	case "arrays", "array":
		return []string{"Arrays", "Two Pointers", "Binary Search"}
	case "implementation":
		return []string{"Implementation", "Arrays", "Strings"}
	default:
		if strings.TrimSpace(topic) == "" {
			return []string{"Binary Search", "Dynamic Programming", "Graphs"}
		}
		return []string{topic, "Binary Search", "Dynamic Programming"}
	}
}

func candidatesForTopics(topics []string) []problemCandidate {
	allowed := map[string]struct{}{}
	for _, topic := range topics {
		allowed[strings.ToLower(topic)] = struct{}{}
	}

	result := []problemCandidate{}
	for _, candidate := range problemBank {
		if _, ok := allowed[strings.ToLower(candidate.topic)]; ok {
			if candidate.source == "" {
				candidate.source = "curated-bank"
			}
			result = append(result, candidate)
		}
	}
	return result
}

func shouldSkipLikelySolvedFallback(candidate problemCandidate, result *analysis.ProfileAnalysisResponse) bool {
	if candidate.source != "curated-bank" || candidate.platform != "leetcode" || result == nil {
		return false
	}
	solved := platformSolvedCount(result, "leetcode")
	if solved < 120 {
		return false
	}
	if candidate.rating <= 1300 {
		return true
	}
	commonMediums := map[string]struct{}{
		"search-in-rotated-sorted-array":                 {},
		"koko-eating-bananas":                            {},
		"house-robber":                                   {},
		"coin-change":                                    {},
		"number-of-islands":                              {},
		"clone-graph":                                    {},
		"course-schedule":                                {},
		"validate-binary-search-tree":                    {},
		"binary-tree-level-order-traversal":              {},
		"lowest-common-ancestor-of-a-binary-tree":        {},
		"group-anagrams":                                 {},
		"subarray-sum-equals-k":                          {},
		"product-of-array-except-self":                   {},
		"container-with-most-water":                      {},
		"3sum":                                           {},
		"longest-substring-without-repeating-characters": {},
		"kth-largest-element-in-an-array":                {},
		"top-k-frequent-elements":                        {},
		"jump-game":                                      {},
		"gas-station":                                    {},
	}
	_, ok := commonMediums[externalIDFromURL(candidate.platform, candidate.url)]
	return ok && solved >= 250
}

func platformSolvedCount(result *analysis.ProfileAnalysisResponse, platform string) int {
	for _, item := range result.PlatformBreakdown {
		if item.Platform == platform && item.Status == "active" {
			return item.TotalSolved
		}
	}
	return 0
}

func mergeCandidates(groups ...[]problemCandidate) []problemCandidate {
	result := []problemCandidate{}
	seen := map[string]struct{}{}
	for _, group := range groups {
		for _, candidate := range group {
			key := candidate.key()
			if key == "" {
				key = normalizeURL(candidate.url)
			}
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, candidate)
		}
	}
	return result
}

func (candidate problemCandidate) key() string {
	externalID := candidate.externalID
	if strings.TrimSpace(externalID) == "" {
		externalID = externalIDFromURL(candidate.platform, candidate.url)
	}
	return problemKey(candidate.platform, externalID)
}

func (practice PracticeContext) hasSolved(candidate problemCandidate) bool {
	if key := candidate.key(); key != "" {
		if _, ok := practice.SolvedKeys[key]; ok {
			return true
		}
	}
	if normalizedURL := normalizeURL(candidate.url); normalizedURL != "" {
		if _, ok := practice.SolvedURLs[normalizedURL]; ok {
			return true
		}
	}
	return false
}

func problemKey(platform string, externalID string) string {
	platform = strings.TrimSpace(strings.ToLower(platform))
	externalID = strings.TrimSpace(strings.ToLower(externalID))
	if platform == "" || externalID == "" {
		return ""
	}
	return platform + ":" + externalID
}

func externalIDFromURL(platform string, url string) string {
	url = strings.TrimRight(strings.TrimSpace(url), "/")
	switch platform {
	case "leetcode":
		const marker = "/problems/"
		index := strings.Index(url, marker)
		if index < 0 {
			return ""
		}
		return strings.Trim(strings.TrimPrefix(url[index:], marker), "/")
	case "codeforces":
		const marker = "/problemset/problem/"
		index := strings.Index(url, marker)
		if index < 0 {
			return ""
		}
		parts := strings.Split(strings.Trim(strings.TrimPrefix(url[index:], marker), "/"), "/")
		if len(parts) < 2 {
			return ""
		}
		return strings.TrimSpace(parts[0]) + ":" + strings.TrimSpace(parts[1])
	default:
		return ""
	}
}

func recentTopicCounts(practice PracticeContext) map[string]int {
	counts := map[string]int{}
	for _, item := range practice.RecentSolved {
		topics := practiceProblemTopics(item)
		if len(topics) == 0 {
			continue
		}
		counts[topics[0]]++
	}
	return counts
}

func buildRecentVarietySignal(practice PracticeContext) RecentVarietySignal {
	counts := recentTopicCounts(practice)
	items := make([]TopicFrequency, 0, len(counts))
	for topic, count := range counts {
		items = append(items, TopicFrequency{Topic: topic, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].Topic < items[j].Topic
		}
		return items[i].Count > items[j].Count
	})

	avoided := []string{}
	for _, item := range items {
		if item.Count >= 2 {
			avoided = append(avoided, item.Topic)
		}
		if len(avoided) == 3 {
			break
		}
	}

	summary := "No recent solved history was available, so variety is based on topic spread inside today's plan."
	if len(practice.RecentSolved) > 0 {
		summary = fmt.Sprintf("Reviewed the last %d accepted problems and penalized recently repeated topic types.", len(practice.RecentSolved))
	}
	if len(avoided) > 0 {
		summary = fmt.Sprintf("%s Recent-heavy topics: %s.", summary, strings.Join(avoided, ", "))
	}

	return RecentVarietySignal{
		WindowSize:    len(practice.RecentSolved),
		AvoidedTopics: avoided,
		TopicMix:      items,
		Summary:       summary,
	}
}

func applyCompletions(plan *Plan, completions map[string]*time.Time) {
	if plan == nil || len(completions) == 0 {
		return
	}
	for index := range plan.Items {
		completedAt, ok := completions[plan.Items[index].ID]
		if !ok || completedAt == nil {
			continue
		}
		formatted := completedAt.UTC().Format(time.RFC3339)
		plan.Items[index].CompletedAt = &formatted
	}
}

func practiceProblemTopics(item PracticeProblem) []string {
	result := []string{}
	seen := map[string]struct{}{}
	for _, tag := range item.Tags {
		topic := normalizePracticeTopic(tag)
		if topic == "" {
			continue
		}
		if _, ok := seen[topic]; ok {
			continue
		}
		seen[topic] = struct{}{}
		result = append(result, topic)
	}
	return result
}

func normalizePracticeTopic(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.ReplaceAll(normalized, "_", " ")
	normalized = strings.ReplaceAll(normalized, "-", " ")
	switch normalized {
	case "", "not available":
		return ""
	case "dp", "dynamic programming":
		return "Dynamic Programming"
	case "array", "arrays":
		return "Arrays"
	case "graph", "graphs", "graph theory", "dfs and similar", "shortest paths":
		return "Graphs"
	case "tree", "trees":
		return "Trees"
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
	case "implementation":
		return "Implementation"
	default:
		words := strings.Fields(normalized)
		for index, word := range words {
			if word == "" {
				continue
			}
			words[index] = strings.ToUpper(word[:1]) + word[1:]
		}
		return strings.Join(words, " ")
	}
}

func topicVideos(topic string) []VideoRecommendation {
	key := strings.ToLower(strings.TrimSpace(topic))
	resources := videoBank["default"]
	for bankKey, items := range videoBank {
		if bankKey != "default" && strings.Contains(key, bankKey) {
			resources = items
			break
		}
	}
	if len(resources) > 3 {
		return resources[:3]
	}
	return resources
}

func coachNotes(result *analysis.ProfileAnalysisResponse) []string {
	if result == nil {
		return []string{}
	}

	notes := []string{}
	for _, insight := range result.AIInsights {
		if strings.TrimSpace(insight.Title) == "" || strings.TrimSpace(insight.Insight) == "" {
			continue
		}
		notes = append(notes, fmt.Sprintf("%s: %s", insight.Title, insight.Insight))
		if len(notes) == 2 {
			break
		}
	}
	for _, recommendation := range result.Recommendations {
		if strings.TrimSpace(recommendation.Title) == "" || strings.TrimSpace(recommendation.Reason) == "" {
			continue
		}
		notes = append(notes, fmt.Sprintf("%s: %s", recommendation.Title, recommendation.Reason))
		if len(notes) == 3 {
			break
		}
	}
	return notes
}

func focusSummary(topic string, mode string) string {
	switch strings.ToLower(strings.TrimSpace(topic)) {
	case "dynamic programming":
		return "Dynamic programming is about naming states, defining transitions, and proving that each subproblem is solved once. Today's target is to recognize the state quickly instead of jumping into recursion by habit."
	case "graphs":
		return "Graph practice trains you to model relationships as nodes and edges, then choose traversal, shortest path, or topological order based on constraints."
	case "trees":
		return "Tree problems reward clean recursive invariants: what each subtree returns, what parent nodes need, and when traversal order matters."
	case "binary search":
		return "Binary search is useful when an answer space is monotonic. The skill is to write the predicate first, then let the bounds follow from it."
	case "greedy":
		return "Greedy practice is about finding an exchange argument: why the locally best move cannot block the global optimum."
	case "math":
		return "Math practice in CP usually means reducing brute force with divisibility, parity, modular arithmetic, or counting structure."
	case "data structures":
		return "Data structure practice is about matching operations to constraints: updates, queries, ordering, frequency, and rollback."
	case "hash table":
		return "Hash table problems train fast lookup and frequency reasoning, especially when the brute-force comparison is too slow."
	case "sliding window":
		return "Sliding window problems depend on maintaining an invariant while expanding and shrinking a range."
	case "two pointers":
		return "Two-pointer practice builds the habit of moving one boundary at a time while preserving sorted, paired, or window invariants."
	default:
		if mode == "leetcode" {
			return "Today is a DSA-pattern session: identify the invariant, solve one clean base problem, then stretch the pattern on a harder variant."
		}
		return "Today is a CP-focused session: start with implementation clarity, then move into the core idea and finish with a contest-style stretch."
	}
}

func topicMicroLesson(topic string, mode string) TopicMicroLesson {
	switch strings.ToLower(strings.TrimSpace(topic)) {
	case "dynamic programming":
		return TopicMicroLesson{
			CoreIdea:    "Turn repeated choices into named states and reuse answers instead of recomputing them.",
			WhenToUse:   "Use it when brute force branches repeat the same suffix, index, mask, or remaining-target state.",
			CommonTrap:  "Starting from code before defining the state usually creates confusing transitions.",
			MiniExample: "For coin change, dp[x] means the fewest coins needed to form amount x; every coin tries dp[x-coin] + 1.",
			Checklist:   focusKeyPoints(topic),
		}
	case "graphs":
		return TopicMicroLesson{
			CoreIdea:    "Model relationships as nodes and edges, then choose traversal or shortest-path logic from the constraint.",
			WhenToUse:   "Use it when movement, dependency, reachability, connected components, or minimum transitions appear.",
			CommonTrap:  "Using DFS/BFS without marking the exact visited state can double-count or loop forever.",
			MiniExample: "In a grid island problem, each land cell is a node and four-direction neighbors are edges.",
			Checklist:   focusKeyPoints(topic),
		}
	case "trees":
		return TopicMicroLesson{
			CoreIdea:    "A tree problem is usually solved by deciding what information each subtree returns upward.",
			WhenToUse:   "Use subtree recursion when the answer depends on children, ancestors, depth, or paths.",
			CommonTrap:  "Checking only parent-child values can miss constraints that must be carried from ancestors.",
			MiniExample: "For validating a BST, each node receives a valid low/high range from its ancestors.",
			Checklist:   focusKeyPoints(topic),
		}
	case "binary search":
		return TopicMicroLesson{
			CoreIdea:    "Binary search works when a yes/no predicate becomes permanently true or false across an ordered space.",
			WhenToUse:   "Use it on sorted arrays or answer spaces with monotonic feasibility.",
			CommonTrap:  "Searching the value before writing the predicate leads to off-by-one errors.",
			MiniExample: "For minimum speed, predicate(speed) asks whether all work finishes within the time limit.",
			Checklist:   focusKeyPoints(topic),
		}
	case "greedy":
		return TopicMicroLesson{
			CoreIdea:    "Make the locally best safe choice and justify that any optimal answer can be transformed to include it.",
			WhenToUse:   "Use it with ordering, deadlines, intervals, farthest reach, or one-way resource decisions.",
			CommonTrap:  "A greedy-looking rule without an exchange argument is often just a guess.",
			MiniExample: "In Jump Game, keeping the farthest reachable index is enough; exact path does not matter.",
			Checklist:   focusKeyPoints(topic),
		}
	default:
		return TopicMicroLesson{
			CoreIdea:    "Identify the invariant first, then choose the data structure or algorithm that preserves it.",
			WhenToUse:   "Use this session to convert a weak analysis signal into one reusable pattern.",
			CommonTrap:  "Jumping to implementation before naming the invariant makes review less useful.",
			MiniExample: "After solving, write one sentence: this problem was really about maintaining ___ while doing ___.",
			Checklist:   focusKeyPoints(topic),
		}
	}
}

func focusKeyPoints(topic string) []string {
	switch strings.ToLower(strings.TrimSpace(topic)) {
	case "dynamic programming":
		return []string{
			"Write the state in one sentence before coding.",
			"Define the transition from already-solved smaller states.",
			"Check base cases and invalid states before optimizing memory.",
		}
	case "graphs":
		return []string{
			"Model what a node and edge represent before selecting an algorithm.",
			"Use BFS for shortest unweighted distance and DFS for component or reachability structure.",
			"Track visited state carefully, especially in grids and implicit graphs.",
		}
	case "trees":
		return []string{
			"Decide what each subtree returns to its parent.",
			"Use traversal order intentionally: preorder for decisions, postorder for aggregation.",
			"Carry constraints through recursion instead of checking only local parent-child relations.",
		}
	case "binary search":
		return []string{
			"Find the monotonic predicate before writing bounds.",
			"Keep the invariant true after every pointer update.",
			"For answer search, test feasibility rather than searching for an existing array value.",
		}
	case "greedy":
		return []string{
			"Name the local choice and why delaying it cannot help.",
			"Look for sorting, earliest deadline, smallest cost, or farthest reach structure.",
			"Validate with an exchange argument, not only with examples.",
		}
	case "sliding window":
		return []string{
			"Define exactly what makes a window valid.",
			"Expand to gain information, shrink to restore the invariant.",
			"Update the answer only at the point where the invariant is meaningful.",
		}
	case "two pointers":
		return []string{
			"Sort or use existing order when movement needs monotonic reasoning.",
			"Move the pointer that can still improve the answer.",
			"Handle duplicates explicitly when counting combinations.",
		}
	case "hash table":
		return []string{
			"Convert repeated scanning into direct lookup.",
			"Store the exact key needed later: complement, frequency, or prefix state.",
			"Be deliberate about when the current item is inserted.",
		}
	default:
		return []string{
			"State the main invariant before implementation.",
			"Solve the simplest version first, then handle constraints.",
			"After solving, write down the reusable pattern in one line.",
		}
	}
}

func includedPlatformSet(platforms []string) map[string]struct{} {
	result := map[string]struct{}{}
	for _, platform := range platforms {
		result[platform] = struct{}{}
	}
	return result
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

func dailySeed(now time.Time, userID string, focusTopic string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(now.Format("2006-01-02")))
	_, _ = hash.Write([]byte(userID))
	_, _ = hash.Write([]byte(strings.ToLower(focusTopic)))
	return int(hash.Sum32())
}

func stableOffset(seed int, value string, modulo int) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(fmt.Sprintf("%d:%s", seed, value)))
	return int(hash.Sum32() % uint32(modulo))
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	builder := strings.Builder{}
	lastDash := false
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			builder.WriteRune(char)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(builder.String(), "-")
}

var problemBank = []problemCandidate{
	{title: "Binary Search", platform: "leetcode", topic: "Binary Search", difficulty: "Easy", rating: 1000, url: "https://leetcode.com/problems/binary-search/", teaches: "Clean lower/upper bound handling on a sorted search space."},
	{title: "Search in Rotated Sorted Array", platform: "leetcode", topic: "Binary Search", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/search-in-rotated-sorted-array/", teaches: "Using sorted-half invariants under rotation."},
	{title: "Koko Eating Bananas", platform: "leetcode", topic: "Binary Search", difficulty: "Medium", rating: 1600, url: "https://leetcode.com/problems/koko-eating-bananas/", teaches: "Binary searching the answer with a monotonic feasibility check."},
	{title: "Interesting drink", platform: "codeforces", topic: "Binary Search", difficulty: "1100", rating: 1100, url: "https://codeforces.com/problemset/problem/706/B", teaches: "Counting affordable values with sorted prefix search."},
	{title: "Maximum Median", platform: "codeforces", topic: "Binary Search", difficulty: "1200", rating: 1200, url: "https://codeforces.com/problemset/problem/1201/C", teaches: "Binary searching a target value under operation budget constraints."},
	{title: "Sagheer and Nubian Market", platform: "codeforces", topic: "Binary Search", difficulty: "1600", rating: 1600, url: "https://codeforces.com/problemset/problem/812/C", teaches: "Binary searching count while recomputing derived costs."},

	{title: "Climbing Stairs", platform: "leetcode", topic: "Dynamic Programming", difficulty: "Easy", rating: 1000, url: "https://leetcode.com/problems/climbing-stairs/", teaches: "Base states and one-dimensional transitions."},
	{title: "House Robber", platform: "leetcode", topic: "Dynamic Programming", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/house-robber/", teaches: "Choosing between take and skip states."},
	{title: "Coin Change", platform: "leetcode", topic: "Dynamic Programming", difficulty: "Medium", rating: 1600, url: "https://leetcode.com/problems/coin-change/", teaches: "Unbounded transition design and impossible-state handling."},
	{title: "Longest Increasing Subsequence", platform: "leetcode", topic: "Dynamic Programming", difficulty: "Medium", rating: 1700, url: "https://leetcode.com/problems/longest-increasing-subsequence/", teaches: "State compression and monotonic structure."},
	{title: "Boredom", platform: "codeforces", topic: "Dynamic Programming", difficulty: "1500", rating: 1500, url: "https://codeforces.com/problemset/problem/455/A", teaches: "Turning frequency counts into a take-or-skip DP."},
	{title: "Flowers", platform: "codeforces", topic: "Dynamic Programming", difficulty: "1700", rating: 1700, url: "https://codeforces.com/problemset/problem/474/D", teaches: "Precomputing DP answers for repeated range queries."},

	{title: "Number of Islands", platform: "leetcode", topic: "Graphs", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/number-of-islands/", teaches: "Grid graph traversal and visited-state discipline."},
	{title: "Clone Graph", platform: "leetcode", topic: "Graphs", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/clone-graph/", teaches: "Graph traversal with node mapping."},
	{title: "Course Schedule", platform: "leetcode", topic: "Graphs", difficulty: "Medium", rating: 1600, url: "https://leetcode.com/problems/course-schedule/", teaches: "Cycle detection and topological feasibility."},
	{title: "Network Delay Time", platform: "leetcode", topic: "Graphs", difficulty: "Medium", rating: 1700, url: "https://leetcode.com/problems/network-delay-time/", teaches: "Dijkstra's algorithm on weighted directed graphs."},
	{title: "Two Buttons", platform: "codeforces", topic: "Graphs", difficulty: "1000", rating: 1000, url: "https://codeforces.com/problemset/problem/520/B", teaches: "Shortest path thinking on an implicit state graph."},
	{title: "Fox And Names", platform: "codeforces", topic: "Graphs", difficulty: "1700", rating: 1700, url: "https://codeforces.com/problemset/problem/510/C", teaches: "Building ordering constraints and detecting cycles."},

	{title: "Maximum Depth of Binary Tree", platform: "leetcode", topic: "Trees", difficulty: "Easy", rating: 1000, url: "https://leetcode.com/problems/maximum-depth-of-binary-tree/", teaches: "Recursive return values on subtrees."},
	{title: "Validate Binary Search Tree", platform: "leetcode", topic: "Trees", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/validate-binary-search-tree/", teaches: "Carrying valid ranges through recursion."},
	{title: "Binary Tree Level Order Traversal", platform: "leetcode", topic: "Trees", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/binary-tree-level-order-traversal/", teaches: "Breadth-first traversal with level boundaries."},
	{title: "Lowest Common Ancestor of a Binary Tree", platform: "leetcode", topic: "Trees", difficulty: "Medium", rating: 1600, url: "https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-tree/", teaches: "Combining subtree signals into a parent answer."},
	{title: "Kefa and Park", platform: "codeforces", topic: "Trees", difficulty: "1500", rating: 1500, url: "https://codeforces.com/problemset/problem/580/C", teaches: "DFS with a path constraint and leaf counting."},

	{title: "Two Sum", platform: "leetcode", topic: "Hash Table", difficulty: "Easy", rating: 900, url: "https://leetcode.com/problems/two-sum/", teaches: "Complement lookup and one-pass frequency thinking."},
	{title: "Valid Anagram", platform: "leetcode", topic: "Hash Table", difficulty: "Easy", rating: 900, url: "https://leetcode.com/problems/valid-anagram/", teaches: "Frequency maps as equality signatures."},
	{title: "Group Anagrams", platform: "leetcode", topic: "Hash Table", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/group-anagrams/", teaches: "Hashable normalized keys for grouping."},
	{title: "Subarray Sum Equals K", platform: "leetcode", topic: "Hash Table", difficulty: "Medium", rating: 1600, url: "https://leetcode.com/problems/subarray-sum-equals-k/", teaches: "Prefix sums paired with frequency lookup."},

	{title: "Best Time to Buy and Sell Stock", platform: "leetcode", topic: "Arrays", difficulty: "Easy", rating: 1000, url: "https://leetcode.com/problems/best-time-to-buy-and-sell-stock/", teaches: "Maintaining the best previous state in a single pass."},
	{title: "Product of Array Except Self", platform: "leetcode", topic: "Arrays", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/product-of-array-except-self/", teaches: "Prefix and suffix contribution decomposition."},
	{title: "Container With Most Water", platform: "leetcode", topic: "Two Pointers", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/container-with-most-water/", teaches: "Moving the limiting pointer by invariant."},
	{title: "3Sum", platform: "leetcode", topic: "Two Pointers", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/3sum/", teaches: "Sorting plus duplicate-safe pair scanning."},
	{title: "Longest Substring Without Repeating Characters", platform: "leetcode", topic: "Sliding Window", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/longest-substring-without-repeating-characters/", teaches: "Maintaining a valid window with last-seen positions."},
	{title: "Minimum Window Substring", platform: "leetcode", topic: "Sliding Window", difficulty: "Hard", rating: 1900, url: "https://leetcode.com/problems/minimum-window-substring/", teaches: "Shrinking a satisfied window without losing required counts."},

	{title: "Kth Largest Element in an Array", platform: "leetcode", topic: "Heap", difficulty: "Medium", rating: 1400, url: "https://leetcode.com/problems/kth-largest-element-in-an-array/", teaches: "Heap selection and partition-style thinking."},
	{title: "Top K Frequent Elements", platform: "leetcode", topic: "Heap", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/top-k-frequent-elements/", teaches: "Frequency aggregation followed by top-k extraction."},
	{title: "Find Median from Data Stream", platform: "leetcode", topic: "Heap", difficulty: "Hard", rating: 1900, url: "https://leetcode.com/problems/find-median-from-data-stream/", teaches: "Balancing two heaps under online updates."},

	{title: "Jump Game", platform: "leetcode", topic: "Greedy", difficulty: "Medium", rating: 1300, url: "https://leetcode.com/problems/jump-game/", teaches: "Maintaining the farthest reachable index."},
	{title: "Gas Station", platform: "leetcode", topic: "Greedy", difficulty: "Medium", rating: 1500, url: "https://leetcode.com/problems/gas-station/", teaches: "Resetting a candidate start using deficit evidence."},
	{title: "Gifts Fixing", platform: "codeforces", topic: "Greedy", difficulty: "800", rating: 800, url: "https://codeforces.com/problemset/problem/1399/B", teaches: "Choosing minimal synchronized operations."},
	{title: "Odd Divisor", platform: "codeforces", topic: "Math", difficulty: "900", rating: 900, url: "https://codeforces.com/problemset/problem/1475/A", teaches: "Reducing a property through powers of two."},
	{title: "T-primes", platform: "codeforces", topic: "Number Theory", difficulty: "1300", rating: 1300, url: "https://codeforces.com/problemset/problem/230/B", teaches: "Combining square checks with prime precomputation."},

	{title: "Watermelon", platform: "codeforces", topic: "Implementation", difficulty: "800", rating: 800, url: "https://codeforces.com/problemset/problem/4/A", teaches: "Careful condition handling on small constraints."},
	{title: "Way Too Long Words", platform: "codeforces", topic: "Implementation", difficulty: "800", rating: 800, url: "https://codeforces.com/problemset/problem/71/A", teaches: "String transformation with exact formatting."},
	{title: "Beautiful Matrix", platform: "codeforces", topic: "Implementation", difficulty: "800", rating: 800, url: "https://codeforces.com/problemset/problem/263/A", teaches: "Index math and distance calculation."},
	{title: "Phoenix and Gold", platform: "codeforces", topic: "Constructive Algorithms", difficulty: "1200", rating: 1200, url: "https://codeforces.com/problemset/problem/1515/C", teaches: "Constructing a valid ordering while avoiding a forbidden prefix."},
}

var videoBank = map[string][]VideoRecommendation{
	"dynamic programming": {
		{Title: "Learn Dynamic Programming with Animations", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=66hDgWottdA", Reason: "Visual state and transition practice before the daily DP problems."},
		{Title: "Dynamic Programming Introduction", Channel: "Aditya Verma", URL: "https://www.youtube.com/watch?v=nqowUJzG-iM", Reason: "Good when the user needs a slower recursion-to-DP bridge."},
		{Title: "Dynamic Programming - Learn to Solve Algorithmic Problems", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=oBt53YbR9Kk", Reason: "Long-form reinforcement for state definition and memoization."},
	},
	"graph": {
		{Title: "Graph Algorithms for Technical Interviews", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=tWVWeAqZ0WU", Reason: "Covers traversal, shortest path, and graph modeling with coding examples."},
		{Title: "Graph Theory Algorithms", Channel: "William Fiset", URL: "https://www.youtube.com/watch?v=09_LlHjoEiY", Reason: "Useful for deeper conceptual graph fundamentals."},
		{Title: "Depth First Search Algorithm", Channel: "William Fiset", URL: "https://www.youtube.com/watch?v=7fujbpJ0LB4", Reason: "Focused DFS implementation support for graph and tree traversal."},
	},
	"tree": {
		{Title: "Binary Tree Algorithms for Technical Interviews", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=fAAZixBzIAI", Reason: "Good recursion and traversal review before tree practice."},
		{Title: "Depth First Search Algorithm", Channel: "William Fiset", URL: "https://www.youtube.com/watch?v=7fujbpJ0LB4", Reason: "Reinforces subtree traversal mechanics."},
		{Title: "Tree Data Structure", Channel: "William Fiset", URL: "https://www.youtube.com/watch?v=9RHO6jU--GU", Reason: "Useful if tree fundamentals are shaky."},
	},
	"binary search": {
		{Title: "The Most Comprehensive Binary Search Lecture", Channel: "Errichto", URL: "https://www.youtube.com/watch?v=GU7DpgHINWQ", Reason: "Targets bounds, predicates, and binary search on answer."},
		{Title: "Binary Search Algorithm", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=P3YID7liBug", Reason: "Shorter fundamentals review before the warm-up."},
		{Title: "Binary Search - LeetCode Pattern", Channel: "AlgoMasterIO", URL: "https://www.youtube.com/watch?v=fDKIpRe8GW4", Reason: "Pattern-focused support for DSA-style binary search."},
	},
	"greedy": {
		{Title: "Greedy Algorithms Explained", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=bC7o8P_Ste4", Reason: "Builds the exchange-argument mindset behind greedy choices."},
		{Title: "Greedy Algorithms Tutorial", Channel: "William Fiset", URL: "https://www.youtube.com/watch?v=ARvQcqJ_-NY", Reason: "Useful for connecting proof ideas with implementation."},
		{Title: "Jump Game - Greedy", Channel: "NeetCode", URL: "https://www.youtube.com/watch?v=Yan0cv2cLy8", Reason: "A concrete greedy pattern that transfers to reachability problems."},
	},
	"default": {
		{Title: "Algorithms and Data Structures Tutorial", Channel: "freeCodeCamp.org", URL: "https://www.youtube.com/watch?v=8hly31xKli0", Reason: "General support when the selected topic does not have a specific curated set yet."},
		{Title: "Competitive Programmer's Core Skills", Channel: "Errichto", URL: "https://www.youtube.com/watch?v=ueNT-w7Oluw", Reason: "Useful for deliberate CP practice habits."},
		{Title: "Problem Solving Techniques", Channel: "William Lin", URL: "https://www.youtube.com/watch?v=4oWnPI3wYfI", Reason: "Good for observing contest-style reasoning."},
	},
}
