package codeforces

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://codeforces.com/api"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}

	return &Client{
		baseURL:    defaultBaseURL,
		httpClient: httpClient,
	}
}

func (c *Client) FetchProfile(ctx context.Context, handle string) (*Profile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codeforces handle is required")
	}

	user, userPayload, err := c.fetchUserInfo(ctx, handle)
	if err != nil {
		return nil, err
	}

	submissions, statusPayload, err := c.fetchUserStatus(ctx, handle)
	if err != nil {
		return nil, err
	}

	ratingHistory, ratingPayload, err := c.fetchUserRating(ctx, handle)
	if err != nil {
		return nil, err
	}

	problems, problemsetPayload, err := c.fetchProblemset(ctx)
	if err != nil {
		return nil, err
	}

	problemByExternalID := make(map[string]Problem, len(problems))
	for _, problem := range problems {
		externalID := problem.ExternalID()
		if externalID == "" {
			continue
		}
		problemByExternalID[externalID] = problem
	}

	normalizedSubmissions := make([]Submission, 0, len(submissions))
	for _, submission := range submissions {
		normalized := Submission{
			ID:                  submission.ID,
			ContestID:           submission.Problem.ContestID,
			ProblemIndex:        submission.Problem.Index,
			ProblemName:         submission.Problem.Name,
			Verdict:             submission.Verdict,
			ProgrammingLanguage: submission.ProgrammingLanguage,
			CreationTimeSeconds: submission.CreationTimeSeconds,
			ProblemRating:       submission.Problem.Rating,
			Tags:                append([]string(nil), submission.Problem.Tags...),
		}

		externalID := normalized.ProblemExternalID()
		if lookup, ok := problemByExternalID[externalID]; ok {
			if normalized.ProblemName == "" {
				normalized.ProblemName = lookup.Name
			}
			if normalized.ProblemRating == nil {
				normalized.ProblemRating = lookup.Rating
			}
			if len(normalized.Tags) == 0 {
				normalized.Tags = append([]string(nil), lookup.Tags...)
			}
		}

		normalizedSubmissions = append(normalizedSubmissions, normalized)
	}

	rawPayload, err := json.Marshal(map[string]json.RawMessage{
		"userInfo":    userPayload,
		"userStatus":  statusPayload,
		"userRating":  ratingPayload,
		"problemset":  problemsetPayload,
		"syncedAtUtc": json.RawMessage(fmt.Sprintf("\"%s\"", time.Now().UTC().Format(time.RFC3339))),
	})
	if err != nil {
		return nil, fmt.Errorf("encode codeforces sync payload: %w", err)
	}

	return &Profile{
		Handle:        handle,
		DisplayName:   composeDisplayName(user.FirstName, user.LastName, user.Handle),
		Rank:          user.Rank,
		MaxRank:       user.MaxRank,
		Rating:        user.Rating,
		MaxRating:     user.MaxRating,
		Contribution:  user.Contribution,
		FriendOfCount: user.FriendOfCount,
		Submissions:   normalizedSubmissions,
		RatingHistory: ratingHistory,
		Problems:      problemByExternalID,
		RawPayload:    rawPayload,
	}, nil
}

func (c *Client) fetchUserInfo(ctx context.Context, handle string) (*userInfo, json.RawMessage, error) {
	payload, err := c.doGET(ctx, "/user.info", map[string]string{"handles": handle})
	if err != nil {
		return nil, nil, err
	}

	var users []userInfo
	if err := json.Unmarshal(payload, &users); err != nil {
		return nil, nil, fmt.Errorf("decode codeforces user.info: %w", err)
	}
	if len(users) == 0 {
		return nil, nil, ErrProfileNotFound
	}

	return &users[0], payload, nil
}

func (c *Client) fetchUserStatus(ctx context.Context, handle string) ([]userStatusSubmission, json.RawMessage, error) {
	payload, err := c.doGET(ctx, "/user.status", map[string]string{
		"handle": handle,
		"from":   "1",
		"count":  "10000",
	})
	if err != nil {
		return nil, nil, err
	}

	var submissions []userStatusSubmission
	if err := json.Unmarshal(payload, &submissions); err != nil {
		return nil, nil, fmt.Errorf("decode codeforces user.status: %w", err)
	}

	return submissions, payload, nil
}

func (c *Client) fetchUserRating(ctx context.Context, handle string) ([]RatingChange, json.RawMessage, error) {
	payload, err := c.doGET(ctx, "/user.rating", map[string]string{"handle": handle})
	if err != nil {
		return nil, nil, err
	}

	var history []RatingChange
	if err := json.Unmarshal(payload, &history); err != nil {
		return nil, nil, fmt.Errorf("decode codeforces user.rating: %w", err)
	}

	return history, payload, nil
}

func (c *Client) fetchProblemset(ctx context.Context) ([]Problem, json.RawMessage, error) {
	payload, err := c.doGET(ctx, "/problemset.problems", map[string]string{})
	if err != nil {
		return nil, nil, err
	}

	var parsed problemsetResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, nil, fmt.Errorf("decode codeforces problemset.problems: %w", err)
	}

	return parsed.Problems, payload, nil
}

func (c *Client) doGET(ctx context.Context, path string, query map[string]string) (json.RawMessage, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("build codeforces url: %w", err)
	}

	params := u.Query()
	for key, value := range query {
		params.Set(key, value)
	}
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build codeforces request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cp-journey-analyzer/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch codeforces data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read codeforces response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("codeforces request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var envelope apiResponseEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode codeforces envelope: %w", err)
	}

	if envelope.Status != "OK" {
		if strings.Contains(strings.ToLower(envelope.Comment), "not found") {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("codeforces api error: %s", envelope.Comment)
	}

	return envelope.Result, nil
}
