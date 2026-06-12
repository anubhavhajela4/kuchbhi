package analysis

type TagCount struct {
	Tag         string `json:"tag"`
	SolvedCount int    `json:"solvedCount"`
}

type CodeforcesTagsResponse struct {
	Platform         string     `json:"platform"`
	TotalSolved      int        `json:"totalSolved"`
	DistinctTagCount int        `json:"distinctTagCount"`
	TagDistribution  []TagCount `json:"tagDistribution"`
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
	CurrentRating         *int       `json:"currentRating"`
	RatingChange90Days    int        `json:"ratingChange90Days"`
	StrongTopics          []TagCount `json:"strongTopics"`
	WeakTopics            []TagCount `json:"weakTopics"`
	RecommendedDifficulty string     `json:"recommendedDifficulty"`
}

type ProfileAnalysisResponse struct {
	GeneratedAt        string                   `json:"generatedAt"`
	Mode               string                   `json:"mode"`
	Focus              string                   `json:"focus"`
	Coverage           AnalysisCoverage         `json:"coverage"`
	Overview           AnalysisOverview         `json:"overview"`
	PlatformBreakdown  []PlatformAnalysis       `json:"platformBreakdown"`
	TopicAnalysis      TopicAnalysis            `json:"topicAnalysis"`
	DifficultyAnalysis DifficultyAnalysis       `json:"difficultyAnalysis"`
	Consistency        ConsistencyAnalysis      `json:"consistency"`
	RatingAnalysis     RatingAnalysis           `json:"ratingAnalysis"`
	Velocity           VelocityAnalysis         `json:"velocity"`
	Growth             GrowthAnalysis           `json:"growth"`
	ModeFocus          ModeFocusAnalysis        `json:"modeFocus"`
	Benchmark          BenchmarkAnalysis        `json:"benchmark"`
	Evidence           EvidenceAnalysis         `json:"evidence"`
	SplitComparison    SplitComparison          `json:"splitComparison"`
	QuestionQuality    QuestionQualityAnalysis  `json:"questionQuality"`
	ProfileNarrative   ProfileNarrative         `json:"profileNarrative"`
	FlexCard           FlexCard                 `json:"flexCard"`
	SkillScores        []SkillScore             `json:"skillScores"`
	Recommendations    []AnalysisRecommendation `json:"recommendations"`
	AIInsights         []AIInsight              `json:"aiInsights"`
}

type AnalysisCoverage struct {
	ConnectedPlatforms []string `json:"connectedPlatforms"`
	IncludedPlatforms  []string `json:"includedPlatforms"`
	MissingData        []string `json:"missingData"`
	DataConfidence     string   `json:"dataConfidence"`
}

type AnalysisOverview struct {
	TotalSolved        int     `json:"totalSolved"`
	TotalSubmissions30 int     `json:"totalSubmissions30"`
	Accepted30         int     `json:"accepted30"`
	AcceptanceRate30   float64 `json:"acceptanceRate30"`
	SolveVelocity30    float64 `json:"solveVelocity30"`
	SubmissionVelocity float64 `json:"submissionVelocity"`
	ActiveDays30       int     `json:"activeDays30"`
	StrongTopicCount   int     `json:"strongTopicCount"`
	WeakTopicCount     int     `json:"weakTopicCount"`
	RecommendedBand    string  `json:"recommendedBand"`
}

type PlatformAnalysis struct {
	Platform                string         `json:"platform"`
	Handle                  string         `json:"handle"`
	Status                  string         `json:"status"`
	DataConfidence          string         `json:"dataConfidence"`
	LastSyncedAt            *string        `json:"lastSyncedAt"`
	TotalSolved             int            `json:"totalSolved"`
	TotalAccepted           int            `json:"totalAccepted"`
	TotalSubmissions        int            `json:"totalSubmissions"`
	CareerActiveDays        int            `json:"careerActiveDays"`
	EasySolved              int            `json:"easySolved"`
	MediumSolved            int            `json:"mediumSolved"`
	HardSolved              int            `json:"hardSolved"`
	Accepted30              int            `json:"accepted30"`
	Submissions30           int            `json:"submissions30"`
	ActiveDays30            int            `json:"activeDays30"`
	AcceptanceRate30        float64        `json:"acceptanceRate30"`
	AcceptedPerActiveDay    float64        `json:"acceptedPerActiveDay"`
	SubmissionsPerActiveDay float64        `json:"submissionsPerActiveDay"`
	MediumHardShare         float64        `json:"mediumHardShare"`
	TopicDiversity          int            `json:"topicDiversity"`
	CurrentRating           *int           `json:"currentRating"`
	MaxRating               *int           `json:"maxRating"`
	RatingChange90          int            `json:"ratingChange90"`
	ContestCount            int            `json:"contestCount"`
	BestContestRank         *int           `json:"bestContestRank"`
	AverageRecentRank       *float64       `json:"averageRecentRank"`
	AvatarURL               string         `json:"avatarUrl"`
	TopTopics               []TopicScore   `json:"topTopics"`
	DifficultyMix           map[string]int `json:"difficultyMix"`
	DataNotes               []string       `json:"dataNotes"`
}

