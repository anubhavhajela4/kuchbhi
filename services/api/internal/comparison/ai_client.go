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

func (provider *AICoachProvider) GenerateComparisonInsights(ctx context.Context, comp *ComparisonResponse) (*AIComparisonResponse, error) {
	if provider == nil || provider.apiKey == "" {
		return nil, fmt.Errorf("openrouter api key is not configured")
	}

	payload, err := json.Marshal(comp)
	if err != nil {
		return nil, fmt.Errorf("marshal comparison payload: %w", err)
	}

	requestBody, err := json.Marshal(map[string]interface{}{
		"model":           provider.model,
		"temperature":     0.3,
		"max_tokens":      1500,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{
				"role": "system",
				"content": `You are an expert competitive programming and DSA coach.
Your task is to analyze a head-to-head comparison between two programmers (User A and User B) based on the provided JSON payload.
You must return valid JSON only. Do not use markdown blocks.

Required JSON format:
{
  "insights": [
    {
      "title": "Short title of insight",
      "insight": "Detailed insight comparing the two users (max 150 chars)",
      "evidence": "Data point supporting the insight",
      "confidence": 90
    }
  ],
  "metricExplanations": {
    "Total Solved": "Explanation of why User A or B won this metric based on data",
    "Consistency": "Explanation of the consistency metric winner"
  },
  "narrative": "A 2-3 sentence summary of the overall comparison, declaring the strengths of each and the ultimate winner."
}

Rules:
- Generate exactly 3 'insights'.
- Generate up to 5 'metricExplanations' mapping metric names to a 1-sentence explanation of the matchup.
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
