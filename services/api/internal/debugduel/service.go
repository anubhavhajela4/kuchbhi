package debugduel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	repo          *Repository
	hub           *Hub
	logger        *slog.Logger
	queueTTL      time.Duration
	matchDuration time.Duration
	questionCount int
	redis         *redis.Client
}

const (
	opponentModeAuto     = "auto"
	opponentModeLive     = "live"
	opponentModeComputer = "computer"

	debugDuelComputerUserID = "00000000-0000-0000-0000-00000000d00d"
	debugDuelComputerRating = 1500
)

func NewService(repo *Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:          repo,
		hub:           NewHub(),
		logger:        logger,
		queueTTL:      2 * time.Minute,
		matchDuration: 5 * time.Minute,
		questionCount: 10,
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

func (s *Service) JoinQueue(ctx context.Context, userID string, req JoinQueueRequest) (*JoinQueueResponse, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("debug duel service is not configured")
	}
	language := strings.ToLower(strings.TrimSpace(req.Language))
	if language == "" {
		language = "cpp"
	}
	opponentMode := normalizeOpponentMode(req.OpponentMode)
	if existing, err := s.repo.GetMatchByUser(ctx, userID); err != nil {
		return nil, err
	} else if existing != nil {
		return &JoinQueueResponse{Match: snapshotMatch(existing)}, nil
	}
	rating, _, err := s.repo.GetLatestRating(ctx, userID)
	if err != nil {
		return nil, err
	}
	if opponentMode == opponentModeComputer {
		match, err := s.createComputerMatch(ctx, userID, rating)
		if err != nil {
			return nil, err
		}
		return &JoinQueueResponse{Match: snapshotMatch(match)}, nil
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
	if err != nil && opponentMode == opponentModeLive {
		return nil, err
	}
	if err != nil && s.logger != nil {
		s.logger.Warn("debug duel live matchmaking failed; falling back to computer", "error", err, "userID", userID)
	}
	if match != nil {
		return &JoinQueueResponse{Queued: state, Match: snapshotMatch(match)}, nil
	}
	if opponentMode == opponentModeAuto {
		match, err := s.createComputerMatch(ctx, userID, rating)
		if err != nil {
			return nil, err
		}
		if err := s.repo.MarkQueueMatched(ctx, state.QueueID, match.ID); err != nil && s.logger != nil {
			s.logger.Warn("debug duel computer queue marker failed", "error", err, "queueID", state.QueueID, "matchID", match.ID)
		}
		if err := s.repo.RemoveQueueEntryFromRedis(ctx, state.QueueID, userID, state.RatingBucket); err != nil && s.logger != nil {
			s.logger.Warn("debug duel computer queue redis cleanup failed", "error", err)
		}
		state.Status = "matched"
		state.MatchedMatchID = match.ID
		return &JoinQueueResponse{Queued: state, Match: snapshotMatch(match)}, nil
	}
	s.sendEvent(userID, MatchEvent{Type: "player_joined", EventID: eventID("player_joined"), TS: now, Data: state})
	return &JoinQueueResponse{Queued: state}, nil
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

func (s *Service) GetMatchForUser(ctx context.Context, userID string, matchID string) (*MatchSnapshot, error) {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil || match == nil {
		return nil, err
	}
	if !s.matchContainsUser(match, userID) {
		return nil, nil
	}
	return snapshotMatch(match), nil
}

func (s *Service) CurrentState(ctx context.Context, userID string) (*MatchEvent, *QueueState, *MatchSnapshot, error) {
	if match, err := s.repo.GetMatchByUser(ctx, userID); err != nil {
		return nil, nil, nil, err
	} else if match != nil {
		snapshot := snapshotMatch(match)
		event := MatchEvent{Type: "match_state_sync", MatchID: match.ID, EventID: eventID("match_state_sync"), TS: time.Now().UTC(), Data: snapshot}
		return &event, nil, snapshot, nil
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
	questionID := strings.TrimSpace(req.QuestionID)
	selectedOptionID := strings.ToUpper(strings.TrimSpace(req.SelectedOptionID))
	if questionID == "" || selectedOptionID == "" {
		return nil, fmt.Errorf("questionId and selectedOptionId are required")
	}
	round := match.currentRound()
	if round == nil {
		if err := s.maybeFinishMatch(ctx, match); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("match has no active question")
	}
	if round.QuestionID != questionID {
		return nil, fmt.Errorf("question is not active")
	}
	if !isValidOption(round.Question.Options, selectedOptionID) {
		return nil, fmt.Errorf("selected option is invalid")
	}

	correct := strings.EqualFold(round.Question.CorrectOptionID, selectedOptionID)
	answer, _, err := s.repo.RecordAnswer(ctx, match, userID, questionID, selectedOptionID, correct)
	if err != nil {
		return nil, err
	}

	updatedMatch, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if isComputerMatch(updatedMatch) && !correct && updatedMatch.currentRound() != nil && updatedMatch.currentRound().QuestionID == questionID {
		if _, _, botErr := s.repo.RecordAnswer(ctx, updatedMatch, debugDuelComputerUserID, questionID, round.Question.CorrectOptionID, true); botErr != nil && !errors.Is(botErr, ErrRoundClosed) {
			return nil, botErr
		}
		updatedMatch, err = s.repo.GetMatchByID(ctx, matchID)
		if err != nil {
			return nil, err
		}
	}

	if err := s.maybeFinishMatch(ctx, updatedMatch); err != nil {
		return nil, err
	}
	updatedMatch, err = s.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	response := &SubmitResponse{Answer: *answer, Match: *snapshotMatch(updatedMatch)}
	s.broadcastMatchEvent(updatedMatch, "answer_submitted", response)
	return response, nil
}

func (s *Service) Leaderboard(ctx context.Context, limit int) ([]LeaderboardEntry, error) {
	seasonID := currentSeasonID(time.Now().UTC())
	entries, err := s.repo.ListLeaderboard(ctx, seasonID, limit, debugDuelComputerUserID)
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
	allowedLanguages := []string{queued.Language}
	candidate, err := s.repo.FindRedisQueueCandidate(ctx, queued.RatingBucket, queued.UserID, allowedLanguages)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("debug duel redis candidate lookup failed; checking database queue", "error", err, "userID", queued.UserID)
		}
	}
	if candidate == nil {
		candidate, err = s.repo.FindQueuedCandidate(ctx, queued.RatingBucket, queued.UserID, allowedLanguages)
	}
	if err != nil || candidate == nil {
		return nil, err
	}
	if candidate.UserID == queued.UserID {
		return nil, nil
	}
	questions, err := s.repo.PickQuestionSetForRating(ctx, queued.Rating, s.questionCount)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, nil
	}
	match, err := s.repo.CreateMatch(ctx, queued.UserID, candidate.UserID, questions, queued.Rating, candidate.Rating, int(s.matchDuration.Seconds()))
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
	snapshot := snapshotMatch(match)
	for _, player := range match.Players {
		s.sendEvent(player.UserID, MatchEvent{Type: "match_found", MatchID: match.ID, EventID: eventID("match_found"), TS: time.Now().UTC(), Data: snapshot})
	}
	return match, nil
}

