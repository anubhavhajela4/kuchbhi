package comparison

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const openRouterChatCompletionsURL = "https://openrouter.ai/api/v1/chat/completions"

type AICoachProvider struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewAICoachProvider(apiKey string, model string, client *http.Client) *AICoachProvider {
	if client == nil {
		client = &http.Client{Timeout: 100 * time.Second}
	}
	if strings.TrimSpace(model) == "" {
		model = "openrouter/auto:free"
	}

	return &AICoachProvider{
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		httpClient: client,
	}
}

type rawComparisonPayload struct {
	UserA    string           `json:"userA"`
	UserB    string           `json:"userB"`
	Platform string           `json:"platform"`
	MetricsA extractedMetrics `json:"metricsA"`
	MetricsB extractedMetrics `json:"metricsB"`
}

func (provider *AICoachProvider) GenerateComparisonInsights(
	ctx context.Context,
	userA, userB, platform string,
	metricsA, metricsB extractedMetrics,
) (*AIComparisonResponse, error) {
	if provider == nil || provider.apiKey == "" {
		return nil, fmt.Errorf("openrouter api key is not configured")
	}

	payloadRaw := rawComparisonPayload{
		UserA:    userA,
		UserB:    userB,
		Platform: platform,
		MetricsA: metricsA,
		MetricsB: metricsB,
	}

	payload, err := json.Marshal(payloadRaw)
	if err != nil {
		return nil, fmt.Errorf("marshal raw comparison payload: %w", err)
	}

	requestBody, err := json.Marshal(map[string]interface{}{
		"model":           provider.model,
		"temperature":     0.2,
		"max_tokens":      2000,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{
				"role": "system",
				"content": `You are an expert competitive programming scout and DSA coach.
Your task is to write a highly analytical, esports-style player scouting report comparing two programmers (User A and User B) based on their raw coding metrics.
You must return valid JSON only. Do NOT wrap inside markdown. Do NOT use backticks. Do NOT hallucinate. Only analyze actual provided figures.

Analyze their performance and compute the following 7 derived comparison metrics:
1. "Problem Quality Score" (Reward solving difficult problems rather than farming easy ones. Weight: max 30 points)
2. "Contest Power" (Measure actual competitive strength using ratings, participation, etc. Weight: max 30 points)
3. "Efficiency Index" (Distinguish clean problem solving from brute force attempts using acceptance rate. Weight: max 20 points)
4. "Growth Momentum" (Analyze recent improvement trend: Output 'Rising', 'Stable', or 'Declining'. Weight: max 15 points)
5. "Clutch Factor" (Measure ability to outperform expected skill level, e.g. solving harder problems above rating. Weight: max 20 points)
6. "Consistency Index" (Measure regularity, active days distribution over streaks. Weight: max 25 points)
7. "Versatility Score" (Analyze breadth of skills across levels and topics. Weight: max 15 points)

For each of the 7 metrics above, populate a MetricComparison object:
- "metricName": exact name (e.g. "Problem Quality Score")
- "userAValue": a numeric calculated score or index representing User A (e.g., 85.5)
- "userBValue": a numeric calculated score or index representing User B (e.g., 42.0)
- "userAFormatted": a short formatted string or label (e.g., "85/100 (Advanced)" or "Rising")
- "userBFormatted": a short formatted string or label (e.g., "42/100 (Novice)" or "Stable")
- "winner": "A", "B", or "Tie"
- "pointsAwarded": weight allocated to the winner (up to the max weight specified above, tie splits it)
- "explanation": a 1-sentence, highly descriptive esports-scout-style review of why this user won/lost or the comparison details based strictly on raw data.

You must also populate "categoryScores":
- problemSolving: User A and B points (derived from Problem Quality Score winner, max 30)
- contest: User A and B points (derived from Contest Power, max 30)
- consistency: User A and B points (derived from Consistency Index, max 25)
- efficiency: User A and B points (derived from Efficiency Index, max 20)
- learningDepth: User A and B points (derived from Versatility + Clutch, max 35)
- growth: User A and B points (derived from Growth Momentum, max 15)

Required JSON format:
{
  "insights": [
    {
      "title": "Title (e.g. Versatility Clash, Clutch Factor Alert, etc.)",
      "insight": "Analytical scouting comparison of User A vs User B regarding this category (max 150 chars)",
      "evidence": "Concrete metrics comparison supporting this scouting report",
      "confidence": 95
    }
  ],
  "metricComparisons": [
    {
      "metricName": "Problem Quality Score",
      "userAValue": 85.5,
      "userBValue": 42.0,
      "userAFormatted": "85/100 (Advanced)",
      "userBFormatted": "42/100 (Novice)",
      "winner": "A",
      "pointsAwarded": 30,
      "explanation": "Player A focuses on harder problems (Hard: 12), whereas Player B farms easy ones (Easy: 140)."
    }
  ],
  "categoryScores": {
    "problemSolving": { "userA": 30, "userB": 10 },
    "contest": { "userA": 20, "userB": 25 },
    "consistency": { "userA": 15, "userB": 25 },
    "efficiency": { "userA": 20, "userB": 12 },
    "learningDepth": { "userA": 30, "userB": 15 },
    "growth": { "userA": 10, "userB": 15 }
  },
  "narrative": "Detailed Battle Scouting Analysis: A comprehensive, highly detailed paragraph evaluating the tactical strengths and weaknesses of both competitors. Critically outline where each user excels (e.g., speed-solving easy problems, clutch capacity on hard contests, active streak consistency, high efficiency) and where they show vulnerability (e.g., lower acceptance rates, drop in streak regularity, lack of medium/hard breadth). Declare a definitive scouting outcome and justify the overall winner.",
  "winnerHighlights": "A concise 1-2 sentence paragraph stating the absolute best aspects of the winner's performance and why they dominated (e.g., superior contest ratings, highly versatile DSA depth)."
}

Rules:
- Generate exactly 3 'insights'.
- Generate exactly 7 'metricComparisons' for the 7 derived metrics listed.
- Use ONLY the provided payload data. Do not invent rankings.
- 'confidence' must be between 0 and 100.
`,
			},
			{
				"role":    "user",
				"content": string(payload),
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openRouterChatCompletionsURL, bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+provider.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://cp-journey.duckdns.org")
	req.Header.Set("X-OpenRouter-Title", "CP Journey Analyzer Comparison")

	resp, err := provider.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openrouter returned %d: %s", resp.StatusCode, string(body))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned")
	}

	content := strings.TrimSpace(chatResp.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")

	var aiResp AIComparisonResponse
	if err := json.Unmarshal([]byte(content), &aiResp); err != nil {
		return nil, fmt.Errorf("parse json content: %w. Content: %s", err, content)
	}

	return &aiResp, nil
}
