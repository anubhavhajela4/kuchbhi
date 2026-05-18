package comparison

type ComparisonResponse struct {
	UserA             string             `json:"userA"`
	UserB             string             `json:"userB"`
	Platform          string             `json:"platform"`
	CategoryScores    CategoryScores     `json:"categoryScores"`
	MetricComparisons []MetricComparison `json:"metricComparisons"`
	TotalScore        TotalScore         `json:"totalScore"`
	AIInsights        []AIInsight        `json:"aiInsights"`
	Narrative         string             `json:"narrative"`
	WinnerHighlights  string             `json:"winnerHighlights"`
}

type CategoryScores struct {
	ProblemSolving UserScores `json:"problemSolving"`
	Contest        UserScores `json:"contest"`
	Consistency    UserScores `json:"consistency"`
	Efficiency     UserScores `json:"efficiency"`
	LearningDepth  UserScores `json:"learningDepth"`
	Growth         UserScores `json:"growth"`
}

type UserScores struct {
	UserA int `json:"userA"`
	UserB int `json:"userB"`
}

type MetricComparison struct {
	MetricName     string      `json:"metricName"`
	UserAValue     interface{} `json:"userAValue"`
	UserBValue     interface{} `json:"userBValue"`
	UserAFormatted string      `json:"userAFormatted"`
	UserBFormatted string      `json:"userBFormatted"`
	Winner         string      `json:"winner"` // "A", "B", or "Tie"
	PointsAwarded  int         `json:"pointsAwarded"`
	Explanation    string      `json:"explanation,omitempty"`
}

type TotalScore struct {
	UserA  int    `json:"userA"`
	UserB  int    `json:"userB"`
	Winner string `json:"winner"` // "A", "B", or "Tie"
}

type AIInsight struct {
	Title      string `json:"title"`
	Insight    string `json:"insight"`
	Evidence   string `json:"evidence"`
	Confidence int    `json:"confidence"`
}

type AIComparisonResponse struct {
	Insights          []AIInsight        `json:"insights"`
	MetricComparisons []MetricComparison `json:"metricComparisons"`
	CategoryScores    CategoryScores     `json:"categoryScores"`
	Narrative         string             `json:"narrative"`
	WinnerHighlights  string             `json:"winnerHighlights"`
}
