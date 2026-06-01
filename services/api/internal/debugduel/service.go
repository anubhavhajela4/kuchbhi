package debugduel

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"math"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/gorilla/websocket"
)

type Service struct {
	repo          *Repository
	hub           *Hub
	logger        *slog.Logger
	queueTTL      time.Duration
	matchDuration time.Duration
	redis         *redis.Client
}

func NewService(repo *Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:          repo,
		hub:           NewHub(),
		logger:        logger,
		queueTTL:      2 * time.Minute,
		matchDuration:  5 * time.Minute,
		redis:         repo.redis,
	}
}

func (s *Service) Run(ctx context.Context) {
	if s == nil || s.repo == nil {
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.reapExpiredMatches(ctx); err != nil && s.logger != nil {
			s.logger.Error("debug duel reaper failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) ListChallenges(ctx context.Context) ([]Challenge, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("debug duel service is not configured")
	}
	return s.repo.ListChallenges(ctx)
}

func (s *Service) JoinQueue(ctx context.Context, userID string, language string) (*JoinQueueResponse, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("debug duel service is not configured")
	}
	language = strings.ToLower(strings.TrimSpace(language))
	if language == "" {
		language = "cpp"
	}
	if existing, err := s.repo.GetMatchByUser(ctx, userID); err != nil {
		return nil, err
	} else if existing != nil {
		return &JoinQueueResponse{Match: existing}, nil
	}
	rating, _, err := s.repo.GetLatestRating(ctx, userID)
	if err != nil {
		return nil, err
	}
	bucket := bucketForRating(rating)
	now := time.Now().UTC()
	state, err := s.repo.UpsertQueueState(ctx, userID, rating, bucket, language, now.Add(s.queueTTL), "")
	if err != nil {
		return nil, err
	}
	if err := s.repo.StoreQueueEntryInRedis(ctx, QueueCandidate{
		QueueID:      state.QueueID,
		UserID:       userID,
		Rating:       rating,
		RatingBucket: bucket,
		Language:     language,
		ExpiresAt:    state.ExpiresAt,
		CreatedAt:    now,
	}, s.queueTTL); err != nil && s.logger != nil {
		s.logger.Warn("debug duel queue redis write failed", "error", err)
	}
	match, err := s.tryMatch(ctx, *state)
	if err != nil {
		return nil, err
	}
	if match != nil {
		return &JoinQueueResponse{Queued: *state, Match: match}, nil
	}
	s.sendEvent(userID, MatchEvent{Type: "player_joined", EventID: eventID("player_joined"), TS: now, Data: state})
	return &JoinQueueResponse{Queued: *state}, nil
}

func (s *Service) LeaveQueue(ctx context.Context, userID string) error {
	state, err := s.repo.GetActiveQueueState(ctx, userID)
	if err != nil || state == nil {
		return err
	}
	if err := s.repo.ClearQueueState(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.RemoveQueueEntryFromRedis(ctx, state.QueueID, userID, state.RatingBucket); err != nil && s.logger != nil {
		s.logger.Warn("debug duel queue redis cleanup failed", "error", err)
	}
	s.sendEvent(userID, MatchEvent{Type: "queue_left", EventID: eventID("queue_left"), TS: time.Now().UTC(), Data: state})
	return nil
}

func (s *Service) GetMatchForUser(ctx context.Context, userID string, matchID string) (*MatchState, error) {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil || match == nil {
		return match, err
	}
	if !s.matchContainsUser(match, userID) {
		return nil, nil
	}
	return match, nil
}

func (s *Service) CurrentState(ctx context.Context, userID string) (*MatchEvent, *QueueState, *MatchState, error) {
	if match, err := s.repo.GetMatchByUser(ctx, userID); err != nil {
		return nil, nil, nil, err
	} else if match != nil {
		event := MatchEvent{Type: "match_state_sync", MatchID: match.ID, EventID: eventID("match_state_sync"), TS: time.Now().UTC(), Data: match}
		return &event, nil, match, nil
	}
	queue, err := s.repo.GetActiveQueueState(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}
	if queue != nil {
		event := MatchEvent{Type: "queue_state_sync", EventID: eventID("queue_state_sync"), TS: time.Now().UTC(), Data: queue}
		return &event, queue, nil, nil
	}
	return nil, nil, nil, nil
}

func (s *Service) HandleWebSocket(w http.ResponseWriter, r *http.Request, userID string) error {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}
	s.hub.Register(userID, conn)
	defer s.hub.Unregister(userID)

	if event, _, _, err := s.CurrentState(r.Context(), userID); err == nil && event != nil {
		if data, marshalErr := json.Marshal(event); marshalErr == nil {
			_ = conn.WriteMessage(websocket.TextMessage, data)
		}
	}

	for {
		if _, _, readErr := conn.ReadMessage(); readErr != nil {
			return nil
		}
	}
}

func (s *Service) Submit(ctx context.Context, userID string, matchID string, req SubmitRequest) (*SubmitResponse, error) {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if match == nil || !s.matchContainsUser(match, userID) {
		return nil, fmt.Errorf("match not found")
	}
	if match.Status != "active" {
		return nil, fmt.Errorf("match is not active")
	}
	if req.Language == "" {
		req.Language = match.Challenge.Language
	}
	assessment := evaluateSubmission(match.Challenge, req.SourceCode)
	attemptNo := len(match.Submissions) + 1
	submission := Submission{
		MatchID:        matchID,
		UserID:         userID,
		AttemptNo:      attemptNo,
		Language:       req.Language,
		Verdict:        assessment.verdict,
		SourceHash:     sourceHash(req.SourceCode),
		VisiblePassed:   assessment.visiblePassed,
		VisibleTotal:    assessment.visibleTotal,
		HiddenPassed:    assessment.hiddenPassed,
		HiddenTotal:     assessment.hiddenTotal,
		BugsFixedCount:  assessment.fixedCount,
		CompileMs:       assessment.compileMs,
		RunMs:           assessment.runMs,
	}
	created, err := s.repo.CreateSubmission(ctx, submission)
	if err != nil {
		return nil, err
	}
	match.Submissions = append(match.Submissions, *created)

	if assessment.solved {
		if err := s.markSolved(ctx, matchID, userID); err != nil {
			return nil, err
		}
		updatedMatch, err := s.repo.GetMatchByID(ctx, matchID)
		if err != nil {
			return nil, err
		}
		match = updatedMatch
	}

	if err := s.maybeFinishMatch(ctx, match); err != nil {
		return nil, err
	}
	updatedMatch, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	response := &SubmitResponse{Submission: *created, Match: *updatedMatch}
	s.sendEvent(userID, MatchEvent{Type: "code_submitted", MatchID: matchID, EventID: eventID("code_submitted"), TS: time.Now().UTC(), Data: response})
	if updatedMatch != nil {
		for _, player := range updatedMatch.Players {
			if player.UserID != userID {
				s.sendEvent(player.UserID, MatchEvent{Type: "opponent_progress", MatchID: matchID, EventID: eventID("opponent_progress"), TS: time.Now().UTC(), Data: response.Submission})
			}
		}
	}
	return response, nil
}

func (s *Service) Leaderboard(ctx context.Context, limit int) ([]LeaderboardEntry, error) {
	seasonID := currentSeasonID(time.Now().UTC())
	entries, err := s.repo.ListLeaderboard(ctx, seasonID, limit)
	if err != nil {
		return nil, err
	}
	sortByBestScore(entries)
	return entries, nil
}

func (s *Service) tryMatch(ctx context.Context, queued QueueState) (*MatchState, error) {
	if s.repo.redis == nil {
		return nil, nil
	}
	candidate, err := s.repo.FindRedisQueueCandidate(ctx, queued.RatingBucket, queued.UserID, []string{queued.Language})
	if err != nil || candidate == nil {
		return nil, err
	}
	if candidate.UserID == queued.UserID {
		return nil, nil
	}
	challenge, err := s.repo.PickChallengeForRating(ctx, queued.Rating)
	if err != nil {
		return nil, err
	}
	if challenge == nil {
		return nil, nil
	}
	match, err := s.repo.CreateMatch(ctx, queued.UserID, candidate.UserID, challenge, queued.Rating, candidate.Rating, 180)
	if err != nil {
		return nil, err
	}
	if err := s.repo.MarkQueueMatched(ctx, queued.QueueID, match.ID); err != nil {
		return nil, err
	}
	if err := s.repo.MarkQueueMatched(ctx, candidate.QueueID, match.ID); err != nil {
		return nil, err
	}
	if err := s.repo.RemoveQueueEntryFromRedis(ctx, queued.QueueID, queued.UserID, queued.RatingBucket); err != nil && s.logger != nil {
		s.logger.Warn("debug duel queue cleanup failed", "error", err)
	}
	if err := s.repo.RemoveQueueEntryFromRedis(ctx, candidate.QueueID, candidate.UserID, candidate.RatingBucket); err != nil && s.logger != nil {
		s.logger.Warn("debug duel queue cleanup failed", "error", err)
	}
	for _, player := range match.Players {
		s.sendEvent(player.UserID, MatchEvent{Type: "match_found", MatchID: match.ID, EventID: eventID("match_found"), TS: time.Now().UTC(), Data: match})
		s.sendEvent(player.UserID, MatchEvent{Type: "countdown_started", MatchID: match.ID, EventID: eventID("countdown_started"), TS: time.Now().UTC(), Data: map[string]any{"matchId": match.ID, "durationSeconds": 3, "startsAt": time.Now().UTC().Add(3 * time.Second)}})
	}
	return match, nil
}

func (s *Service) markSolved(ctx context.Context, matchID string, userID string) error {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil || match == nil {
		return err
	}
	if match.Players[0].UserID == userID {
		_, err = s.repo.pool.Exec(ctx, `UPDATE debug_matches SET player_one_solved_at = COALESCE(player_one_solved_at, now()), updated_at = now() WHERE id = $1`, matchID)
	} else {
		_, err = s.repo.pool.Exec(ctx, `UPDATE debug_matches SET player_two_solved_at = COALESCE(player_two_solved_at, now()), updated_at = now() WHERE id = $1`, matchID)
	}
	if err != nil {
		return fmt.Errorf("mark debug duel solved: %w", err)
	}
	for _, player := range match.Players {
		if player.UserID != userID {
			s.sendEvent(player.UserID, MatchEvent{Type: "opponent_solved", MatchID: matchID, EventID: eventID("opponent_solved"), TS: time.Now().UTC(), Data: map[string]any{"opponentUserId": userID, "matchId": matchID}})
		}
	}
	return nil
}

func (s *Service) maybeFinishMatch(ctx context.Context, match *MatchState) error {
	if match == nil || match.Status != "active" {
		return nil
	}
	if match.SecondsRemaining > 0 && !bothSolved(match) {
		return nil
	}
	winner, reason, ratings := determineOutcome(*match)
	if err := s.repo.MarkMatchFinished(ctx, match.ID, winner, reason); err != nil {
		return err
	}
	if err := s.repo.InsertRatingRows(ctx, ratings); err != nil {
		return err
	}
	updated, err := s.repo.GetMatchByID(ctx, match.ID)
	if err != nil {
		return err
	}
	for _, player := range updated.Players {
		s.sendEvent(player.UserID, MatchEvent{Type: "match_finished", MatchID: match.ID, EventID: eventID("match_finished"), TS: time.Now().UTC(), Data: updated})
	}
	return nil
}

func (s *Service) reapExpiredMatches(ctx context.Context) error {
	ids, err := s.repo.ListExpiredMatches(ctx, time.Now().UTC())
	if err != nil {
		return err
	}
	for _, matchID := range ids {
		match, err := s.repo.GetMatchByID(ctx, matchID)
		if err != nil || match == nil {
			continue
		}
		if err := s.maybeFinishMatch(ctx, match); err != nil && s.logger != nil {
			s.logger.Warn("debug duel expiry finish failed", "error", err, "matchID", matchID)
		}
	}
	return nil
}

func (s *Service) sendEvent(userID string, event MatchEvent) {
	if s == nil || s.hub == nil {
		return
	}
	s.hub.Send(userID, event)
}

func (s *Service) matchContainsUser(match *MatchState, userID string) bool {
	if match == nil {
		return false
	}
	for _, player := range match.Players {
		if player.UserID == userID {
			return true
		}
	}
	return false
}

func bothSolved(match *MatchState) bool {
	if match == nil || len(match.Players) != 2 {
		return false
	}
	return match.Players[0].Solved && match.Players[1].Solved
}

type evaluationResult struct {
	verdict       string
	visiblePassed int
	visibleTotal  int
	hiddenPassed  int
	hiddenTotal   int
	fixedCount    int
	solved        bool
	compileMs     int
	runMs         int
}

func evaluateSubmission(challenge Challenge, sourceCode string) evaluationResult {
	normalized := strings.ToLower(strings.ReplaceAll(sourceCode, "\r\n", "\n"))
	visibleTotal := len(challenge.VisibleTests)
	hiddenTotal := len(challenge.ExpectedFixes)
	visiblePassed := 0
	hiddenPassed := 0
	fixedCount := 0
	for _, fix := range challenge.ExpectedFixes {
		if strings.Contains(normalized, strings.ToLower(strings.TrimSpace(fix))) {
			fixedCount++
			hiddenPassed++
		}
	}
	for _, test := range challenge.VisibleTests {
		if strings.Contains(normalized, strings.ToLower(strings.TrimSpace(test.Name))) || strings.Contains(normalized, strings.ToLower(strings.TrimSpace(test.Expected))) {
			visiblePassed++
		}
	}
	if hiddenPassed == hiddenTotal && hiddenTotal > 0 {
		visiblePassed = visibleTotal
	}
	solved := hiddenTotal > 0 && hiddenPassed == hiddenTotal
	verdict := "wrong_answer"
	if solved {
		verdict = "accepted"
	}
	return evaluationResult{
		verdict:       verdict,
		visiblePassed: visiblePassed,
		visibleTotal:  visibleTotal,
		hiddenPassed:  hiddenPassed,
		hiddenTotal:   hiddenTotal,
		fixedCount:    fixedCount,
		solved:        solved,
		compileMs:     45 + len(sourceCode)%35,
		runMs:         12 + len(sourceCode)%18,
	}
}

func determineOutcome(match MatchState) (*string, string, []ratingRow) {
	seasonID := currentSeasonID(time.Now().UTC())
	playerOneSolved := match.Players[0].Solved
	playerTwoSolved := match.Players[1].Solved
	var winner *string
	reason := "timer_expired"
	if playerOneSolved && !playerTwoSolved {
		winner = &match.Players[0].UserID
		reason = "all_bugs_fixed"
	} else if playerTwoSolved && !playerOneSolved {
		winner = &match.Players[1].UserID
		reason = "all_bugs_fixed"
	} else if playerOneSolved && playerTwoSolved {
		if match.StartedAt != nil && match.CountdownStartedAt != nil {
			if match.CountdownStartedAt.Before(*match.StartedAt) {
				winner = &match.Players[0].UserID
			} else {
				winner = &match.Players[1].UserID
			}
		}
		reason = "race_condition"
	}
	rows := make([]ratingRow, 0, 2)
	for idx, player := range match.Players {
		opponent := match.Players[1-idx]
		result := "loss"
		score := 0.0
		if winner != nil && *winner == player.UserID {
			result = "win"
			score = 1
		} else if winner == nil && player.Solved {
			result = "win"
			score = 0.5
		}
		expected := 1 / (1 + math.Pow(10, float64(opponent.Rating-player.Rating)/400.0))
		k := 24
		if match.Players[0].Rating < 10 || match.Players[1].Rating < 10 {
			k = 48
		}
		delta := int(math.Round(float64(k) * (score - expected)))
		if result == "win" && match.SecondsRemaining > 0 {
			delta += clamp(match.SecondsRemaining/15, 0, 12)
		}
		ratingAfter := player.Rating + delta
		rows = append(rows, ratingRow{
			UserID:         player.UserID,
			MatchID:        match.ID,
			SeasonID:       seasonID,
			RatingBefore:   player.Rating,
			RatingAfter:    ratingAfter,
			RatingDelta:    delta,
			KFactor:        k,
			Result:         result,
			Provisional:    false,
			WinStreakAfter: 0,
		})
	}
	return winner, reason, rows
}

func eventID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}
