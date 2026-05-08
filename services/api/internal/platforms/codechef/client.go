package codechef

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	profileBaseURL = "https://www.codechef.com/users"
	recentBaseURL  = "https://www.codechef.com/recent/user"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

type Profile struct {
	Handle              string `json:"handle"`
	Rating              int    `json:"rating"`
	HighestRating       int    `json:"highestRating"`
	GlobalRank          int    `json:"globalRank"`
	CountryRank         int    `json:"countryRank"`
	TotalProblemsSolved int    `json:"totalProblemsSolved"`
}

type RecentActivityPage struct {
	Handle   string              `json:"handle"`
	Page     int                 `json:"page"`
	MaxPage  int                 `json:"maxPage"`
	NextPage int                 `json:"nextPage"`
	PrevPage int                 `json:"prevPage"`
	Entries  []RecentActivityRow `json:"entries"`
}

type RecentActivityRow struct {
	Time        string `json:"time"`
	Problem     string `json:"problem"`
	ProblemURL  string `json:"problemUrl"`
	Verdict     string `json:"verdict"`
	Score       string `json:"score,omitempty"`
	Language    string `json:"language"`
	SolutionURL string `json:"solutionUrl,omitempty"`
}

func (c *Client) GetProfile(ctx context.Context, handle string) (*Profile, error) {
	if strings.TrimSpace(handle) == "" {
		return nil, fmt.Errorf("handle is required")
	}

	endpoint := fmt.Sprintf("%s/%s", profileBaseURL, url.PathEscape(handle))
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	return parseProfilePage(handle, string(body))
}

func (c *Client) GetRecentActivity(ctx context.Context, handle string, page int) (*RecentActivityPage, error) {
	if strings.TrimSpace(handle) == "" {
		return nil, fmt.Errorf("handle is required")
	}
	if page <= 0 {
		page = 1
	}

	endpoint := fmt.Sprintf("%s?page=%d&user_handle=%s", recentBaseURL, page, url.QueryEscape(handle))
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var payload struct {
		MaxPage int    `json:"max_page"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode recent activity payload: %w", err)
	}

	entries, err := parseRecentActivityRows(payload.Content)
	if err != nil {
		return nil, err
	}

	result := &RecentActivityPage{
		Handle:  handle,
		Page:    page,
		MaxPage: payload.MaxPage,
		Entries: entries,
	}
	if page < payload.MaxPage {
		result.NextPage = page + 1
	}
	if page > 1 {
		result.PrevPage = page - 1
	}

	return result, nil
}

func (c *Client) get(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Accept", "application/json, text/html;q=0.9, */*;q=0.8")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request codechef endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("codechef api error (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	return body, nil
}

func parseProfilePage(handle, body string) (*Profile, error) {
	profile := &Profile{Handle: handle}

	if match := regexp.MustCompile(`(?s)<div id="rating-block-all">.*?<div class="rating-number">\s*([0-9]+)`).FindStringSubmatch(body); len(match) > 1 {
		profile.Rating = mustAtoi(match[1])
	}

	if match := regexp.MustCompile(`Highest Rating\s*([0-9]+)`).FindStringSubmatch(body); len(match) > 1 {
		profile.HighestRating = mustAtoi(match[1])
	}

	if matches := regexp.MustCompile(`(?s)<div class="rating-ranks">.*?<strong>\s*([0-9]+)\s*</strong>\s*Global Rank.*?<strong>\s*([0-9]+)\s*</strong>\s*Country Rank`).FindStringSubmatch(body); len(matches) > 2 {
		profile.GlobalRank = mustAtoi(matches[1])
		profile.CountryRank = mustAtoi(matches[2])
	}

	if match := regexp.MustCompile(`Total Problems Solved:\s*([0-9]+)`).FindStringSubmatch(body); len(match) > 1 {
		profile.TotalProblemsSolved = mustAtoi(match[1])
	}

	return profile, nil
}

func parseRecentActivityRows(content string) ([]RecentActivityRow, error) {
	rowRe := regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	rows := rowRe.FindAllStringSubmatch(content, -1)
	entries := make([]RecentActivityRow, 0, len(rows))

	tdTitleRe := regexp.MustCompile(`title='([^']*)'`)
	problemRe := regexp.MustCompile(`title='([^']*)'><a href='([^']+)'`)
	verdictRe := regexp.MustCompile(`(?s)<span title='([^']+)'style='display:`)
	solutionRe := regexp.MustCompile(`href='(/viewsolution/[^']+)'`)

	for _, row := range rows {
		if strings.Contains(row[1], "<th") {
			continue
		}

		titles := tdTitleRe.FindAllStringSubmatch(row[1], -1)
		if len(titles) < 4 {
			continue
		}

		problemMatch := problemRe.FindStringSubmatch(row[1])
		if len(problemMatch) < 3 {
			continue
		}

		verdictMatch := verdictRe.FindStringSubmatch(row[1])
		solutionMatch := solutionRe.FindStringSubmatch(row[1])

		entry := RecentActivityRow{
			Time:       titles[0][1],
			Problem:    problemMatch[1],
			ProblemURL: problemMatch[2],
			Score:      titles[2][1],
			Language:   titles[3][1],
		}
		if len(verdictMatch) > 1 {
			entry.Verdict = verdictMatch[1]
		}
		if len(solutionMatch) > 1 {
			entry.SolutionURL = solutionMatch[1]
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func mustAtoi(value string) int {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}

	return number
}
