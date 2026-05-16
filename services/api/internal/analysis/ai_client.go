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

	requestBody, err := json.Marshal(openRouterChatRequest{
		Model:          provider.model,
		Temperature:    0.2,
		MaxTokens:      1200,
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
					"Return valid JSON only, with no markdown fences.",
					"Every JSON object key must be double-quoted.",
					"Every JSON string value must be single-line; escape any newline as \\n.",
				}, " "),
			},
			{
				Role: "user",
				Content: fmt.Sprintf(`Create AI coach output from this deterministic analysis payload.

Return this exact JSON shape:
{
  "insights": [
    {"title": "short title", "insight": "one concrete diagnosis", "evidence": "cite numeric evidence from payload", "confidence": 0-100}
  ],
  "profileNarrative": {
    "strengths": [{"title": "short label", "detail": "one-line appreciation", "evidence": "numeric evidence", "confidence": 0-100}],
    "weaknesses": [{"title": "short label", "detail": "one-line criticism", "evidence": "numeric evidence", "confidence": 0-100}],
    "behaviorPatterns": [{"title": "short label", "detail": "one-line behavioral pattern", "evidence": "numeric evidence", "confidence": 0-100}]
  },
  "flexCard": {
    "title": "one or two word persona",
    "trait": "one or two word trait",
    "tagline": "one compact flex line grounded in the supplied metrics"
  },
  "recommendations": [
    {"id": "ai-coach-primary", "priority": "high|medium|low", "title": "short action title", "reason": "why this is the next move", "actions": ["action 1", "action 2"], "confidence": 0-100}
  ]
}

Constraints:
- Include exactly 1 insight and exactly 1 recommendation.
- Include exactly 2 strengths, 2 weaknesses, and 2 behaviorPatterns.
- Choose all titles, details, behavior labels, and recommendation text from the supplied evidence. Do not force any specific topic, trait, or criticism.
- Use modeFocus.weights, skillScores, benchmark, topicAnalysis, ratingAnalysis, consistency, velocity, and questionQuality to decide what matters most.
- flexCard should only polish the persona copy; do not change scores, rank, photo, platform, badges, or metric values.
- Keep flexCard title and trait under 24 characters each, and tagline under 120 characters.
- For leetcode mode, answer as a DSA/interview-pattern coach only and prioritize the modeFocus weighting.
- For codeforces mode, answer as a competitive-programming contest coach only and prioritize the modeFocus weighting.
- For aggregate mode, combine the platform signals according to the included evidence and confidence levels.
- Every evidence field must include at least one number from the payload.
- Keep profileNarrative detail fields under 140 characters.
- If evidence is thin, say the signal is thin instead of inventing a behavior.
- Do not put literal newline characters inside JSON string values.

Payload:
%s`, string(payload)),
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
		return AICoachResponse{}, fmt.Errorf("call openrouter: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return AICoachResponse{}, fmt.Errorf("read openrouter response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return AICoachResponse{}, fmt.Errorf("openrouter returned %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var completion openRouterChatResponse
	if err := json.Unmarshal(responseBody, &completion); err != nil {
		return AICoachResponse{}, fmt.Errorf("decode openrouter response: %w", err)
	}
	if len(completion.Choices) == 0 {
		return AICoachResponse{}, errors.New("openrouter returned no choices")
	}

	coach, err := decodeCoachJSON(completion.Choices[0].Message.Content)
	if err != nil {
		return AICoachResponse{}, err
	}

	return sanitizeCoachResponse(coach), nil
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

func decodeCoachJSON(content string) (AICoachResponse, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			content = content[start : end+1]
		}
	}

	var coach AICoachResponse
	if err := json.Unmarshal([]byte(content), &coach); err != nil {
		repaired := escapeJSONControlCharsInStrings(content)
		if repairErr := json.Unmarshal([]byte(repaired), &coach); repairErr == nil {
			return coach, nil
		}
		return AICoachResponse{}, fmt.Errorf("decode ai coach json: %w", err)
	}

	return coach, nil
}

func escapeJSONControlCharsInStrings(content string) string {
	var builder strings.Builder
	builder.Grow(len(content))

	inString := false
	escaped := false
	for _, char := range content {
		if !inString {
			builder.WriteRune(char)
			if char == '"' {
				inString = true
			}
			continue
		}

		if escaped {
			builder.WriteRune(char)
			escaped = false
			continue
		}

		switch char {
		case '\\':
			builder.WriteRune(char)
			escaped = true
		case '"':
			builder.WriteRune(char)
			inString = false
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if char < 0x20 {
				builder.WriteString(fmt.Sprintf(`\u%04x`, char))
			} else {
				builder.WriteRune(char)
			}
		}
	}

	return builder.String()
}

func sanitizeCoachResponse(coach AICoachResponse) AICoachResponse {
	insights := make([]AIInsight, 0, min(len(coach.Insights), 1))
	for _, insight := range coach.Insights {
		insight.Title = trimToLength(strings.TrimSpace(insight.Title), 80)
		insight.Insight = trimToLength(strings.TrimSpace(insight.Insight), 280)
		insight.Evidence = trimToLength(strings.TrimSpace(insight.Evidence), 220)
		insight.Confidence = clampInt(insight.Confidence, 0, 100)
		if insight.Title == "" || insight.Insight == "" || insight.Evidence == "" {
			continue
		}
		insights = append(insights, insight)
		if len(insights) == 1 {
			break
		}
	}

	recommendations := make([]AnalysisRecommendation, 0, min(len(coach.Recommendations), 1))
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
		if len(recommendations) == 1 {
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
