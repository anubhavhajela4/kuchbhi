package dashboard

import "github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type Metric struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Detail string `json:"detail"`
}

type RecentActivity struct {
	ID          string `json:"id"`
	Platform    string `json:"platform"`
	Title       string `json:"title"`
	Verdict     string `json:"verdict"`
	SubmittedAt string `json:"submittedAt"`
	Difficulty  string `json:"difficulty"`
	URL         string `json:"url"`
}

type TopicSignal struct {
	Topic  string `json:"topic"`
	Score  int    `json:"score"`
	Reason string `json:"reason"`
}

type DailyPlanItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Platform    string  `json:"platform"`
	Difficulty  string  `json:"difficulty"`
	Reason      string  `json:"reason"`
	CompletedAt *string `json:"completedAt"`
}

type DailyPlan struct {
	FocusTopic string          `json:"focusTopic"`
	Reason     string          `json:"reason"`
	Items      []DailyPlanItem `json:"items"`
}

type RatingPoint struct {
	Label       string `json:"label"`
	Rating      int    `json:"rating"`
	RatedAt     string `json:"ratedAt"`
	ContestName string `json:"contestName"`
}

type ActivityPoint struct {
	Label     string `json:"label"`
	Solved    int    `json:"solved"`
	Attempted int    `json:"attempted"`
}

type PlatformSolved struct {
	Platform      string `json:"platform"`
	Solved        int    `json:"solved"`
	EasySolved    int    `json:"easySolved"`
	MediumSolved  int    `json:"mediumSolved"`
	HardSolved    int    `json:"hardSolved"`
	CurrentRating *int   `json:"currentRating,omitempty"`
	MaxRating     *int   `json:"maxRating,omitempty"`
}

type TopicRadarPoint struct {
	Topic string `json:"topic"`
	Score int    `json:"score"`
}

type CoachInsight struct {
	Greeting   string `json:"greeting"`
	FocusTopic string `json:"focusTopic"`
	Summary    string `json:"summary"`
	Action     string `json:"action"`
}

type Response struct {
	User                    User                        `json:"user"`
	Profiles                []profiles.ConnectedProfile `json:"profiles"`
	Metrics                 []Metric                    `json:"metrics"`
	RecentActivity          []RecentActivity            `json:"recentActivity"`
	StrongTopics            []TopicSignal               `json:"strongTopics"`
	WeakTopics              []TopicSignal               `json:"weakTopics"`
	TodayPlan               DailyPlan                   `json:"todayPlan"`
	RatingHistory           []RatingPoint               `json:"ratingHistory"`
	RatingHistoryByPlatform map[string][]RatingPoint    `json:"ratingHistoryByPlatform"`
	ActivityTrend           []ActivityPoint             `json:"activityTrend"`
	PlatformSolved          []PlatformSolved            `json:"platformSolved"`
	TopicRadar              []TopicRadarPoint           `json:"topicRadar"`
	CoachInsight            CoachInsight                `json:"coachInsight"`
}
