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

	payload, err := c.doGraphQL(ctx, profileQuery, map[string]any{
		"username":      handle,
		"recentLimit":   50,
		"acceptedLimit": 1000,
	})
	if err != nil {
		return nil, err
	}

	profile, err := normalizeProfile(payload)
	if err != nil {
		return nil, err
	}

	if err := c.enrichRecentSubmissions(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (c *Client) enrichRecentSubmissions(ctx context.Context, profile *Profile) error {
	questionCache := make(map[string]*questionRaw)

	for index := range profile.RecentSubmissions {
		submission := &profile.RecentSubmissions[index]
		if submission.TitleSlug == "" {
			continue
		}

		question, ok := questionCache[submission.TitleSlug]
		if !ok {
			var err error
			question, err = c.fetchQuestion(ctx, submission.TitleSlug)
			if err != nil {
				return err
			}

			questionCache[submission.TitleSlug] = question
		}

		if question == nil {
			continue
		}

		submission.Difficulty = question.Difficulty
		submission.TopicTags = normalizeTopicTags(question.TopicTags)
	}

	return nil
}

func (c *Client) fetchQuestion(ctx context.Context, titleSlug string) (*questionRaw, error) {
	payload, err := c.doGraphQL(ctx, questionQuery, map[string]any{
		"titleSlug": titleSlug,
	})
	if err != nil {
		return nil, err
	}

	var response graphQLResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return nil, fmt.Errorf("decode leetcode question response: %w", err)
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("leetcode question graphql error: %s", response.Errors[0].Message)
	}

	return response.Data.Question, nil
}

func (c *Client) doGraphQL(ctx context.Context, query string, variables map[string]any) ([]byte, error) {
	body, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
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

	return payload, nil
}
