package leetcode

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

const defaultEndpoint = "https://leetcode.com/graphql"

type Client struct {
	endpoint   string
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	return &Client{
		endpoint:   defaultEndpoint,
		httpClient: httpClient,
	}
}

func (c *Client) FetchProfile(ctx context.Context, handle string) (*Profile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("leetcode handle is required")
	}

	body, err := json.Marshal(map[string]any{
		"query": profileQuery,
		"variables": map[string]any{
			"username":    handle,
			"recentLimit": 30,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encode leetcode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create leetcode request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", "https://leetcode.com/")
	req.Header.Set("User-Agent", "cp-journey-analyzer/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch leetcode profile: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read leetcode response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("leetcode request failed with status %d: %s", resp.StatusCode, string(payload))
	}

	return normalizeProfile(payload)
}
