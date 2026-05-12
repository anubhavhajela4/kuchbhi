package sync

import "github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"

type LeetCodeSyncResult struct {
	Profile                 profiles.ConnectedProfile `json:"profile"`
	TotalSolved             int                       `json:"totalSolved"`
	EasySolved              int                       `json:"easySolved"`
	MediumSolved            int                       `json:"mediumSolved"`
	HardSolved              int                       `json:"hardSolved"`
	TopicCount              int                       `json:"topicCount"`
	LanguageCount           int                       `json:"languageCount"`
	RecentSubmissionsStored int                       `json:"recentSubmissionsStored"`
	RatingEventsStored      int                       `json:"ratingEventsStored"`
	RecentProblemsEnriched  int                       `json:"recentProblemsEnriched"`
	Window7Days             ActivityWindow            `json:"window7Days"`
	Window30Days            ActivityWindow            `json:"window30Days"`
}

type CodeforcesSyncResult struct {
	Profile             profiles.ConnectedProfile `json:"profile"`
	TotalSolved         int                       `json:"totalSolved"`
	EasySolved          int                       `json:"easySolved"`
	MediumSolved        int                       `json:"mediumSolved"`
	HardSolved          int                       `json:"hardSolved"`
	TagCount            int                       `json:"tagCount"`
	SubmissionsStored   int                       `json:"submissionsStored"`
	RatingEventsStored  int                       `json:"ratingEventsStored"`
	SolvedProblemsCount int                       `json:"solvedProblemsCount"`
	Window7Days         ActivityWindow            `json:"window7Days"`
	Window30Days        ActivityWindow            `json:"window30Days"`
}

type CodeChefSyncResult struct {
	Profile                 profiles.ConnectedProfile `json:"profile"`
	TotalSolved             int                       `json:"totalSolved"`
	EasySolved              int                       `json:"easySolved"`
	MediumSolved            int                       `json:"mediumSolved"`
	HardSolved              int                       `json:"hardSolved"`
	ContestCount            int                       `json:"contestCount"`
	TopicCount              int                       `json:"topicCount"`
	LanguageCount           int                       `json:"languageCount"`
	SolvedProblemsStored    int                       `json:"solvedProblemsStored"`
	RecentSubmissionsStored int                       `json:"recentSubmissionsStored"`
	RatingEventsStored      int                       `json:"ratingEventsStored"`
	BadgesStored            int                       `json:"badgesStored"`
	Window7Days             ActivityWindow            `json:"window7Days"`
	Window30Days            ActivityWindow            `json:"window30Days"`
	Warnings                []string                  `json:"warnings,omitempty"`
}

type ActivitySummary struct {
	TopicDistribution      []TopicDistributionPoint `json:"topicDistribution"`
	DifficultyDistribution map[string]int           `json:"difficultyDistribution"`
	RecentProblemDetails   []RecentProblemDetail    `json:"recentProblemDetails"`
	Window7Days            ActivityWindow           `json:"window7Days"`
	Window30Days           ActivityWindow           `json:"window30Days"`
	DataNotes              []string                 `json:"dataNotes"`
}

type TopicDistributionPoint struct {
	Category string  `json:"category"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
	Solved   int     `json:"solved"`
	Share    float64 `json:"share"`
}

type RecentProblemDetail struct {
	Title         string   `json:"title"`
	TitleSlug     string   `json:"titleSlug"`
	StatusDisplay string   `json:"statusDisplay"`
	Language      string   `json:"language"`
	Difficulty    string   `json:"difficulty"`
	TopicTags     []string `json:"topicTags"`
	SubmittedAt   string   `json:"submittedAt"`
}

type ActivityWindow struct {
	Days                 int             `json:"days"`
	Submissions          int             `json:"submissions"`
	AcceptedSubmissions  int             `json:"acceptedSubmissions"`
	ActiveDays           int             `json:"activeDays"`
	AverageAcceptedDaily float64         `json:"averageAcceptedDaily"`
	CurrentStreakDays    int             `json:"currentStreakDays"`
	DailyActivity        []DailyActivity `json:"dailyActivity"`
}

type DailyActivity struct {
	Date      string `json:"date"`
	Submitted int    `json:"submitted"`
	Accepted  int    `json:"accepted"`
}
