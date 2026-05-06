package platforms

import "context"

type Platform string

const (
	PlatformCodeforces Platform = "codeforces"
	PlatformLeetCode   Platform = "leetcode"
	PlatformCodeChef   Platform = "codechef"
)

type DataConfidence string

const (
	DataConfidenceHigh   DataConfidence = "high"
	DataConfidenceMedium DataConfidence = "medium"
	DataConfidenceLow    DataConfidence = "low"
)

type RawProfile struct {
	Platform Platform
	Handle   string
	Payload  []byte
}

type NormalizedProfile struct {
	Platform       Platform
	Handle         string
	DataConfidence DataConfidence
	Submissions    []NormalizedSubmission
	RatingEvents   []NormalizedRatingEvent
	Warnings       []string
}

type NormalizedSubmission struct {
	ExternalID  string
	ProblemID   string
	Title       string
	Verdict     string
	Language    string
	SubmittedAt int64
	Difficulty  *int
	Tags        []string
}

type NormalizedRatingEvent struct {
	ContestID   string
	ContestName string
	Rank        int
	OldRating   int
	NewRating   int
	RatedAt     int64
}

type Adapter interface {
	FetchProfile(ctx context.Context, handle string) (*RawProfile, error)
	Normalize(ctx context.Context, raw *RawProfile) (*NormalizedProfile, error)
}