type TopicAnalysis struct {
	Strong []TopicSignalDetail `json:"strong"`
	Weak   []TopicSignalDetail `json:"weak"`
	Gaps   []TopicSignalDetail `json:"gaps"`
}

type TopicSignalDetail struct {
	Topic           string   `json:"topic"`
	Score           int      `json:"score"`
	Solved          int      `json:"solved"`
	ExpectedSolved  int      `json:"expectedSolved"`
	CoveragePercent float64  `json:"coveragePercent"`
	Status          string   `json:"status"`
	Importance      string   `json:"importance"`
	Platforms       []string `json:"platforms"`
	Reason          string   `json:"reason"`
}

type TopicScore struct {
	Name   string `json:"name"`
	Solved int    `json:"solved"`
}

type DifficultyAnalysis struct {
	EasySolved      int    `json:"easySolved"`
	MediumSolved    int    `json:"mediumSolved"`
	HardSolved      int    `json:"hardSolved"`
	UnknownSolved   int    `json:"unknownSolved"`
	RecommendedBand string `json:"recommendedBand"`
	Reason          string `json:"reason"`
}

type VelocityAnalysis struct {
	Score                   int     `json:"score"`
	Label                   string  `json:"label"`
	AcceptedPerActiveDay30  float64 `json:"acceptedPerActiveDay30"`
	SubmissionsPerActiveDay float64 `json:"submissionsPerActiveDay"`
	ActiveDayRate30         float64 `json:"activeDayRate30"`
	Reason                  string  `json:"reason"`
}

type GrowthAnalysis struct {
	Score          int    `json:"score"`
	Label          string `json:"label"`
	RatingChange90 int    `json:"ratingChange90"`
	CurrentRating  *int   `json:"currentRating"`
	MaxRating      *int   `json:"maxRating"`
	Reason         string `json:"reason"`
}

type ModeFocusAnalysis struct {
	Mode      string                   `json:"mode"`
	Score     int                      `json:"score"`
	Stats     []ModeFocusStat          `json:"stats"`
	Weights   []ModeFocusWeight        `json:"weights"`
	Checklist []ModeFocusChecklistItem `json:"checklist"`
}

type ModeFocusStat struct {
	ID      string  `json:"id"`
	Value   string  `json:"value"`
	Number  float64 `json:"number"`
	Context string  `json:"context"`
}

type ModeFocusWeight struct {
	ID      string `json:"id"`
	Weight  int    `json:"weight"`
	Context string `json:"context"`
}

type ModeFocusChecklistItem struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Solved   int    `json:"solved"`
	Expected int    `json:"expected"`
	State    string `json:"state"`
	Weight   int    `json:"weight"`
}

type SkillScore struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Value  string `json:"value"`
	Detail string `json:"detail"`
}

type ConsistencyAnalysis struct {
	Score             int    `json:"score"`
	ActiveDays30      int    `json:"activeDays30"`
	Accepted30        int    `json:"accepted30"`
	CurrentStreakDays int    `json:"currentStreakDays"`
	Label             string `json:"label"`
	Reason            string `json:"reason"`
}

type RatingAnalysis struct {
	PrimaryPlatform string                 `json:"primaryPlatform"`
	CurrentRating   *int                   `json:"currentRating"`
	MaxRating       *int                   `json:"maxRating"`
	Change90Days    int                    `json:"change90Days"`
	Momentum        string                 `json:"momentum"`
	ByPlatform      []PlatformRatingSignal `json:"byPlatform"`
}

type PlatformRatingSignal struct {
	Platform          string   `json:"platform"`
	CurrentRating     *int     `json:"currentRating"`
	MaxRating         *int     `json:"maxRating"`
	Change90Days      int      `json:"change90Days"`
	ContestCount      int      `json:"contestCount"`
	BestContestRank   *int     `json:"bestContestRank"`
	AverageRecentRank *float64 `json:"averageRecentRank"`
}

type BenchmarkAnalysis struct {
	Mode         string           `json:"mode"`
	LevelLabel   string           `json:"levelLabel"`
	Basis        string           `json:"basis"`
	Explanation  string           `json:"explanation"`
	CoreCoverage float64          `json:"coreCoverage"`
	Topics       []TopicBenchmark `json:"topics"`
}

