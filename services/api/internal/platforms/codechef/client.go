package codechef

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL           = "https://www.codechef.com"
	maxRecentSubmissionPages = 20
)

type Client struct {
	baseURL                        string
	httpClient                     *http.Client
	problemRatingEnrichmentEnabled bool
}

type problemCatalogResponse struct {
	Status string                `json:"status"`
	Data   []problemCatalogEntry `json:"data"`
}

type problemCatalogEntry struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	DifficultyRating string `json:"difficulty_rating"`
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &Client{
		baseURL:                        defaultBaseURL,
		httpClient:                     httpClient,
		problemRatingEnrichmentEnabled: false,
	}
}

func (c *Client) SetProblemRatingEnrichmentEnabled(enabled bool) {
	c.problemRatingEnrichmentEnabled = enabled
}

func (c *Client) FetchProfile(ctx context.Context, handle string) (*Profile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codechef handle is required")
	}

	profilePayload, err := c.doGET(ctx, "/users/"+url.PathEscape(handle), nil)
	if err != nil {
		return nil, err
	}

	profile, err := normalizeProfilePage(handle, profilePayload)
	if err != nil {
		return nil, err
	}

	recentPageLimit := 1
	if c.problemRatingEnrichmentEnabled {
		recentPageLimit = maxRecentSubmissionPages
	}
	recentSubmissions, recentPayloads, recentWarnings := c.fetchRecentSubmissions(ctx, handle, recentPageLimit)
	profile.RecentSubmissions = recentSubmissions
	profile.Warnings = append(profile.Warnings, recentWarnings...)

	if c.problemRatingEnrichmentEnabled {
		if err := c.enrichProblemRatings(ctx, profile); err != nil {
			profile.Warnings = append(profile.Warnings, err.Error())
		}
	} else if len(profile.SolvedProblems) > 0 || len(profile.RecentSubmissions) > 0 {
		profile.Warnings = append(profile.Warnings, "codechef problem difficulty enrichment is disabled")
	}

	rawPayload, err := json.Marshal(map[string]any{
		"profilePage":     string(profilePayload),
		"activityHeatmap": profile.ActivityHeatmap,
		"problemRatings":  collectProblemRatings(profile),
		"recentUser": func() any {
			if len(recentPayloads) == 0 {
				return nil
			}
			return recentPayloads[0]
		}(),
		"recentUserPages": recentPayloads,
		"warnings":        profile.Warnings,
		"syncedAtUtc":     time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return nil, fmt.Errorf("encode codechef sync payload: %w", err)
	}
	profile.RawPayload = rawPayload

	return profile, nil
}

func (c *Client) fetchRecentSubmissions(ctx context.Context, handle string, maxPages int) ([]RecentSubmission, []string, []string) {
	firstPayload, err := c.fetchRecentSubmissionPage(ctx, handle, 0)
	if err != nil {
		return []RecentSubmission{}, nil, []string{fmt.Sprintf("recent activity fetch failed: %v", err)}
	}

	payloads := []string{string(firstPayload)}
	submissions := []RecentSubmission{}
	warnings := []string{}
	seen := map[string]struct{}{}

	firstSubmissions, err := normalizeRecentSubmissions(firstPayload)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("recent activity page 0 parse failed: %v", err))
	} else {
		submissions = appendUniqueRecentSubmissions(submissions, firstSubmissions, seen)
	}

	pageCount := recentSubmissionPageCount(firstPayload)
	if pageCount <= 0 {
		pageCount = 1
	}
	if maxPages <= 0 {
		maxPages = 1
	}
	if pageCount > maxPages {
		if maxPages > 1 {
			warnings = append(warnings, fmt.Sprintf("codechef recent activity capped at %d of %d pages", maxPages, pageCount))
		}
		pageCount = maxPages
	}

	for page := 1; page < pageCount; page++ {
		payload, err := c.fetchRecentSubmissionPage(ctx, handle, page)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("recent activity page %d fetch failed: %v", page, err))
			continue
		}
		payloads = append(payloads, string(payload))

		pageSubmissions, err := normalizeRecentSubmissions(payload)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("recent activity page %d parse failed: %v", page, err))
			continue
		}
		submissions = appendUniqueRecentSubmissions(submissions, pageSubmissions, seen)
	}

	return submissions, payloads, warnings
}

func (c *Client) fetchRecentSubmissionPage(ctx context.Context, handle string, page int) ([]byte, error) {
	return c.doGET(ctx, "/recent/user", map[string]string{
		"user_handle": handle,
		"page":        fmt.Sprintf("%d", page),
	})
}

func recentSubmissionPageCount(payload []byte) int {
	var response map[string]any
	if err := json.Unmarshal(payload, &response); err != nil {
		return 1
	}
	maxPage := intFromAny(response["max_page"])
	if maxPage <= 0 {
		return 1
	}
	return maxPage
}

