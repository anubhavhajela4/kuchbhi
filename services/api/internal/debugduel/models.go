package debugduel

import "time"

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
	ID            string        `json:"id"`
	Slug          string        `json:"slug"`
	Title         string        `json:"title"`
	Statement     string        `json:"statement"`
	BuggyCode     string        `json:"buggyCode"`
	Language      string        `json:"language"`
	Difficulty    int           `json:"difficulty"`
	Tags          []string      `json:"tags"`
	VisibleTests  []VisibleTest `json:"visibleTests"`
	Status        string        `json:"status"`
	TimeLimitMs   int           `json:"timeLimitMs"`
	ExpectedFixes []string      `json:"-"`
	HiddenBugs    []HiddenBug   `json:"-"`
	CreatedAt     time.Time     `json:"createdAt"`
	UpdatedAt     time.Time     `json:"updatedAt"`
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
	Solved     bool       `json:"solved"`
	SolvedAt   *time.Time `json:"solvedAt,omitempty"`
	IsComputer bool       `json:"isComputer"`
}

type Submission struct {
	ID             string    `json:"id"`
	MatchID        string    `json:"matchId"`
	ChallengeID    string    `json:"challengeId"`
	UserID         string    `json:"userId"`
	AttemptNo      int       `json:"attemptNo"`
	Language       string    `json:"language"`
	Verdict        string    `json:"verdict"`
	SourceCode     string    `json:"-"`
	SourceHash     string    `json:"sourceHash"`
	VisiblePassed  int       `json:"visiblePassed"`
	VisibleTotal   int       `json:"visibleTotal"`
	HiddenPassed   int       `json:"hiddenPassed"`
	HiddenTotal    int       `json:"hiddenTotal"`
	BugsFixedCount int       `json:"bugsFixedCount"`
	CompileMs      int       `json:"compileMs"`
	RunMs          int       `json:"runMs"`
	SubmittedAt    time.Time `json:"submittedAt"`
}

type MatchState struct {
	ID                 string          `json:"id"`
	Challenge          Challenge       `json:"challenge"`
	Players            []PlayerSummary `json:"players"`
	Status             string          `json:"status"`
	Phase              string          `json:"phase"`
	StartedAt          *time.Time      `json:"startedAt,omitempty"`
	CountdownStartedAt *time.Time      `json:"countdownStartedAt,omitempty"`
	FinishedAt         *time.Time      `json:"finishedAt,omitempty"`
	TimerSeconds       int             `json:"timerSeconds"`
	SecondsRemaining   int             `json:"secondsRemaining"`
	WinnerUserID       *string         `json:"winnerUserId,omitempty"`
	FinishReason       *string         `json:"finishReason,omitempty"`
	Submissions        []Submission    `json:"submissions,omitempty"`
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
	Submissions  []Submission    `json:"submissions"`
	SecondsLeft  int             `json:"secondsLeft"`
	Phase        string          `json:"phase"`
	VisibleScore int             `json:"visibleScore"`
	HiddenScore  int             `json:"hiddenScore"`
}

type SubmitRequest struct {
	Language   string `json:"language"`
	SourceCode string `json:"sourceCode"`
}

type SubmitResponse struct {
	Submission Submission    `json:"submission"`
	Match      MatchSnapshot `json:"match"`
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