func (s *Service) createComputerMatch(ctx context.Context, userID string, rating int) (*MatchState, error) {
	if err := s.repo.EnsureComputerUser(ctx, debugDuelComputerUserID); err != nil {
		return nil, err
	}
	questions, err := s.repo.PickQuestionSetForRating(ctx, rating, s.questionCount)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, fmt.Errorf("no published debug duel questions available")
	}
	computerRating := computerRatingFor(rating)
	match, err := s.repo.CreateMatch(ctx, userID, debugDuelComputerUserID, questions, rating, computerRating, int(s.matchDuration.Seconds()))
	if err != nil {
		return nil, err
	}
	s.sendEvent(userID, MatchEvent{Type: "match_found", MatchID: match.ID, EventID: eventID("match_found"), TS: time.Now().UTC(), Data: snapshotMatch(match)})
	s.sendEvent(userID, MatchEvent{Type: "computer_joined", MatchID: match.ID, EventID: eventID("computer_joined"), TS: time.Now().UTC(), Data: map[string]any{"matchId": match.ID, "opponent": "CodePulse Bot"}})
	return match, nil
}

func (s *Service) maybeFinishMatch(ctx context.Context, match *MatchState) error {
	if match == nil || match.Status != "active" {
		return nil
	}
	if match.SecondsRemaining > 0 && match.currentRound() != nil {
		return nil
	}
	winner, reason, ratings := determineOutcome(*match)
	finished, err := s.repo.MarkMatchFinished(ctx, match.ID, winner, reason)
	if err != nil {
		return err
	}
	if !finished {
		return nil
	}
	if err := s.repo.InsertRatingRows(ctx, ratings); err != nil {
		return err
	}
	updated, err := s.repo.GetMatchByID(ctx, match.ID)
	if err != nil {
		return err
	}
	s.broadcastMatchEvent(updated, "match_finished", snapshotMatch(updated))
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
	if s == nil || s.hub == nil || isComputerUserID(userID) {
		return
	}
	s.hub.Send(userID, event)
}

