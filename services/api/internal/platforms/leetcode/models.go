package leetcode

import "encoding/json"

type Profile struct {
	Username            string
	DisplayName         string
	AvatarURL           string
	Ranking             *int
	Reputation          *int
	TotalSolved         int
	EasySolved          int
	MediumSolved        int
	HardSolved          int
	TopicStats          []TopicStat
	LanguageStats       []LanguageStat
	Badges              []Badge
	ContestRanking      *ContestRanking
	ContestHistory      []ContestHistoryPoint
	UserCalendar        *UserCalendar
	RecentSubmissions   []RecentSubmission
	AcceptedSubmissions []RecentSubmission
	RawPayload          json.RawMessage
}

type TopicStat struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Solved   int    `json:"solved"`
}

type LanguageStat struct {
	Language string `json:"language"`
	Solved   int    `json:"solved"`
}

type Badge struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type ContestRanking struct {
	AttendedContests int     `json:"attendedContests"`
	Rating           float64 `json:"rating"`
	GlobalRanking    int     `json:"globalRanking"`
	TopPercentage    float64 `json:"topPercentage"`
}

type UserCalendar struct {
	Streak             int    `json:"streak"`
	TotalActiveDays    int    `json:"totalActiveDays"`
	ActiveYears        []int  `json:"activeYears"`
	SubmissionCalendar string `json:"submissionCalendar"`
}

type ContestHistoryPoint struct {
	ContestID      string  `json:"contestId"`
	ContestName    string  `json:"contestName"`
	Rank           int     `json:"rank"`
	Rating         float64 `json:"rating"`
	RatedAtUnix    int64   `json:"ratedAtUnix"`
	ProblemsSolved int     `json:"problemsSolved"`
	TotalProblems  int     `json:"totalProblems"`
}

type RecentSubmission struct {
	ID            string
	Title         string
	TitleSlug     string
	StatusDisplay string
	Language      string
	Timestamp     int64
	Difficulty    string
	TopicTags     []TopicTag
}

type TopicTag struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type graphQLResponse struct {
	Data   graphQLData    `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLData struct {
	MatchedUser                  *matchedUser                  `json:"matchedUser"`
	UserContestRanking           *userContestRanking           `json:"userContestRanking"`
	UserContestHistory           []contestHistoryRaw           `json:"userContestRankingHistory"`
	RecentSubmissionList         []recentSubmissionRaw         `json:"recentSubmissionList"`
	RecentAcceptedSubmissionList []recentAcceptedSubmissionRaw `json:"recentAcSubmissionList"`
	Question                     *questionRaw                  `json:"question"`
}

type matchedUser struct {
	Username             string                 `json:"username"`
	Profile              userProfile            `json:"profile"`
	SubmitStatsGlobal    submitStatsGlobal      `json:"submitStatsGlobal"`
	LanguageProblemCount []languageProblemCount `json:"languageProblemCount"`
	TagProblemCounts     tagProblemCounts       `json:"tagProblemCounts"`
	Badges               []badgeRaw             `json:"badges"`
	UserCalendar         *userCalendarRaw       `json:"userCalendar"`
}

type userProfile struct {
	RealName   string `json:"realName"`
	UserAvatar string `json:"userAvatar"`
	Ranking    *int   `json:"ranking"`
	Reputation *int   `json:"reputation"`
}

type submitStatsGlobal struct {
	ACSubmissionNum []acSubmissionCount `json:"acSubmissionNum"`
}

type acSubmissionCount struct {
	Difficulty  string `json:"difficulty"`
	Count       int    `json:"count"`
	Submissions int    `json:"submissions"`
}

type languageProblemCount struct {
	LanguageName   string `json:"languageName"`
	ProblemsSolved int    `json:"problemsSolved"`
}

type tagProblemCounts struct {
	Fundamental  []tagProblemCount `json:"fundamental"`
	Intermediate []tagProblemCount `json:"intermediate"`
	Advanced     []tagProblemCount `json:"advanced"`
}

type tagProblemCount struct {
	TagName        string `json:"tagName"`
	TagSlug        string `json:"tagSlug"`
	ProblemsSolved int    `json:"problemsSolved"`
}

type badgeRaw struct {
	DisplayName string `json:"displayName"`
	Icon        string `json:"icon"`
}

type userContestRanking struct {
	AttendedContestsCount int     `json:"attendedContestsCount"`
	Rating                float64 `json:"rating"`
	GlobalRanking         int     `json:"globalRanking"`
	TopPercentage         float64 `json:"topPercentage"`
}

type userCalendarRaw struct {
	Streak             int    `json:"streak"`
	TotalActiveDays    int    `json:"totalActiveDays"`
	ActiveYears        []int  `json:"activeYears"`
	SubmissionCalendar string `json:"submissionCalendar"`
}

type contestHistoryRaw struct {
	Attended            bool              `json:"attended"`
	TrendDirection      string            `json:"trendDirection"`
	ProblemsSolved      int               `json:"problemsSolved"`
	TotalProblems       int               `json:"totalProblems"`
	FinishTimeInSeconds int               `json:"finishTimeInSeconds"`
	Rating              float64           `json:"rating"`
	Ranking             int               `json:"ranking"`
	Contest             contestHistoryRef `json:"contest"`
}

type contestHistoryRef struct {
	Title     string `json:"title"`
	StartTime int64  `json:"startTime"`
}

type recentSubmissionRaw struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	TitleSlug     string `json:"titleSlug"`
	Timestamp     string `json:"timestamp"`
	StatusDisplay string `json:"statusDisplay"`
	Lang          string `json:"lang"`
}

type recentAcceptedSubmissionRaw struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	TitleSlug string `json:"titleSlug"`
	Timestamp string `json:"timestamp"`
}

type questionRaw struct {
	QuestionID string        `json:"questionId"`
	Title      string        `json:"title"`
	TitleSlug  string        `json:"titleSlug"`
	Difficulty string        `json:"difficulty"`
	TopicTags  []topicTagRaw `json:"topicTags"`
}

type topicTagRaw struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}
