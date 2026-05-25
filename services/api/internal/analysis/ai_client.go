package analysis

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const openRouterChatCompletionsURL = "https://openrouter.ai/api/v1/chat/completions"
const maxAIInsights = 2
const maxAIRecommendations = 3

var openRouterFallbackCoachModels = []string{
	"deepseek/deepseek-v4-flash:free",
	"openai/gpt-oss-20b:free",
}

type CoachProvider interface {
	GenerateCoach(ctx context.Context, result *ProfileAnalysisResponse) (AICoachResponse, error)
}

type OpenRouterCoachProvider struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenRouterCoachProvider(apiKey string, model string, client *http.Client) *OpenRouterCoachProvider {
	if client == nil {
		client = &http.Client{Timeout: 100 * time.Second}
	}
	if strings.TrimSpace(model) == "" {
		model = "openrouter/auto:free"
	}

	return &OpenRouterCoachProvider{
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		httpClient: client,
	}
}

func (provider *OpenRouterCoachProvider) GenerateCoach(ctx context.Context, result *ProfileAnalysisResponse) (AICoachResponse, error) {
	if provider == nil || provider.apiKey == "" {
		return AICoachResponse{}, errors.New("openrouter api key is not configured")
	}

	payload, err := json.Marshal(buildAIPromptPayload(result))
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("marshal analysis payload: %w", err)
	}

	models := provider.coachModelOrder()
	failures := make([]string, 0, len(models))
	for _, model := range models {
		coach, err := provider.generateCoachWithModel(ctx, model, payload)
		if err == nil {
			return coach, nil
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return AICoachResponse{}, err
		}
		failures = append(failures, err.Error())
	}

	return AICoachResponse{}, fmt.Errorf("all openrouter coach models failed: %s", strings.Join(failures, "; "))
}

func (provider *OpenRouterCoachProvider) coachModelOrder() []string {
	models := []string{}
	seen := map[string]struct{}{}
	add := func(model string) {
		model = strings.TrimSpace(model)
		if model == "" {
			return
		}
		key := strings.ToLower(model)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		models = append(models, model)
	}

	if isOpenRouterAutoModel(provider.model) {
		for _, model := range openRouterFallbackCoachModels {
			add(model)
		}
		add(provider.model)
		return models
	}

	add(provider.model)
	for _, model := range openRouterFallbackCoachModels {
		add(model)
	}
	return models
}

func isOpenRouterAutoModel(model string) bool {
	switch strings.ToLower(strings.TrimSpace(model)) {
	case "openrouter/auto", "openrouter/auto:free":
		return true
	default:
		return false
	}
}