func (s *Service) broadcastMatchEvent(match *MatchState, eventType string, data any) {
	if match == nil {
		return
	}
	for _, player := range match.Players {
		s.sendEvent(player.UserID, MatchEvent{Type: eventType, MatchID: match.ID, EventID: eventID(eventType), TS: time.Now().UTC(), Data: data})
	}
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

func isComputerMatch(match *MatchState) bool {
	if match == nil {
		return false
	}
	return computerPlayer(match) != nil
}

func computerPlayer(match *MatchState) *PlayerSummary {
	if match == nil {
		return nil
	}
	for index := range match.Players {
		if match.Players[index].IsComputer {
			return &match.Players[index]
		}
	}
	return nil
}

func isComputerUserID(userID string) bool {
	return strings.EqualFold(userID, debugDuelComputerUserID)
}

func normalizeOpponentMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case opponentModeLive:
		return opponentModeLive
	case opponentModeComputer:
		return opponentModeComputer
	default:
		return opponentModeAuto
	}
}

func computerRatingFor(userRating int) int {
	if userRating <= 0 {
		return debugDuelComputerRating
	}
	return clamp(userRating, 900, 2400)
}

func isValidOption(options []QuestionOption, selectedOptionID string) bool {
	for _, option := range options {
		if strings.EqualFold(option.ID, selectedOptionID) {
			return true
		}
	}
	return false
}

func snapshotMatch(match *MatchState) *MatchSnapshot {
	if match == nil {
		return nil
	}
	current := match.currentRound()
	var currentCopy *MatchRound
	if current != nil {
		copy := *current
		currentCopy = &copy
	}
	players := append([]PlayerSummary(nil), match.Players...)
	rounds := append([]MatchRound(nil), match.Rounds...)
	answers := append([]Answer(nil), match.Answers...)
	scores := match.scores()
	snapshot := &MatchSnapshot{
		Match:        *match,
		Challenge:    match.Challenge,
		Players:      players,
		Rounds:       rounds,
		CurrentRound: currentCopy,
		Answers:      answers,
		Scores:       scores,
		SecondsLeft:  match.SecondsRemaining,
		Phase:        match.Phase,
		VisibleScore: totalScore(players),
		HiddenScore:  len(match.Rounds),
	}
	snapshot.Match.Players = players
	snapshot.Match.Rounds = rounds
	snapshot.Match.Answers = answers
	return snapshot
}

func totalScore(players []PlayerSummary) int {
	total := 0
	for _, player := range players {
		total += player.Score
	}
	return total
}

func determineOutcome(match MatchState) (*string, string, []ratingRow) {
	seasonID := currentSeasonID(time.Now().UTC())
	scores := match.scores()
	var winner *string
	reason := "points_tied"
	if len(match.Players) >= 2 {
		left := match.Players[0]
		right := match.Players[1]
		leftScore := scores[left.UserID]
		rightScore := scores[right.UserID]
		if leftScore > rightScore {
			winner = &left.UserID
			reason = "points_lead"
		} else if rightScore > leftScore {
			winner = &right.UserID
			reason = "points_lead"
		} else if match.SecondsRemaining <= 0 {
			reason = "timer_expired"
		}
	}
	rows := make([]ratingRow, 0, 2)
	for idx, player := range match.Players {
		if player.IsComputer {
			continue
		}
		opponent := match.Players[1-idx]
		result := "draw"
		score := 0.5
		if winner != nil && *winner == player.UserID {
			result = "win"
			score = 1
		} else if winner != nil {
			result = "loss"
			score = 0
		}
		expected := 1 / (1 + math.Pow(10, float64(opponent.Rating-player.Rating)/400.0))
		k := 24
		if player.Rating < 10 || opponent.Rating < 10 {
			k = 48
		}
		delta := int(math.Round(float64(k) * (score - expected)))
		if result == "win" {
			delta += clamp(scores[player.UserID]-scores[opponent.UserID], 0, 5)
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
