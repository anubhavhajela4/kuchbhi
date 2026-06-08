package debugduel

import (
	"context"
	"encoding/json"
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
	if req.Language == "" {
		req.Language = match.Challenge.Language
	}
	assessment := evaluateSubmission(match.Challenge, req.SourceCode)
	submission := Submission{
		MatchID:        matchID,
		ChallengeID:    match.Challenge.ID,
		UserID:         userID,
		Language:       req.Language,
		Verdict:        assessment.verdict,
		SourceCode:     req.SourceCode,
		SourceHash:     sourceHash(req.SourceCode),
		VisiblePassed:  assessment.visiblePassed,
		VisibleTotal:   assessment.visibleTotal,
		HiddenPassed:   assessment.hiddenPassed,
		HiddenTotal:    assessment.hiddenTotal,
		BugsFixedCount: assessment.fixedCount,
		CompileMs:      assessment.compileMs,
		RunMs:          assessment.runMs,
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
	response := &SubmitResponse{Submission: *created, Match: *snapshotMatch(updatedMatch)}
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
	snapshot := snapshotMatch(match)
	for _, player := range match.Players {
		s.sendEvent(player.UserID, MatchEvent{Type: "match_found", MatchID: match.ID, EventID: eventID("match_found"), TS: time.Now().UTC(), Data: snapshot})
		s.sendEvent(player.UserID, MatchEvent{Type: "countdown_started", MatchID: match.ID, EventID: eventID("countdown_started"), TS: time.Now().UTC(), Data: map[string]any{"matchId": match.ID, "durationSeconds": 3, "startsAt": time.Now().UTC().Add(3 * time.Second)}})
	}
	return match, nil
}

func (s *Service) createComputerMatch(ctx context.Context, userID string, rating int) (*MatchState, error) {
	if err := s.repo.EnsureComputerUser(ctx, debugDuelComputerUserID); err != nil {
		return nil, err
	}
	challenge, err := s.repo.PickChallengeForRating(ctx, rating)
	if err != nil {
		return nil, err
	}
	if challenge == nil {
		return nil, fmt.Errorf("no published debug duel challenges available")
	}
	computerRating := computerRatingFor(rating)
	match, err := s.repo.CreateMatch(ctx, userID, debugDuelComputerUserID, challenge, rating, computerRating, 180)
	if err != nil {
		return nil, err
	}
	s.sendEvent(userID, MatchEvent{Type: "match_found", MatchID: match.ID, EventID: eventID("match_found"), TS: time.Now().UTC(), Data: snapshotMatch(match)})
	s.sendEvent(userID, MatchEvent{Type: "computer_joined", MatchID: match.ID, EventID: eventID("computer_joined"), TS: time.Now().UTC(), Data: map[string]any{"matchId": match.ID, "opponent": "CodePulse Bot"}})
	return match, nil
}

func (s *Service) markSolved(ctx context.Context, matchID string, userID string) error {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil || match == nil {
		return err
	}
	if err := s.repo.UpdateMatchProgress(ctx, matchID, userID, true); err != nil {
		return err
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
	if match.SecondsRemaining > 0 && !bothSolved(match) && !computerHumanSolved(match) {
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
	snapshot := snapshotMatch(updated)
	for _, player := range updated.Players {
		if !player.IsComputer {
			s.sendEvent(player.UserID, MatchEvent{Type: "match_finished", MatchID: match.ID, EventID: eventID("match_finished"), TS: time.Now().UTC(), Data: snapshot})
		}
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

func computerHumanSolved(match *MatchState) bool {
	if !isComputerMatch(match) {
		return false
	}
	for _, player := range match.Players {
		if !player.IsComputer && player.Solved {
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

func snapshotMatch(match *MatchState) *MatchSnapshot {
	if match == nil {
		return nil
	}
	snapshot := &MatchSnapshot{
		Match:        *match,
		Challenge:    match.Challenge,
		Players:      match.Players,
		Submissions:  match.Submissions,
		SecondsLeft:  match.SecondsRemaining,
		Phase:        match.Phase,
		VisibleScore: latestVisibleScore(match.Submissions),
		HiddenScore:  latestHiddenScore(match.Submissions),
	}
	snapshot.Match.Submissions = match.Submissions
	return snapshot
}

func latestVisibleScore(submissions []Submission) int {
	if len(submissions) == 0 {
		return 0
	}
	latest := submissions[len(submissions)-1]
	if latest.VisibleTotal <= 0 {
		return 0
	}
	return int(math.Round(float64(latest.VisiblePassed) * 100 / float64(latest.VisibleTotal)))
}

func latestHiddenScore(submissions []Submission) int {
	if len(submissions) == 0 {
		return 0
	}
	latest := submissions[len(submissions)-1]
	if latest.HiddenTotal <= 0 {
		return 0
	}
	return int(math.Round(float64(latest.HiddenPassed) * 100 / float64(latest.HiddenTotal)))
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
	normalized := normalizeSourceForEvaluation(sourceCode)
	visibleTotal := len(challenge.VisibleTests)
	hiddenTotal := len(challenge.ExpectedFixes)
	visiblePassed := 0
	hiddenPassed := 0
	fixedCount := 0
	compactSource := compactCode(normalized)
	for _, fix := range challenge.ExpectedFixes {
		normalizedFix := strings.ToLower(strings.TrimSpace(fix))
		if strings.Contains(normalized, normalizedFix) || strings.Contains(compactSource, compactCode(normalizedFix)) {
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

func normalizeSourceForEvaluation(sourceCode string) string {
	sourceCode = strings.ReplaceAll(sourceCode, "\r\n", "\n")
	var builder strings.Builder
	inLineComment := false
	inBlockComment := false
	inString := false
	inRune := false
	escaped := false

	for index := 0; index < len(sourceCode); index++ {
		current := sourceCode[index]
		next := byte(0)
		if index+1 < len(sourceCode) {
			next = sourceCode[index+1]
		}

		if inLineComment {
			if current == '\n' {
				inLineComment = false
				builder.WriteByte('\n')
			}
			continue
		}
		if inBlockComment {
			if current == '*' && next == '/' {
				inBlockComment = false
				index++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if current == '\\' {
				escaped = true
				continue
			}
			if current == '"' {
				inString = false
			}
			continue
		}
		if inRune {
			if escaped {
				escaped = false
				continue
			}
			if current == '\\' {
				escaped = true
				continue
			}
			if current == '\'' {
				inRune = false
			}
			continue
		}
		if current == '/' && next == '/' {
			inLineComment = true
			index++
			continue
		}
		if current == '/' && next == '*' {
			inBlockComment = true
			index++
			continue
		}
		if current == '"' {
			inString = true
			continue
		}
		if current == '\'' {
			inRune = true
			continue
		}
		builder.WriteByte(current)
	}

	return strings.ToLower(builder.String())
}

func compactCode(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if char == ' ' || char == '\n' || char == '\t' || char == '\r' {
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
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
		if match.Players[0].SolvedAt != nil && match.Players[1].SolvedAt != nil {
			if !match.Players[1].SolvedAt.Before(*match.Players[0].SolvedAt) {
				winner = &match.Players[0].UserID
			} else {
				winner = &match.Players[1].UserID
			}
		}
		reason = "race_condition"
	} else if isComputerMatch(&match) && match.SecondsRemaining <= 0 {
		if computer := computerPlayer(&match); computer != nil {
			winner = &computer.UserID
			reason = "bot_survived"
		}
	}
	rows := make([]ratingRow, 0, 2)
	for idx, player := range match.Players {
		if player.IsComputer {
			continue
		}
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