func (provider *OpenRouterCoachProvider) generateCoachWithModel(ctx context.Context, model string, payload []byte) (AICoachResponse, error) {
	requestBody, err := json.Marshal(openRouterChatRequest{
		Model:          model,
		Temperature:    0.2,
		MaxTokens:      2200,
		ResponseFormat: openRouterResponseFormat{Type: "json_object"},
		Messages: []openRouterMessage{
			{
				Role: "system",
				Content: strings.Join([]string{
					"You are a programming practice coach for a CP/DSA analytics product.",
					"Use only the JSON metrics supplied by the application.",
					"Return compact, specific coaching, not generic motivation.",
					"Do not invent contests, problems, rankings, or personal facts.",
					"Let the evidence decide the user's strengths, weaknesses, behavior, title, and recommendations.",
					"Balance topic coverage with consistency, accuracy, speed, rating growth, question quality, and behavior patterns.",
					"Do not make every insight about the weakest topic when broader practice signals are stronger evidence.",
					"Return valid JSON only, with no markdown fences.",
					"Every JSON object key must be double-quoted.",
					"Every JSON string value must be single-line; escape any newline as \\n.",
				}, " "),
			},
			{
				Role:    "user",
				Content: buildAICoachPrompt(payload),
			},
		},
	})
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("marshal openrouter request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, openRouterChatCompletionsURL, bytes.NewReader(requestBody))
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("create openrouter request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+provider.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("HTTP-Referer", "https://cp-journey.duckdns.org")
	request.Header.Set("X-OpenRouter-Title", "CP Journey Analyzer")

	response, err := provider.httpClient.Do(request)
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("call openrouter model %q: %w", model, err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("read openrouter response from model %q: %w", model, err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return AICoachResponse{}, fmt.Errorf("openrouter model %q returned %d: %s", model, response.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var completion openRouterChatResponse
	if err := json.Unmarshal(responseBody, &completion); err != nil {
		return AICoachResponse{}, fmt.Errorf("decode openrouter response from model %q: %w", model, err)
	}
	if len(completion.Choices) == 0 {
		return AICoachResponse{}, fmt.Errorf("openrouter model %q returned no choices", model)
	}
	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if content == "" {
		return AICoachResponse{}, fmt.Errorf("openrouter model %q returned empty content", model)
	}

	coach, err := decodeCoachJSON(content)
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("openrouter model %q: %w", model, err)
	}

	sanitized := sanitizeCoachResponse(coach)
	if !hasDecodedCoachContent(sanitized) {
		return AICoachResponse{}, fmt.Errorf("openrouter model %q returned no usable coach content", model)
	}

	return sanitized, nil
}

type openRouterChatRequest struct {
	Model          string                   `json:"model"`
	Messages       []openRouterMessage      `json:"messages"`
	Temperature    float64                  `json:"temperature"`
	MaxTokens      int                      `json:"max_tokens"`
	ResponseFormat openRouterResponseFormat `json:"response_format"`
}

type openRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openRouterResponseFormat struct {
	Type string `json:"type"`
}

type openRouterChatResponse struct {
	Choices []struct {
		Message openRouterMessage `json:"message"`
	} `json:"choices"`
}

const aiCoachJSONTemplate = `{"insights":[{"title":"","insight":"","evidence":"","confidence":80},{"title":"","insight":"","evidence":"","confidence":80}],"profileNarrative":{"strengths":[{"title":"","detail":"","evidence":"","confidence":80},{"title":"","detail":"","evidence":"","confidence":80}],"weaknesses":[{"title":"","detail":"","evidence":"","confidence":80},{"title":"","detail":"","evidence":"","confidence":80}],"behaviorPatterns":[{"title":"","detail":"","evidence":"","confidence":80},{"title":"","detail":"","evidence":"","confidence":80}]},"flexCard":{"title":"","trait":"","tagline":""},"recommendations":[{"id":"ai-coach-primary","priority":"high","title":"","reason":"","actions":["",""],"confidence":80},{"id":"ai-coach-secondary","priority":"medium","title":"","reason":"","actions":["",""],"confidence":80},{"id":"ai-coach-tertiary","priority":"low","title":"","reason":"","actions":["",""],"confidence":80}]}`

func buildAICoachPrompt(payload []byte) string {
	return fmt.Sprintf(`Fill this JSON object with concise coach text from the deterministic payload. Keep the same keys and array sizes. Return JSON only. Do not copy the empty placeholder strings.

Rules:
- Use only payload facts and numbers.
- Every evidence string must include at least one number.
- confidence must be a number from 0 to 100.
- priority must be high, medium, or low.
- Keep all string values on one line.
- flexCard only polishes title, trait, and tagline; never change scores, photo, platform, badges, or metric values.
- In leetcode mode, write as a DSA/interview-pattern coach and prioritize modeFocus weights.
- In codeforces mode, write as a competitive-programming contest coach and prioritize modeFocus weights.
- In aggregate mode, combine platform signals according to included evidence and confidence.
- Across the two insights and three recommendations, cover a balanced mix of topics, consistency, accuracy, speed or velocity, rating growth, question quality, and behavior patterns when those metrics are present.
- Do not choose a weakness only because it has the lowest solved count; prefer benchmark coverage, recent submissions, accepted rate, active days, growth, and quality evidence.

JSON object:
%s

Payload:
%s`, aiCoachJSONTemplate, string(payload))
}

type aiPromptPayload struct {
	Mode               string                   `json:"mode"`
	Focus              string                   `json:"focus"`
	Coverage           AnalysisCoverage         `json:"coverage"`
	Overview           AnalysisOverview         `json:"overview"`
	TopicAnalysis      TopicAnalysis            `json:"topicAnalysis"`
	DifficultyAnalysis DifficultyAnalysis       `json:"difficultyAnalysis"`
	Consistency        ConsistencyAnalysis      `json:"consistency"`
	RatingAnalysis     RatingAnalysis           `json:"ratingAnalysis"`
	Velocity           VelocityAnalysis         `json:"velocity"`
	Growth             GrowthAnalysis           `json:"growth"`
	Benchmark          BenchmarkAnalysis        `json:"benchmark"`
	QuestionQuality    QuestionQualityAnalysis  `json:"questionQuality"`
	ProfileNarrative   ProfileNarrative         `json:"profileNarrative"`
	FlexCard           FlexCard                 `json:"flexCard"`
	ModeFocus          ModeFocusAnalysis        `json:"modeFocus"`
	SkillScores        []SkillScore             `json:"skillScores"`
	PlatformBreakdown  []aiPlatformPromptSignal `json:"platformBreakdown"`
}

type aiPlatformPromptSignal struct {
	Platform             string       `json:"platform"`
	Status               string       `json:"status"`
	DataConfidence       string       `json:"dataConfidence"`
	TotalSolved          int          `json:"totalSolved"`
	EasySolved           int          `json:"easySolved"`
	MediumSolved         int          `json:"mediumSolved"`
	HardSolved           int          `json:"hardSolved"`
	Accepted30           int          `json:"accepted30"`
	Submissions30        int          `json:"submissions30"`
	ActiveDays30         int          `json:"activeDays30"`
	AcceptanceRate30     float64      `json:"acceptanceRate30"`
	AcceptedPerActiveDay float64      `json:"acceptedPerActiveDay"`
	MediumHardShare      float64      `json:"mediumHardShare"`
	CurrentRating        *int         `json:"currentRating"`
	MaxRating            *int         `json:"maxRating"`
	RatingChange90       int          `json:"ratingChange90"`
	TopTopics            []TopicScore `json:"topTopics"`
}

func buildAIPromptPayload(result *ProfileAnalysisResponse) aiPromptPayload {
	platforms := make([]aiPlatformPromptSignal, 0, len(result.PlatformBreakdown))
	for _, platform := range result.PlatformBreakdown {
		platforms = append(platforms, aiPlatformPromptSignal{
			Platform:             platform.Platform,
			Status:               platform.Status,
			DataConfidence:       platform.DataConfidence,
			TotalSolved:          platform.TotalSolved,
			EasySolved:           platform.EasySolved,
			MediumSolved:         platform.MediumSolved,
			HardSolved:           platform.HardSolved,
			Accepted30:           platform.Accepted30,
			Submissions30:        platform.Submissions30,
			ActiveDays30:         platform.ActiveDays30,
			AcceptanceRate30:     platform.AcceptanceRate30,
			AcceptedPerActiveDay: platform.AcceptedPerActiveDay,
			MediumHardShare:      platform.MediumHardShare,
			CurrentRating:        platform.CurrentRating,
			MaxRating:            platform.MaxRating,
			RatingChange90:       platform.RatingChange90,
			TopTopics:            platform.TopTopics,
		})
	}

	return aiPromptPayload{
		Mode:               result.Mode,
		Focus:              result.Focus,
		Coverage:           result.Coverage,
		Overview:           result.Overview,
		TopicAnalysis:      result.TopicAnalysis,
		DifficultyAnalysis: result.DifficultyAnalysis,
		Consistency:        result.Consistency,
		RatingAnalysis:     result.RatingAnalysis,
		Velocity:           result.Velocity,
		Growth:             result.Growth,
		Benchmark:          trimBenchmarkForAI(result.Benchmark),
		QuestionQuality:    trimQuestionQualityForAI(result.QuestionQuality),
		ProfileNarrative:   result.ProfileNarrative,
		FlexCard:           trimFlexCardForAI(result.FlexCard),
		ModeFocus:          result.ModeFocus,
		SkillScores:        result.SkillScores,
		PlatformBreakdown:  platforms,
	}
}

func trimBenchmarkForAI(benchmark BenchmarkAnalysis) BenchmarkAnalysis {
	if len(benchmark.Topics) > 6 {
		benchmark.Topics = benchmark.Topics[:6]
	}
	return benchmark
}

func trimQuestionQualityForAI(quality QuestionQualityAnalysis) QuestionQualityAnalysis {
	if len(quality.Items) > 5 {
		quality.Items = quality.Items[:5]
	}
	return quality
}

func trimFlexCardForAI(card FlexCard) FlexCard {
	card.PhotoURL = ""
	card.PhotoSource = ""
	card.PhotoAlt = ""
	card.AccentColor = ""
	return card
}

func sanitizeCoachResponse(coach AICoachResponse) AICoachResponse {
	insights := make([]AIInsight, 0, min(len(coach.Insights), maxAIInsights))
	for _, insight := range coach.Insights {
		insight.Title = trimToLength(strings.TrimSpace(insight.Title), 80)
		insight.Insight = trimToLength(strings.TrimSpace(insight.Insight), 280)
		insight.Evidence = trimToLength(strings.TrimSpace(insight.Evidence), 220)
		insight.Confidence = clampInt(insight.Confidence, 0, 100)
		if insight.Title == "" || insight.Insight == "" || insight.Evidence == "" {
			continue
		}
		insights = append(insights, insight)
		if len(insights) == maxAIInsights {
			break
		}
	}

	recommendations := make([]AnalysisRecommendation, 0, min(len(coach.Recommendations), maxAIRecommendations))
	for _, recommendation := range coach.Recommendations {
		recommendation.ID = normalizeAIRecommendationID(recommendation.ID)
		recommendation.Priority = normalizePriority(recommendation.Priority)
		recommendation.Title = trimToLength(strings.TrimSpace(recommendation.Title), 90)
		recommendation.Reason = trimToLength(strings.TrimSpace(recommendation.Reason), 260)
		recommendation.Confidence = clampInt(recommendation.Confidence, 0, 100)
		recommendation.Actions = sanitizeActions(recommendation.Actions)
		if recommendation.Title == "" || recommendation.Reason == "" || len(recommendation.Actions) == 0 {
			continue
		}
		recommendations = append(recommendations, recommendation)
		if len(recommendations) == maxAIRecommendations {
			break
		}
	}

	narrative := sanitizeProfileNarrative(coach.ProfileNarrative)
	flexCard := sanitizeAIFlexCard(coach.FlexCard)

	return AICoachResponse{Insights: insights, ProfileNarrative: narrative, FlexCard: flexCard, Recommendations: recommendations}
}

func sanitizeProfileNarrative(narrative ProfileNarrative) ProfileNarrative {
	return ProfileNarrative{
		Strengths:        sanitizeNarrativeItems(narrative.Strengths, 3),
		Weaknesses:       sanitizeNarrativeItems(narrative.Weaknesses, 3),
		BehaviorPatterns: sanitizeNarrativeItems(narrative.BehaviorPatterns, 3),
		Source:           "ai",
	}
}

func sanitizeNarrativeItems(items []ProfileNarrativeItem, limit int) []ProfileNarrativeItem {
	cleaned := make([]ProfileNarrativeItem, 0, min(len(items), limit))
	for _, item := range items {
		item.Title = trimToLength(strings.TrimSpace(item.Title), 70)
		item.Detail = trimToLength(strings.TrimSpace(item.Detail), 180)
		item.Evidence = trimToLength(strings.TrimSpace(item.Evidence), 180)
		item.Confidence = clampInt(item.Confidence, 0, 100)
		if item.Title == "" || item.Detail == "" || item.Evidence == "" {
			continue
		}
		cleaned = append(cleaned, item)
		if len(cleaned) == limit {
			break
		}
	}
	return cleaned
}

func sanitizeAIFlexCard(card FlexCard) FlexCard {
	return FlexCard{
		Title:   trimToLength(strings.TrimSpace(card.Title), 24),
		Trait:   trimToLength(strings.TrimSpace(card.Trait), 24),
		Tagline: trimToLength(strings.TrimSpace(card.Tagline), 120),
		Source:  "ai",
	}
}

func normalizeAIRecommendationID(id string) string {
	id = strings.TrimSpace(strings.ToLower(id))
	if id == "" {
		return "ai-coach-primary"
	}
	if strings.HasPrefix(id, "ai-") {
		return id
	}
	return "ai-" + id
}

func normalizePriority(priority string) string {
	switch strings.ToLower(strings.TrimSpace(priority)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(priority))
	default:
		return "medium"
	}
}

func sanitizeActions(actions []string) []string {
	cleaned := make([]string, 0, min(len(actions), 3))
	for _, action := range actions {
		action = trimToLength(strings.TrimSpace(action), 180)
		if action == "" {
			continue
		}
		cleaned = append(cleaned, action)
		if len(cleaned) == 3 {
			break
		}
	}
	return cleaned
}

func trimToLength(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return strings.TrimSpace(value[:limit])
}
