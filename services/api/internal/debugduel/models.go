package debugduel

import "time"

type QuestionOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type VisibleTest struct {
	Name     string `json:"name"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
}

type HiddenBug struct {
	Category    string `json:"category"`
	FixToken    string `json:"fixToken,omitempty"`
	Explanation string `json:"explanation,omitempty"`
}

type Challenge struct {
	ID              string           `json:"id"`
	Slug            string           `json:"slug"`
	Title           string           `json:"title"`
	Statement       string           `json:"statement"`
	BuggyCode       string           `json:"buggyCode"`
	Language        string           `json:"language"`
	Difficulty      int              `json:"difficulty"`
	Tags            []string         `json:"tags"`
	QuestionKind    string           `json:"questionKind"`
	Options         []QuestionOption `json:"options"`
	Status          string           `json:"status"`
	TimeLimitMs     int              `json:"timeLimitMs"`
	CorrectOptionID string           `json:"-"`
	Explanation     string           `json:"-"`
	VisibleTests    []VisibleTest    `json:"visibleTests,omitempty"`
	ExpectedFixes   []string         `json:"-"`
	HiddenBugs      []HiddenBug      `json:"-"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

type QueueState struct {
	QueueID          string    `json:"queueId"`
	UserID           string    `json:"userId"`
	Status           string    `json:"status"`
	Rating           int       `json:"rating"`
	RatingBucket     string    `json:"ratingBucket"`
	Language         string    `json:"language"`
	EnqueuedAt       time.Time `json:"enqueuedAt"`
	ExpiresAt        time.Time `json:"expiresAt"`
	EstimatedWaitSec int       `json:"estimatedWaitSeconds"`
	MatchedMatchID   string    `json:"matchedMatchId,omitempty"`
	RequeueAllowed   bool      `json:"requeueAllowed"`
}

type PlayerSummary struct {
	UserID     string     `json:"userId"`
	Username   string     `json:"username"`
	Rating     int        `json:"rating"`
	Score      int        `json:"score"`
	Solved     bool       `json:"solved"`
	SolvedAt   *time.Time `json:"solvedAt,omitempty"`
	IsComputer bool       `json:"isComputer"`
}

type MatchRound struct {
	MatchID      string     `json:"matchId"`
	QuestionID   string     `json:"questionId"`
	RoundNo      int        `json:"roundNo"`
	Question     Challenge  `json:"question"`
	WinnerUserID *string    `json:"winnerUserId,omitempty"`
	OpenedAt     *time.Time `json:"openedAt,omitempty"`
	ClosedAt     *time.Time `json:"closedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}

type Answer struct {
	ID               string    `json:"id"`
	MatchID          string    `json:"matchId"`
	QuestionID       string    `json:"questionId"`
	RoundNo          int       `json:"roundNo"`
	UserID           string    `json:"userId"`
	SelectedOptionID string    `json:"selectedOptionId"`
	Correct          bool      `json:"correct"`
	PointsAwarded    int       `json:"pointsAwarded"`
	ResponseMs       int       `json:"responseMs"`
	AnsweredAt       time.Time `json:"answeredAt"`
}

type MatchState struct {
	ID                 string          `json:"id"`
	Challenge          Challenge       `json:"challenge"`
	Players            []PlayerSummary `json:"players"`
	Rounds             []MatchRound    `json:"rounds"`
	Answers            []Answer        `json:"answers"`
	Status             string          `json:"status"`
	Phase              string          `json:"phase"`
	StartedAt          *time.Time      `json:"startedAt,omitempty"`
	CountdownStartedAt *time.Time      `json:"countdownStartedAt,omitempty"`
	FinishedAt         *time.Time      `json:"finishedAt,omitempty"`
	TimerSeconds       int             `json:"timerSeconds"`
	SecondsRemaining   int             `json:"secondsRemaining"`
	WinnerUserID       *string         `json:"winnerUserId,omitempty"`
	FinishReason       *string         `json:"finishReason,omitempty"`
	QuestionCount      int             `json:"questionCount"`
	CurrentRoundNo     int             `json:"currentRoundNo"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type JoinQueueRequest struct {
	Language     string `json:"language"`
	OpponentMode string `json:"opponentMode"`
}

type JoinQueueResponse struct {
	Queued *QueueState    `json:"queued,omitempty"`
	Match  *MatchSnapshot `json:"match,omitempty"`
}

type MatchSnapshot struct {
	Match        MatchState      `json:"match"`
	Challenge    Challenge       `json:"challenge"`
	Players      []PlayerSummary `json:"players"`
	Rounds       []MatchRound    `json:"rounds"`
	CurrentRound *MatchRound     `json:"currentRound,omitempty"`
	Answers      []Answer        `json:"answers"`
	Scores       map[string]int  `json:"scores"`
	SecondsLeft  int             `json:"secondsLeft"`
	Phase        string          `json:"phase"`
	VisibleScore int             `json:"visibleScore"`
	HiddenScore  int             `json:"hiddenScore"`
}

type SubmitRequest struct {
	QuestionID       string `json:"questionId"`
	SelectedOptionID string `json:"selectedOptionId"`
}

type SubmitResponse struct {
	Answer Answer        `json:"answer"`
	Match  MatchSnapshot `json:"match"`
}

type LeaderboardEntry struct {
	UserID      string `json:"userId"`
	Username    string `json:"username"`
	Rating      int    `json:"rating"`
	Wins        int    `json:"wins"`
	Losses      int    `json:"losses"`
	Matches     int    `json:"matches"`
	Provisional bool   `json:"provisional"`
}

type MatchEvent struct {
	Type    string    `json:"type"`
	MatchID string    `json:"matchId,omitempty"`
	EventID string    `json:"eventId"`
	TS      time.Time `json:"ts"`
	Data    any       `json:"data,omitempty"`
}
