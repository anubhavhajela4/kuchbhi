package analysis

type TagCount struct {
	Tag         string `json:"tag"`
	SolvedCount int    `json:"solvedCount"`
}

type CodeforcesTagsResponse struct {
	Platform          string     `json:"platform"`
	TotalSolved       int        `json:"totalSolved"`
	DistinctTagCount  int        `json:"distinctTagCount"`
	TagDistribution   []TagCount `json:"tagDistribution"`
}

type SolvedProblem struct {
	ExternalID string   `json:"externalId"`
	Title      string   `json:"title"`
	URL        string   `json:"url"`
	Rating     *int     `json:"rating"`
	Tags       []string `json:"tags"`
	SolvedAt   string   `json:"solvedAt"`
}

type SolvedProblemFilters struct {
	Tag       string
	RatingMin *int
	RatingMax *int
	Limit     int
	Offset    int
	Sort      string
}

type CodeforcesSolvedProblemsResponse struct {
	Platform string          `json:"platform"`
	Total    int             `json:"total"`
	Items    []SolvedProblem `json:"items"`
}

type Summary struct {
	ConsistencyScore      int      `json:"consistencyScore"`
	StrongTopics          []string `json:"strongTopics"`
	WeakTopics            []string `json:"weakTopics"`
	RecommendedDifficulty string   `json:"recommendedDifficulty"`
}

type CodeforcesSummaryResponse struct {
	Platform              string     `json:"platform"`
	TotalSolved           int        `json:"totalSolved"`
	Accepted30Days        int        `json:"accepted30Days"`
	Submissions30Days     int        `json:"submissions30Days"`
	ActiveDays7           int        `json:"activeDays7"`
	CurrentRating         *int       `json:"currentRating"`
	RatingChange90Days    int        `json:"ratingChange90Days"`
	StrongTopics          []TagCount `json:"strongTopics"`
	WeakTopics            []TagCount `json:"weakTopics"`
	RecommendedDifficulty string     `json:"recommendedDifficulty"`
}
