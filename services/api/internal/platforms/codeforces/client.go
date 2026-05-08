package codeforces

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://codeforces.com/api"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// UserInfo represents a Codeforces user's profile information.
type UserInfo struct {
	Handle        string `json:"handle"`
	Email         string `json:"email,omitempty"`
	FirstName     string `json:"firstName,omitempty"`
	LastName      string `json:"lastName,omitempty"`
	Country       string `json:"country,omitempty"`
	City          string `json:"city,omitempty"`
	Organization  string `json:"organization,omitempty"`
	Contribution  int    `json:"contribution"`
	Rank          string `json:"rank"`
	Rating        int    `json:"rating"`
	MaxRank       string `json:"maxRank"`
	MaxRating     int    `json:"maxRating"`
	FriendOfCount int    `json:"friendOfCount"`
	Avatar        string `json:"avatar"`
	TitlePhoto    string `json:"titlePhoto"`
	LastOnlineTime int64  `json:"lastOnlineTime"`
	RegistrationTime int64 `json:"registrationTime"`
}

// Submission represents a single submission.
type Submission struct {
	ID              int64  `json:"id"`
	ContestID       int    `json:"contestId"`
	CreationTime    int64  `json:"creationTime"`
	RelativeTime    int64  `json:"relativeTime"`
	Problem         Problem `json:"problem"`
	Author          Author  `json:"author"`
	ProgrammingLanguage string `json:"programmingLanguage"`
	Verdict         string `json:"verdict"`
	Testset         string `json:"testset"`
	PassedTestCount int    `json:"passedTestCount"`
	TimeConsumedMillis int `json:"timeConsumedMillis"`
	MemoryUsedBytes int64  `json:"memoryUsedBytes"`
}

// Problem represents a problem from Codeforces.
type Problem struct {
	ContestID       int      `json:"contestId"`
	ProblemsetName  string   `json:"problemsetName,omitempty"`
	Index           string   `json:"index"`
	Name            string   `json:"name"`
	Type            string   `json:"type"`
	Points          float64  `json:"points,omitempty"`
	Rating          int      `json:"rating,omitempty"`
	Tags            []string `json:"tags"`
}

// Author represents submission author info.
type Author struct {
	ContestID int    `json:"contestId,omitempty"`
	Members   []struct {
		Handle string `json:"handle"`
		Name   string `json:"name,omitempty"`
	} `json:"members"`
	Participanttype string `json:"participantType"`
}

// RatingChange represents a rating change after a contest.
type RatingChange struct {
	ContestID       int    `json:"contestId"`
	ContestName     string `json:"contestName"`
	Handle          string `json:"handle"`
	Rank            int    `json:"rank"`
	RatingUpdateTime int64  `json:"ratingUpdateTime"`
	OldRating       int    `json:"oldRating"`
	NewRating       int    `json:"newRating"`
}

type apiResponse struct {
	Status string          `json:"status"`
	Result json.RawMessage `json:"result"`
	Comment string         `json:"comment,omitempty"`
}

// GetUser fetches user information from Codeforces API.
func (c *Client) GetUser(handle string) (*UserInfo, error) {
	url := fmt.Sprintf("%s/user.info?handles=%s", baseURL, handle)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("codeforces api error (status %d): %s", resp.StatusCode, string(body))
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "OK" {
		return nil, fmt.Errorf("api returned status: %s, comment: %s", apiResp.Status, apiResp.Comment)
	}

	var users []UserInfo
	if err := json.Unmarshal(apiResp.Result, &users); err != nil {
		return nil, fmt.Errorf("failed to unmarshal users: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return &users[0], nil
}

// GetSubmissions fetches recent submissions from a user.
func (c *Client) GetSubmissions(handle string, count int) ([]Submission, error) {
	if count <= 0 {
		count = 100
	}
	if count > 100000 {
		count = 100000
	}

	url := fmt.Sprintf("%s/user.status?handle=%s&from=1&count=%d", baseURL, handle, count)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch submissions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("codeforces api error (status %d): %s", resp.StatusCode, string(body))
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "OK" {
		return nil, fmt.Errorf("api returned status: %s, comment: %s", apiResp.Status, apiResp.Comment)
	}

	var submissions []Submission
	if err := json.Unmarshal(apiResp.Result, &submissions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal submissions: %w", err)
	}

	return submissions, nil
}

// GetRatingHistory fetches contest rating history.
func (c *Client) GetRatingHistory(handle string) ([]RatingChange, error) {
	url := fmt.Sprintf("%s/user.ratingHistory?handle=%s", baseURL, handle)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch rating history: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("codeforces api error (status %d): %s", resp.StatusCode, string(body))
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "OK" {
		return nil, fmt.Errorf("api returned status: %s, comment: %s", apiResp.Status, apiResp.Comment)
	}

	var ratingChanges []RatingChange
	if err := json.Unmarshal(apiResp.Result, &ratingChanges); err != nil {
		return nil, fmt.Errorf("failed to unmarshal rating history: %w", err)
	}

	return ratingChanges, nil
}
