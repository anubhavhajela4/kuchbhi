package codeforces

import "encoding/json"

type Profile struct {
	Handle        string
	DisplayName   string
	AvatarURL     string
	Rank          string
	MaxRank       string
	Rating        *int
	MaxRating     *int
	Contribution  *int
	FriendOfCount *int
	Submissions   []Submission
	RatingHistory []RatingChange
	Problems      map[string]Problem
	RawPayload    json.RawMessage
}

type Submission struct {
	ID                  int64
	ContestID           int
	ProblemIndex        string
	ProblemName         string
	Verdict             string
	ProgrammingLanguage string
	CreationTimeSeconds int64
	ProblemRating       *int
	Tags                []string
}

type RatingChange struct {
	ContestID               int    `json:"contestId"`
	ContestName             string `json:"contestName"`
	Rank                    int    `json:"rank"`
	OldRating               int    `json:"oldRating"`
	NewRating               int    `json:"newRating"`
	RatingUpdateTimeSeconds int64  `json:"ratingUpdateTimeSeconds"`
}

type Problem struct {
	ContestID int      `json:"contestId"`
	Index     string   `json:"index"`
	Name      string   `json:"name"`
	Rating    *int     `json:"rating"`
	Tags      []string `json:"tags"`
}

type userInfo struct {
	Handle        string `json:"handle"`
	FirstName     string `json:"firstName"`
	LastName      string `json:"lastName"`
	Avatar        string `json:"avatar"`
	TitlePhoto    string `json:"titlePhoto"`
	Rank          string `json:"rank"`
	MaxRank       string `json:"maxRank"`
	Rating        *int   `json:"rating"`
	MaxRating     *int   `json:"maxRating"`
	Contribution  *int   `json:"contribution"`
	FriendOfCount *int   `json:"friendOfCount"`
}

type userStatusSubmission struct {
	ID                  int64   `json:"id"`
	Verdict             string  `json:"verdict"`
	ProgrammingLanguage string  `json:"programmingLanguage"`
	CreationTimeSeconds int64   `json:"creationTimeSeconds"`
	ContestID           int     `json:"contestId"`
	Problem             Problem `json:"problem"`
}

type problemsetResponse struct {
	Problems []Problem `json:"problems"`
}

type apiResponseEnvelope struct {
	Status  string          `json:"status"`
	Comment string          `json:"comment"`
	Result  json.RawMessage `json:"result"`
}

func (p Problem) ExternalID() string {
	if p.ContestID <= 0 || p.Index == "" {
		return ""
	}
	return problemExternalID(p.ContestID, p.Index)
}

func (s Submission) ProblemExternalID() string {
	if s.ContestID <= 0 || s.ProblemIndex == "" {
		return ""
	}
	return problemExternalID(s.ContestID, s.ProblemIndex)
}
