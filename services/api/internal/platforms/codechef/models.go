package codechef

import "encoding/json"

type Profile struct {
	Handle                string
	DisplayName           string
	Country               string
	StudentOrProfessional string
	Organization          string
	Rating                *int
	HighestRating         *int
	Division              string
	Stars                 int
	GlobalRank            *int
	CountryRank           *int
	DSARating             *int
	DSAHighestRating      *int
	TotalSolved           int
	ContestCount          int
	SolvedProblems        []Problem
	RatingHistory         []RatingChange
	RecentSubmissions     []RecentSubmission
	Badges                []Badge
	ActivityHeatmap       []ActivityDay
	Warnings              []string
	RawPayload            json.RawMessage
}

type Problem struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	ContestName string `json:"contestName"`
	Category    string `json:"category"`
	Rating      *int   `json:"rating,omitempty"`
}

type RatingChange struct {
	ContestID   string `json:"contestId"`
	ContestName string `json:"contestName"`
	Rank        int    `json:"rank"`
	OldRating   int    `json:"oldRating"`
	NewRating   int    `json:"newRating"`
	RatedAtUnix int64  `json:"ratedAtUnix"`
}

type RecentSubmission struct {
	ID              string `json:"id"`
	ProblemCode     string `json:"problemCode"`
	ProblemName     string `json:"problemName"`
	ContestCode     string `json:"contestCode"`
	ProblemRating   *int   `json:"problemRating,omitempty"`
	Verdict         string `json:"verdict"`
	Language        string `json:"language"`
	Score           string `json:"score"`
	SubmittedAtUnix int64  `json:"submittedAtUnix"`
}

type Badge struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type ActivityDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