func appendUniqueRecentSubmissions(result []RecentSubmission, submissions []RecentSubmission, seen map[string]struct{}) []RecentSubmission {
	for _, submission := range submissions {
		key := recentSubmissionKey(submission)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, submission)
	}

	return result
}

func recentSubmissionKey(submission RecentSubmission) string {
	if submission.ID != "" {
		return "id:" + submission.ID
	}

	parts := []string{
		strings.ToUpper(strings.TrimSpace(submission.ProblemCode)),
		strconv.FormatInt(submission.SubmittedAtUnix, 10),
		strings.ToUpper(strings.TrimSpace(submission.Verdict)),
	}
	key := strings.Join(parts, ":")
	if strings.Trim(key, ":") == "" {
		return ""
	}
	return key
}

func (c *Client) enrichProblemRatings(ctx context.Context, profile *Profile) error {
	codes := collectProblemCodes(profile)
	if len(codes) == 0 {
		return nil
	}

	const maxProblemRatingLookups = 250
	if len(codes) > maxProblemRatingLookups {
		profile.Warnings = append(profile.Warnings, fmt.Sprintf("codechef problem rating enrichment capped at %d of %d problems", maxProblemRatingLookups, len(codes)))
		codes = codes[:maxProblemRatingLookups]
	}

	ratings := make(map[string]int)
	var ratingsMu sync.Mutex
	var firstErr error
	var firstErrMu sync.Mutex

	jobs := make(chan string)
	workerCount := min(6, len(codes))
	var wg sync.WaitGroup
	for worker := 0; worker < workerCount; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for code := range jobs {
				rating, err := c.fetchProblemRating(ctx, code)
				if err != nil {
					firstErrMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					firstErrMu.Unlock()
					continue
				}
				if rating == nil {
					continue
				}

				ratingsMu.Lock()
				ratings[code] = *rating
				ratingsMu.Unlock()
			}
		}()
	}

	for _, code := range codes {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return fmt.Errorf("codechef problem rating enrichment canceled: %w", ctx.Err())
		case jobs <- code:
		}
	}
	close(jobs)
	wg.Wait()

	for index := range profile.SolvedProblems {
		if rating, ok := ratings[strings.ToUpper(profile.SolvedProblems[index].Code)]; ok {
			profile.SolvedProblems[index].Rating = &rating
		}
	}
	for index := range profile.RecentSubmissions {
		if rating, ok := ratings[strings.ToUpper(profile.RecentSubmissions[index].ProblemCode)]; ok {
			profile.RecentSubmissions[index].ProblemRating = &rating
		}
	}

	if firstErr != nil && len(ratings) == 0 {
		return fmt.Errorf("codechef problem rating enrichment failed: %w", firstErr)
	}
	if firstErr != nil {
		profile.Warnings = append(profile.Warnings, fmt.Sprintf("some codechef problem ratings could not be enriched: %v", firstErr))
	}

	return nil
}

func (c *Client) fetchProblemRating(ctx context.Context, code string) (*int, error) {
	payload, err := c.doGET(ctx, "/api/list/problems", map[string]string{
		"limit":  "5",
		"search": code,
	})
	if err != nil {
		return nil, err
	}

	var response problemCatalogResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return nil, fmt.Errorf("decode codechef problem catalog: %w", err)
	}

	code = strings.ToUpper(strings.TrimSpace(code))
	for _, item := range response.Data {
		if strings.ToUpper(strings.TrimSpace(item.Code)) != code {
			continue
		}
		rating := mustAtoi(item.DifficultyRating)
		if rating <= 0 {
			return nil, nil
		}
		return &rating, nil
	}

	return nil, nil
}

func collectProblemCodes(profile *Profile) []string {
	seen := make(map[string]struct{})
	codes := []string{}
	for _, problem := range profile.SolvedProblems {
		code := strings.ToUpper(strings.TrimSpace(problem.Code))
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	for _, submission := range profile.RecentSubmissions {
		code := strings.ToUpper(strings.TrimSpace(submission.ProblemCode))
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}

	return codes
}

func collectProblemRatings(profile *Profile) map[string]int {
	ratings := make(map[string]int)
	for _, problem := range profile.SolvedProblems {
		if problem.Rating == nil {
			continue
		}
		ratings[strings.ToUpper(problem.Code)] = *problem.Rating
	}
	for _, submission := range profile.RecentSubmissions {
		if submission.ProblemRating == nil {
			continue
		}
		ratings[strings.ToUpper(submission.ProblemCode)] = *submission.ProblemRating
	}

	return ratings
}

func (c *Client) doGET(ctx context.Context, path string, query map[string]string) ([]byte, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("build codechef url: %w", err)
	}

	params := u.Query()
	for key, value := range query {
		params.Set(key, value)
	}
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build codechef request: %w", err)
	}
	req.Header.Set("Accept", "text/html,application/json")
	req.Header.Set("User-Agent", "cp-journey-analyzer/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch codechef data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read codechef response: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrProfileNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("codechef request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