type TopicBenchmark struct {
	Topic           string  `json:"topic"`
	ExpectedSolved  int     `json:"expectedSolved"`
	ActualSolved    int     `json:"actualSolved"`
	CoveragePercent float64 `json:"coveragePercent"`
	Status          string  `json:"status"`
	Importance      string  `json:"importance"`
	Reason          string  `json:"reason"`
}

type EvidenceAnalysis struct {
	FocusTopic string          `json:"focusTopic"`
	Items      []TopicEvidence `json:"items"`
}

type TopicEvidence struct {
	Topic           string            `json:"topic"`
	ExpectedSolved  int               `json:"expectedSolved"`
	ActualSolved    int               `json:"actualSolved"`
	CoveragePercent float64           `json:"coveragePercent"`
	Status          string            `json:"status"`
	Reason          string            `json:"reason"`
	RecentProblems  []EvidenceProblem `json:"recentProblems"`
}

type EvidenceProblem struct {
	Platform    string   `json:"platform"`
	Title       string   `json:"title"`
	Verdict     string   `json:"verdict"`
	Difficulty  string   `json:"difficulty"`
	Rating      *int     `json:"rating"`
	SubmittedAt string   `json:"submittedAt"`
	URL         string   `json:"url"`
	Tags        []string `json:"tags"`
}

type SplitComparison struct {
	LeetCode   PlatformFocusComparison `json:"leetcode"`
	Codeforces PlatformFocusComparison `json:"codeforces"`
	Overlap    []SplitOverlap          `json:"overlap"`
}

type PlatformFocusComparison struct {
	Available  bool     `json:"available"`
	Summary    string   `json:"summary"`
	Strengths  []string `json:"strengths"`
	Weaknesses []string `json:"weaknesses"`
}

type SplitOverlap struct {
	Topic            string `json:"topic"`
	LeetCodeSolved   int    `json:"leetcodeSolved"`
	CodeforcesSolved int    `json:"codeforcesSolved"`
	Signal           string `json:"signal"`
}

type QuestionQualityAnalysis struct {
	Label   string                `json:"label"`
	Score   int                   `json:"score"`
	Summary string                `json:"summary"`
	Items   []QuestionQualityItem `json:"items"`
}

type QuestionQualityItem struct {
	Platform    string   `json:"platform"`
	Title       string   `json:"title"`
	Verdict     string   `json:"verdict"`
	Difficulty  string   `json:"difficulty"`
	Rating      *int     `json:"rating"`
	SubmittedAt string   `json:"submittedAt"`
	Quality     string   `json:"quality"`
	Reason      string   `json:"reason"`
	URL         string   `json:"url"`
	Tags        []string `json:"tags"`
}

type ProfileNarrative struct {
	Strengths        []ProfileNarrativeItem `json:"strengths"`
	Weaknesses       []ProfileNarrativeItem `json:"weaknesses"`
	BehaviorPatterns []ProfileNarrativeItem `json:"behaviorPatterns"`
	Source           string                 `json:"source"`
}

type ProfileNarrativeItem struct {
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Evidence   string `json:"evidence"`
	Confidence int    `json:"confidence"`
}

type FlexCard struct {
	Title           string           `json:"title"`
	Trait           string           `json:"trait"`
	Tagline         string           `json:"tagline"`
	Handle          string           `json:"handle"`
	PrimaryPlatform string           `json:"primaryPlatform"`
	PhotoURL        string           `json:"photoUrl"`
	PhotoSource     string           `json:"photoSource"`
	PhotoAlt        string           `json:"photoAlt"`
	AccentColor     string           `json:"accentColor"`
	OverallScore    int              `json:"overallScore"`
	FormScore       int              `json:"formScore"`
	FormLabel       string           `json:"formLabel"`
	RankLabel       string           `json:"rankLabel"`
	Metrics         []FlexCardMetric `json:"metrics"`
	Badges          []string         `json:"badges"`
	SignatureStats  []FlexCardStat   `json:"signatureStats"`
	Source          string           `json:"source"`
}

type FlexCardMetric struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

type FlexCardStat struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type AnalysisRecommendation struct {
	ID         string   `json:"id"`
	Priority   string   `json:"priority"`
	Title      string   `json:"title"`
	Reason     string   `json:"reason"`
	Actions    []string `json:"actions"`
	Confidence int      `json:"confidence"`
}

type AIInsight struct {
	Title      string `json:"title"`
	Insight    string `json:"insight"`
	Evidence   string `json:"evidence"`
	Confidence int    `json:"confidence"`
}

type AICoachResponse struct {
	Insights         []AIInsight              `json:"insights"`
	ProfileNarrative ProfileNarrative         `json:"profileNarrative"`
	FlexCard         FlexCard                 `json:"flexCard"`
	Recommendations  []AnalysisRecommendation `json:"recommendations"`
}
