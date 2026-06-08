package debugduel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ErrDuplicateAnswer = errors.New("question already answered by this player")
	ErrRoundClosed     = errors.New("question is already closed")
)

type Repository struct {
	pool  *pgxpool.Pool
	redis *redis.Client
}

func NewRepository(pool *pgxpool.Pool, redisClient *redis.Client) *Repository {
	return &Repository{pool: pool, redis: redisClient}
}

const challengeSelectColumns = `
	id::text,
	slug,
	title,
	statement,
	buggy_code,
	language,
	difficulty,
	tags,
	question_kind,
	options,
	correct_option_id,
	explanation,
	visible_tests,
	expected_fixes,
	hidden_bugs,
	status,
	time_limit_ms,
	created_at,
	updated_at
`

func (r *Repository) ListChallenges(ctx context.Context) ([]Challenge, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+challengeSelectColumns+`
		FROM debug_challenges
		WHERE status = 'published'
		ORDER BY difficulty ASC, created_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list debug questions: %w", err)
	}
	defer rows.Close()

	challenges := make([]Challenge, 0)
	for rows.Next() {
		challenge, err := scanChallenge(rows)
		if err != nil {
			return nil, err
		}
		challenges = append(challenges, sanitizeChallengeForClient(challenge))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate debug questions: %w", err)
	}
	return challenges, nil
}

func (r *Repository) PickQuestionSetForRating(ctx context.Context, rating int, count int) ([]Challenge, error) {
	if count <= 0 {
		count = 10
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+challengeSelectColumns+`
		FROM debug_challenges
		WHERE status = 'published'
			AND jsonb_array_length(options) >= 2
			AND correct_option_id IS NOT NULL
			AND correct_option_id <> ''
		ORDER BY ABS(difficulty - $1), md5(slug || $2), created_at ASC
		LIMIT $3
	`, rating, currentSeasonID(time.Now().UTC()), count)
	if err != nil {
		return nil, fmt.Errorf("pick debug question set: %w", err)
	}
	defer rows.Close()

	questions := make([]Challenge, 0, count)
	for rows.Next() {
		question, err := scanChallenge(rows)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate debug question set: %w", err)
	}
	return questions, nil
}

func (r *Repository) GetLatestRating(ctx context.Context, userID string) (int, bool, error) {
	var rating int
	var provisional bool
	err := r.pool.QueryRow(ctx, `
		SELECT rating_after, provisional
		FROM debug_ratings
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&rating, &provisional)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 1500, true, nil
		}
		return 0, false, fmt.Errorf("get latest debug rating: %w", err)
	}
	return rating, provisional, nil
}

func (r *Repository) EnsureComputerUser(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email, username, is_verified)
		VALUES ($1, 'computer@codepulse.local', 'CodePulse Bot', true)
		ON CONFLICT (id) DO UPDATE
		SET username = EXCLUDED.username,
			is_verified = true,
			updated_at = now()
	`, userID)
	if err != nil {
		return fmt.Errorf("ensure debug duel computer user: %w", err)
	}
	return nil
}

func (r *Repository) ListLeaderboard(ctx context.Context, seasonID string, limit int, excludedUserID string) ([]LeaderboardEntry, error) {
	rows, err := r.pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (r.user_id)
				r.user_id,
				r.rating_after,
				r.provisional
			FROM debug_ratings r
			WHERE r.season_id = $1
				AND r.user_id <> $3
			ORDER BY r.user_id, r.created_at DESC
		),
		results AS (
			SELECT
				r.user_id,
				sum(CASE WHEN r.result = 'win' THEN 1 ELSE 0 END)::int AS wins,
				sum(CASE WHEN r.result = 'loss' THEN 1 ELSE 0 END)::int AS losses,
				count(*)::int AS matches
			FROM debug_ratings r
			WHERE r.season_id = $1
				AND r.user_id <> $3
			GROUP BY r.user_id
		)
		SELECT
			latest.user_id::text,
			COALESCE(u.username, latest.user_id::text) AS username,
			latest.rating_after,
			results.wins,
			results.losses,
			results.matches,
			latest.provisional
		FROM latest
		INNER JOIN results ON results.user_id = latest.user_id
		LEFT JOIN users u ON u.id = latest.user_id
		ORDER BY latest.rating_after DESC, results.matches DESC
		LIMIT $2
	`, seasonID, limit, excludedUserID)
	if err != nil {
		return nil, fmt.Errorf("list debug leaderboard: %w", err)
	}
	defer rows.Close()

	entries := make([]LeaderboardEntry, 0)
	for rows.Next() {
		var entry LeaderboardEntry
		if err := rows.Scan(&entry.UserID, &entry.Username, &entry.Rating, &entry.Wins, &entry.Losses, &entry.Matches, &entry.Provisional); err != nil {
			return nil, fmt.Errorf("scan debug leaderboard entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate debug leaderboard: %w", err)
	}
	return entries, nil
}

func (r *Repository) GetActiveQueueState(ctx context.Context, userID string) (*QueueState, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id::text, user_id::text, status, rating, rating_bucket, language, enqueued_at, expires_at, COALESCE(matched_match_id::text, '')
		FROM matchmaking_queue
		WHERE user_id = $1 AND status IN ('queued', 'matched')
		ORDER BY created_at DESC
		LIMIT 1
	`, userID)
	var state QueueState
	if err := row.Scan(&state.QueueID, &state.UserID, &state.Status, &state.Rating, &state.RatingBucket, &state.Language, &state.EnqueuedAt, &state.ExpiresAt, &state.MatchedMatchID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get debug queue state: %w", err)
	}
	state.RequeueAllowed = true
	return &state, nil
}

func (r *Repository) queueEntryKey(queueID string) string {
	return fmt.Sprintf("debugduel:queue:entry:%s", queueID)
}

func (r *Repository) queueBucketKey(bucket string) string {
	return fmt.Sprintf("debugduel:queue:bucket:%s", bucket)
}

func (r *Repository) userLockKey(userID string) string {
	return fmt.Sprintf("debugduel:queue:lock:user:%s", userID)
}

func (r *Repository) UpsertQueueState(ctx context.Context, userID string, rating int, bucket string, language string, expiresAt time.Time, matchedMatchID string) (*QueueState, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin upsert debug queue state: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM matchmaking_queue WHERE user_id = $1 AND status IN ('queued', 'matched')`, userID); err != nil {
		return nil, fmt.Errorf("clear debug queue state: %w", err)
	}

	var state QueueState
	err = tx.QueryRow(ctx, `
		INSERT INTO matchmaking_queue (
			user_id,
			rating,
			rating_bucket,
			language,
			status,
			enqueued_at,
			expires_at,
			matched_match_id
		)
		VALUES ($1, $2, $3, $4, CASE WHEN $6 = '' THEN 'queued' ELSE 'matched' END, now(), $5, NULLIF($6, '')::uuid)
		RETURNING id::text, user_id::text, status, rating, rating_bucket, language, enqueued_at, expires_at, COALESCE(matched_match_id::text, '')
	`, userID, rating, bucket, language, expiresAt, matchedMatchID).Scan(
		&state.QueueID,
		&state.UserID,
		&state.Status,
		&state.Rating,
		&state.RatingBucket,
		&state.Language,
		&state.EnqueuedAt,
		&state.ExpiresAt,
		&state.MatchedMatchID,
	)
	if err != nil {
		return nil, fmt.Errorf("insert debug queue state: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit debug queue state: %w", err)
	}
	state.RequeueAllowed = true
	return &state, nil
}

func (r *Repository) MarkQueueMatched(ctx context.Context, queueID string, matchID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE matchmaking_queue
		SET status = 'matched', matched_match_id = $2, updated_at = now()
		WHERE id = $1
	`, queueID, matchID)
	if err != nil {
		return fmt.Errorf("mark queue matched: %w", err)
	}
	return nil
}

func (r *Repository) ClearQueueState(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE matchmaking_queue
		SET status = 'expired', updated_at = now()
		WHERE user_id = $1 AND status IN ('queued', 'matched')
	`, userID)
	if err != nil {
		return fmt.Errorf("clear debug queue state: %w", err)
	}
	return nil
}

type QueueCandidate struct {
	QueueID       string
	UserID        string
	Rating        int
	RatingBucket  string
	Language      string
	ExpiresAt     time.Time
	CreatedAt     time.Time
	RedisEntryKey string
}

func (r *Repository) StoreQueueEntryInRedis(ctx context.Context, candidate QueueCandidate, ttl time.Duration) error {
	if r.redis == nil {
		return nil
	}
	data := map[string]any{
		"queueId":      candidate.QueueID,
		"userId":       candidate.UserID,
		"rating":       candidate.Rating,
		"ratingBucket": candidate.RatingBucket,
		"language":     candidate.Language,
		"expiresAt":    candidate.ExpiresAt.UTC().Format(time.RFC3339Nano),
		"createdAt":    candidate.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	pipe := r.redis.TxPipeline()
	pipe.HSet(ctx, r.queueEntryKey(candidate.QueueID), data)
	pipe.Expire(ctx, r.queueEntryKey(candidate.QueueID), ttl)
	pipe.ZAdd(ctx, r.queueBucketKey(candidate.RatingBucket), redis.Z{Score: float64(candidate.CreatedAt.Unix()), Member: candidate.QueueID})
	pipe.Expire(ctx, r.queueBucketKey(candidate.RatingBucket), ttl)
	pipe.SetNX(ctx, r.userLockKey(candidate.UserID), candidate.QueueID, ttl)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("store debug queue entry in redis: %w", err)
	}
	return nil
}

func (r *Repository) RemoveQueueEntryFromRedis(ctx context.Context, queueID string, userID string, bucket string) error {
	if r.redis == nil {
		return nil
	}
	pipe := r.redis.TxPipeline()
	pipe.Del(ctx, r.queueEntryKey(queueID))
	pipe.ZRem(ctx, r.queueBucketKey(bucket), queueID)
	pipe.Del(ctx, r.userLockKey(userID))
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("remove debug queue entry from redis: %w", err)
	}
	return nil
}

func (r *Repository) FindRedisQueueCandidate(ctx context.Context, bucket string, excludeUserID string, allowedLanguages []string) (*QueueCandidate, error) {
	if r.redis == nil {
		return nil, nil
	}
	keys := append([]string{bucket}, allowedNeighborBuckets(bucket)...)
	for _, key := range keys {
		members, err := r.redis.ZRangeByScore(ctx, r.queueBucketKey(key), &redis.ZRangeBy{Min: "-inf", Max: "+inf", Count: 25}).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			return nil, fmt.Errorf("scan debug queue bucket: %w", err)
		}
		for _, member := range members {
			candidate, err := r.getRedisQueueEntry(ctx, member)
			if err != nil || candidate == nil {
				continue
			}
			if candidate.UserID == excludeUserID {
				continue
			}
			if len(allowedLanguages) > 0 && !containsString(allowedLanguages, strings.ToLower(candidate.Language)) {
				continue
			}
			return candidate, nil
		}
	}
	return nil, nil
}

func (r *Repository) FindQueuedCandidate(ctx context.Context, bucket string, excludeUserID string, allowedLanguages []string) (*QueueCandidate, error) {
	buckets := append([]string{bucket}, allowedNeighborBuckets(bucket)...)
	if len(allowedLanguages) == 0 {
		allowedLanguages = []string{"cpp"}
	}
	row := r.pool.QueryRow(ctx, `
		SELECT id::text, user_id::text, rating, rating_bucket, language, expires_at, enqueued_at
		FROM matchmaking_queue
		WHERE status = 'queued'
			AND user_id <> $1
			AND expires_at > now()
			AND rating_bucket = ANY($2)
			AND lower(language) = ANY($3)
		ORDER BY enqueued_at ASC
		LIMIT 1
	`, excludeUserID, buckets, allowedLanguages)
	var candidate QueueCandidate
	if err := row.Scan(&candidate.QueueID, &candidate.UserID, &candidate.Rating, &candidate.RatingBucket, &candidate.Language, &candidate.ExpiresAt, &candidate.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find queued debug candidate: %w", err)
	}
	return &candidate, nil
}

func (r *Repository) getRedisQueueEntry(ctx context.Context, queueID string) (*QueueCandidate, error) {
	if r.redis == nil {
		return nil, nil
	}
	data, err := r.redis.HGetAll(ctx, r.queueEntryKey(queueID)).Result()
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	rating, _ := parseInt(data["rating"])
	expiresAt, _ := time.Parse(time.RFC3339Nano, data["expiresAt"])
	createdAt, _ := time.Parse(time.RFC3339Nano, data["createdAt"])
	return &QueueCandidate{
		QueueID:       data["queueId"],
		UserID:        data["userId"],
		Rating:        rating,
		RatingBucket:  data["ratingBucket"],
		Language:      data["language"],
		ExpiresAt:     expiresAt,
		CreatedAt:     createdAt,
		RedisEntryKey: r.queueEntryKey(queueID),
	}, nil
}

func (r *Repository) CreateMatch(ctx context.Context, playerOneUserID string, playerTwoUserID string, questions []Challenge, playerOneRating int, playerTwoRating int, timerSeconds int) (*MatchState, error) {
	if len(questions) == 0 {
		return nil, fmt.Errorf("debug duel match needs at least one question")
	}
	playerOneUsername, playerTwoUsername := playerOneUserID, playerTwoUserID
	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(username, id::text) FROM users WHERE id = $1`, playerOneUserID).Scan(&playerOneUsername)
	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(username, id::text) FROM users WHERE id = $1`, playerTwoUserID).Scan(&playerTwoUsername)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create debug match: %w", err)
	}
	defer tx.Rollback(ctx)

	var matchID string
	err = tx.QueryRow(ctx, `
		INSERT INTO debug_matches (
			challenge_id,
			player_one_user_id,
			player_two_user_id,
			player_one_rating_before,
			player_two_rating_before,
			status,
			phase,
			timer_seconds,
			question_count,
			started_at,
			countdown_started_at,
			match_seed
		)
		VALUES ($1, $2, $3, $4, $5, 'active', 'active', $6, $7, now(), now(), $8)
		RETURNING id::text
	`, questions[0].ID, playerOneUserID, playerTwoUserID, playerOneRating, playerTwoRating, timerSeconds, len(questions), matchSeed(questions)).Scan(&matchID)
	if err != nil {
		return nil, fmt.Errorf("create debug match: %w", err)
	}

	for index, question := range questions {
		openedAtExpr := "NULL"
		if index == 0 {
			openedAtExpr = "now()"
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`
			INSERT INTO debug_match_questions (match_id, question_id, round_no, opened_at)
			VALUES ($1, $2, $3, %s)
		`, openedAtExpr), matchID, question.ID, index+1); err != nil {
			return nil, fmt.Errorf("insert debug match question: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit debug match: %w", err)
	}

	state, err := r.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if state != nil {
		state.Players = []PlayerSummary{
			{UserID: playerOneUserID, Username: playerOneUsername, Rating: playerOneRating, Score: state.scoreFor(playerOneUserID), IsComputer: isComputerUserID(playerOneUserID)},
			{UserID: playerTwoUserID, Username: playerTwoUsername, Rating: playerTwoRating, Score: state.scoreFor(playerTwoUserID), IsComputer: isComputerUserID(playerTwoUserID)},
		}
	}
	return state, nil
}

func (r *Repository) GetMatchByID(ctx context.Context, matchID string) (*MatchState, error) {
	row := r.pool.QueryRow(ctx, matchSelectSQL()+` WHERE m.id = $1`, matchID)
	state, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get debug match: %w", err)
	}
	if err := r.loadMatchDetails(ctx, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (r *Repository) GetMatchByUser(ctx context.Context, userID string) (*MatchState, error) {
	row := r.pool.QueryRow(ctx, matchSelectSQL()+`
		WHERE m.status = 'active' AND (m.player_one_user_id = $1 OR m.player_two_user_id = $1)
		ORDER BY m.created_at DESC
		LIMIT 1
	`, userID)
	state, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get debug match by user: %w", err)
	}
	if err := r.loadMatchDetails(ctx, state); err != nil {
		return nil, err
	}
	return state, nil
}

func matchSelectSQL() string {
	return `
		SELECT
			m.id::text,
			m.status,
			m.phase,
			m.timer_seconds,
			m.question_count,
			m.started_at,
			m.countdown_started_at,
			m.finished_at,
			m.winner_user_id::text,
			m.finish_reason,
			m.created_at,
			m.updated_at,
			c.id::text,
			c.slug,
			c.title,
			c.statement,
			c.buggy_code,
			c.language,
			c.difficulty,
			c.tags,
			c.question_kind,
			c.options,
			c.correct_option_id,
			c.explanation,
			c.visible_tests,
			c.expected_fixes,
			c.hidden_bugs,
			c.status,
			c.time_limit_ms,
			c.created_at,
			c.updated_at,
			u1.id::text,
			COALESCE(u1.username, u1.id::text),
			m.player_one_rating_before,
			COALESCE(m.player_one_solved_at IS NOT NULL, false),
			m.player_one_solved_at,
			u2.id::text,
			COALESCE(u2.username, u2.id::text),
			m.player_two_rating_before,
			COALESCE(m.player_two_solved_at IS NOT NULL, false),
			m.player_two_solved_at
		FROM debug_matches m
		INNER JOIN debug_challenges c ON c.id = m.challenge_id
		LEFT JOIN users u1 ON u1.id = m.player_one_user_id
		LEFT JOIN users u2 ON u2.id = m.player_two_user_id
	`
}

func (r *Repository) ListExpiredMatches(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text
		FROM debug_matches
		WHERE status = 'active'
			AND started_at + make_interval(secs => timer_seconds) <= $1
	`, now)
	if err != nil {
		return nil, fmt.Errorf("list expired debug matches: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan expired debug match: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expired debug matches: %w", err)
	}
	return ids, nil
}

func (r *Repository) RecordAnswer(ctx context.Context, match *MatchState, userID string, questionID string, selectedOptionID string, correct bool) (*Answer, bool, error) {
	if match == nil {
		return nil, false, fmt.Errorf("match not found")
	}
	round := match.currentRound()
	if round == nil || round.QuestionID != questionID {
		return nil, false, fmt.Errorf("question is not active")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin record debug answer: %w", err)
	}
	defer tx.Rollback(ctx)

	var existingWinner *string
	var openedAt *time.Time
	var closedAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT winner_user_id::text, opened_at, closed_at
		FROM debug_match_questions
		WHERE match_id = $1 AND question_id = $2
		FOR UPDATE
	`, match.ID, questionID).Scan(&existingWinner, &openedAt, &closedAt); err != nil {
		return nil, false, fmt.Errorf("lock debug round: %w", err)
	}
	if existingWinner != nil || closedAt != nil {
		return nil, false, ErrRoundClosed
	}

	var duplicateCount int
	if err := tx.QueryRow(ctx, `
		SELECT count(*)
		FROM debug_answers
		WHERE match_id = $1 AND question_id = $2 AND user_id = $3
	`, match.ID, questionID, userID).Scan(&duplicateCount); err != nil {
		return nil, false, fmt.Errorf("check duplicate debug answer: %w", err)
	}
	if duplicateCount > 0 {
		return nil, false, ErrDuplicateAnswer
	}

	points := 0
	roundClosed := false
	if correct {
		points = 1
		roundClosed = true
		if _, err := tx.Exec(ctx, `
			UPDATE debug_match_questions
			SET winner_user_id = $3, opened_at = COALESCE(opened_at, now()), closed_at = now()
			WHERE match_id = $1 AND question_id = $2 AND winner_user_id IS NULL AND closed_at IS NULL
		`, match.ID, questionID, userID); err != nil {
			return nil, false, fmt.Errorf("close won debug round: %w", err)
		}
	}

	var answer Answer
	err = tx.QueryRow(ctx, `
		INSERT INTO debug_answers (
			match_id,
			question_id,
			round_no,
			user_id,
			selected_option_id,
			correct,
			points_awarded,
			response_ms,
			answered_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,now())
		RETURNING id::text, match_id::text, question_id::text, round_no, user_id::text, selected_option_id, correct, points_awarded, response_ms, answered_at
	`, match.ID, questionID, round.RoundNo, userID, strings.ToUpper(strings.TrimSpace(selectedOptionID)), correct, points, responseMs(openedAt)).Scan(
		&answer.ID,
		&answer.MatchID,
		&answer.QuestionID,
		&answer.RoundNo,
		&answer.UserID,
		&answer.SelectedOptionID,
		&answer.Correct,
		&answer.PointsAwarded,
		&answer.ResponseMs,
		&answer.AnsweredAt,
	)
	if err != nil {
		return nil, false, fmt.Errorf("insert debug answer: %w", err)
	}

	if !roundClosed {
		var answerCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(DISTINCT user_id)
			FROM debug_answers
			WHERE match_id = $1 AND question_id = $2
		`, match.ID, questionID).Scan(&answerCount); err != nil {
			return nil, false, fmt.Errorf("count debug round answers: %w", err)
		}
		if answerCount >= len(match.Players) {
			roundClosed = true
			if _, err := tx.Exec(ctx, `
				UPDATE debug_match_questions
				SET opened_at = COALESCE(opened_at, now()), closed_at = now()
				WHERE match_id = $1 AND question_id = $2 AND closed_at IS NULL
			`, match.ID, questionID); err != nil {
				return nil, false, fmt.Errorf("close exhausted debug round: %w", err)
			}
		}
	}

	if roundClosed {
		if err := openNextRound(ctx, tx, match.ID, round.RoundNo+1); err != nil {
			return nil, false, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit debug answer: %w", err)
	}
	return &answer, roundClosed, nil
}

func openNextRound(ctx context.Context, tx pgx.Tx, matchID string, nextRoundNo int) error {
	_, err := tx.Exec(ctx, `
		UPDATE debug_match_questions
		SET opened_at = COALESCE(opened_at, now())
		WHERE match_id = $1
			AND round_no = $2
			AND opened_at IS NULL
			AND closed_at IS NULL
	`, matchID, nextRoundNo)
	if err != nil {
		return fmt.Errorf("open next debug round: %w", err)
	}
	return nil
}

func responseMs(openedAt *time.Time) int {
	if openedAt == nil {
		return 0
	}
	ms := int(time.Since(*openedAt).Milliseconds())
	if ms < 0 {
		return 0
	}
	return ms
}

func (r *Repository) loadMatchDetails(ctx context.Context, state *MatchState) error {
	if state == nil {
		return nil
	}
	if err := r.loadRounds(ctx, state); err != nil {
		return err
	}
	if err := r.loadAnswers(ctx, state); err != nil {
		return err
	}
	state.applyScores()
	state.QuestionCount = len(state.Rounds)
	if current := state.currentRound(); current != nil {
		state.CurrentRoundNo = current.RoundNo
		state.Challenge = current.Question
	} else if len(state.Rounds) > 0 {
		state.CurrentRoundNo = len(state.Rounds) + 1
		state.Challenge = state.Rounds[len(state.Rounds)-1].Question
	}
	return nil
}

func (r *Repository) loadRounds(ctx context.Context, state *MatchState) error {
	rows, err := r.pool.Query(ctx, `
		SELECT
			mq.match_id::text,
			mq.question_id::text,
			mq.round_no,
			mq.winner_user_id::text,
			mq.opened_at,
			mq.closed_at,
			mq.created_at,
			c.id::text,
			c.slug,
			c.title,
			c.statement,
			c.buggy_code,
			c.language,
			c.difficulty,
			c.tags,
			c.question_kind,
			c.options,
			c.correct_option_id,
			c.explanation,
			c.visible_tests,
			c.expected_fixes,
			c.hidden_bugs,
			c.status,
			c.time_limit_ms,
			c.created_at,
			c.updated_at
		FROM debug_match_questions mq
		INNER JOIN debug_challenges c ON c.id = mq.question_id
		WHERE mq.match_id = $1
		ORDER BY mq.round_no ASC
	`, state.ID)
	if err != nil {
		return fmt.Errorf("load debug rounds: %w", err)
	}
	defer rows.Close()

	state.Rounds = []MatchRound{}
	for rows.Next() {
		round, err := scanRound(rows)
		if err != nil {
			return err
		}
		state.Rounds = append(state.Rounds, round)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate debug rounds: %w", err)
	}
	return nil
}

func (r *Repository) loadAnswers(ctx context.Context, state *MatchState) error {
	rows, err := r.pool.Query(ctx, `
		SELECT
			id::text,
			match_id::text,
			question_id::text,
			round_no,
			user_id::text,
			selected_option_id,
			correct,
			points_awarded,
			response_ms,
			answered_at
		FROM debug_answers
		WHERE match_id = $1
		ORDER BY round_no ASC, answered_at ASC
	`, state.ID)
	if err != nil {
		return fmt.Errorf("load debug answers: %w", err)
	}
	defer rows.Close()

	state.Answers = []Answer{}
	for rows.Next() {
		answer, err := scanAnswer(rows)
		if err != nil {
			return err
		}
		state.Answers = append(state.Answers, answer)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate debug answers: %w", err)
	}
	return nil
}

func (r *Repository) MarkMatchFinished(ctx context.Context, matchID string, winnerUserID *string, finishReason string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE debug_matches
		SET status = 'finished', phase = 'finished', finished_at = now(), winner_user_id = $2, finish_reason = $3, updated_at = now()
		WHERE id = $1
			AND status = 'active'
	`, matchID, winnerUserID, finishReason)
	if err != nil {
		return false, fmt.Errorf("mark debug match finished: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) InsertRatingRows(ctx context.Context, rows []ratingRow) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin insert debug ratings: %w", err)
	}
	defer tx.Rollback(ctx)

	for _, row := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO debug_ratings (
				user_id,
				match_id,
				season_id,
				rating_before,
				rating_after,
				rating_delta,
				k_factor,
				result,
				provisional,
				win_streak_after
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (match_id, user_id) DO NOTHING
		`, row.UserID, row.MatchID, row.SeasonID, row.RatingBefore, row.RatingAfter, row.RatingDelta, row.KFactor, row.Result, row.Provisional, row.WinStreakAfter); err != nil {
			return fmt.Errorf("insert debug rating row: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit debug ratings: %w", err)
	}
	return nil
}

type ratingRow struct {
	UserID         string
	MatchID        string
	SeasonID       string
	RatingBefore   int
	RatingAfter    int
	RatingDelta    int
	KFactor        int
	Result         string
	Provisional    bool
	WinStreakAfter int
}

func scanChallenge(row interface{ Scan(dest ...any) error }) (Challenge, error) {
	var challenge Challenge
	var tags []string
	var optionsBytes []byte
	var visibleTestsBytes []byte
	var expectedFixesBytes []byte
	var hiddenBugsBytes []byte
	var correctOptionID *string
	var explanation *string
	if err := row.Scan(
		&challenge.ID,
		&challenge.Slug,
		&challenge.Title,
		&challenge.Statement,
		&challenge.BuggyCode,
		&challenge.Language,
		&challenge.Difficulty,
		&tags,
		&challenge.QuestionKind,
		&optionsBytes,
		&correctOptionID,
		&explanation,
		&visibleTestsBytes,
		&expectedFixesBytes,
		&hiddenBugsBytes,
		&challenge.Status,
		&challenge.TimeLimitMs,
		&challenge.CreatedAt,
		&challenge.UpdatedAt,
	); err != nil {
		return Challenge{}, err
	}
	challenge.Tags = tags
	challenge.CorrectOptionID = derefString(correctOptionID)
	challenge.Explanation = derefString(explanation)
	if err := json.Unmarshal(optionsBytes, &challenge.Options); err != nil {
		return Challenge{}, fmt.Errorf("decode options for debug question %s: %w", challenge.ID, err)
	}
	if err := json.Unmarshal(visibleTestsBytes, &challenge.VisibleTests); err != nil {
		return Challenge{}, fmt.Errorf("decode visible tests for debug question %s: %w", challenge.ID, err)
	}
	if err := json.Unmarshal(expectedFixesBytes, &challenge.ExpectedFixes); err != nil {
		return Challenge{}, fmt.Errorf("decode expected fixes for debug question %s: %w", challenge.ID, err)
	}
	if err := json.Unmarshal(hiddenBugsBytes, &challenge.HiddenBugs); err != nil {
		return Challenge{}, fmt.Errorf("decode hidden bugs for debug question %s: %w", challenge.ID, err)
	}
	return challenge, nil
}

func scanMatch(row interface{ Scan(dest ...any) error }) (*MatchState, error) {
	var state MatchState
	var challengeTags []string
	var optionsBytes []byte
	var visibleTestsBytes []byte
	var expectedFixesBytes []byte
	var hiddenBugsBytes []byte
	var correctOptionID *string
	var explanation *string
	var playerOneSolved bool
	var playerTwoSolved bool
	var playerOneID string
	var playerOneUsername string
	var playerTwoID string
	var playerTwoUsername string
	var playerOneRating int
	var playerTwoRating int
	var playerOneSolvedAt *time.Time
	var playerTwoSolvedAt *time.Time
	if err := row.Scan(
		&state.ID,
		&state.Status,
		&state.Phase,
		&state.TimerSeconds,
		&state.QuestionCount,
		&state.StartedAt,
		&state.CountdownStartedAt,
		&state.FinishedAt,
		&state.WinnerUserID,
		&state.FinishReason,
		&state.CreatedAt,
		&state.UpdatedAt,
		&state.Challenge.ID,
		&state.Challenge.Slug,
		&state.Challenge.Title,
		&state.Challenge.Statement,
		&state.Challenge.BuggyCode,
		&state.Challenge.Language,
		&state.Challenge.Difficulty,
		&challengeTags,
		&state.Challenge.QuestionKind,
		&optionsBytes,
		&correctOptionID,
		&explanation,
		&visibleTestsBytes,
		&expectedFixesBytes,
		&hiddenBugsBytes,
		&state.Challenge.Status,
		&state.Challenge.TimeLimitMs,
		&state.Challenge.CreatedAt,
		&state.Challenge.UpdatedAt,
		&playerOneID,
		&playerOneUsername,
		&playerOneRating,
		&playerOneSolved,
		&playerOneSolvedAt,
		&playerTwoID,
		&playerTwoUsername,
		&playerTwoRating,
		&playerTwoSolved,
		&playerTwoSolvedAt,
	); err != nil {
		return nil, err
	}
	state.Challenge.Tags = challengeTags
	state.Challenge.CorrectOptionID = derefString(correctOptionID)
	state.Challenge.Explanation = derefString(explanation)
	if err := json.Unmarshal(optionsBytes, &state.Challenge.Options); err != nil {
		return nil, fmt.Errorf("decode match options: %w", err)
	}
	if err := json.Unmarshal(visibleTestsBytes, &state.Challenge.VisibleTests); err != nil {
		return nil, fmt.Errorf("decode match visible tests: %w", err)
	}
	if err := json.Unmarshal(expectedFixesBytes, &state.Challenge.ExpectedFixes); err != nil {
		return nil, fmt.Errorf("decode match expected fixes: %w", err)
	}
	if err := json.Unmarshal(hiddenBugsBytes, &state.Challenge.HiddenBugs); err != nil {
		return nil, fmt.Errorf("decode match hidden bugs: %w", err)
	}
	state.Players = []PlayerSummary{
		{UserID: playerOneID, Username: playerOneUsername, Rating: playerOneRating, Solved: playerOneSolved, SolvedAt: playerOneSolvedAt, IsComputer: isComputerUserID(playerOneID)},
		{UserID: playerTwoID, Username: playerTwoUsername, Rating: playerTwoRating, Solved: playerTwoSolved, SolvedAt: playerTwoSolvedAt, IsComputer: isComputerUserID(playerTwoID)},
	}
	state.SecondsRemaining = secondsRemaining(state.StartedAt, state.TimerSeconds)
	return &state, nil
}

func scanRound(row interface{ Scan(dest ...any) error }) (MatchRound, error) {
	var round MatchRound
	challenge, err := scanChallenge(roundScanAdapter{row: row, prefix: []any{
		&round.MatchID,
		&round.QuestionID,
		&round.RoundNo,
		&round.WinnerUserID,
		&round.OpenedAt,
		&round.ClosedAt,
		&round.CreatedAt,
	}})
	if err != nil {
		return MatchRound{}, fmt.Errorf("scan debug round: %w", err)
	}
	round.Question = challenge
	return round, nil
}

type roundScanAdapter struct {
	row    interface{ Scan(dest ...any) error }
	prefix []any
}

func (a roundScanAdapter) Scan(dest ...any) error {
	return a.row.Scan(append(a.prefix, dest...)...)
}

func scanAnswer(row interface{ Scan(dest ...any) error }) (Answer, error) {
	var answer Answer
	if err := row.Scan(
		&answer.ID,
		&answer.MatchID,
		&answer.QuestionID,
		&answer.RoundNo,
		&answer.UserID,
		&answer.SelectedOptionID,
		&answer.Correct,
		&answer.PointsAwarded,
		&answer.ResponseMs,
		&answer.AnsweredAt,
	); err != nil {
		return Answer{}, fmt.Errorf("scan debug answer: %w", err)
	}
	return answer, nil
}

func sanitizeChallengeForClient(challenge Challenge) Challenge {
	challenge.CorrectOptionID = ""
	challenge.Explanation = ""
	challenge.ExpectedFixes = nil
	challenge.HiddenBugs = nil
	return challenge
}

func (m *MatchState) currentRound() *MatchRound {
	if m == nil {
		return nil
	}
	for index := range m.Rounds {
		if m.Rounds[index].OpenedAt != nil && m.Rounds[index].ClosedAt == nil {
			return &m.Rounds[index]
		}
	}
	return nil
}

func (m *MatchState) applyScores() {
	if m == nil {
		return
	}
	scores := m.scores()
	for index := range m.Players {
		m.Players[index].Score = scores[m.Players[index].UserID]
	}
}

func (m *MatchState) scores() map[string]int {
	scores := map[string]int{}
	if m == nil {
		return scores
	}
	for _, player := range m.Players {
		scores[player.UserID] = 0
	}
	for _, answer := range m.Answers {
		scores[answer.UserID] += answer.PointsAwarded
	}
	return scores
}

func (m *MatchState) scoreFor(userID string) int {
	if m == nil {
		return 0
	}
	return m.scores()[userID]
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func matchSeed(questions []Challenge) string {
	slugs := make([]string, 0, len(questions))
	for _, question := range questions {
		slugs = append(slugs, question.Slug)
	}
	return strings.Join(slugs, "|")
}

func parseInt(value string) (int, bool) {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func bucketForRating(rating int) string {
	width := 100
	switch {
	case rating < 1200:
		width = 75
	case rating < 1800:
		width = 100
	default:
		width = 120
	}
	base := (rating / width) * width
	return fmt.Sprintf("%d-%d", base, base+width-1)
}

func allowedNeighborBuckets(bucket string) []string {
	parts := strings.Split(bucket, "-")
	if len(parts) != 2 {
		return nil
	}
	start, ok := parseInt(parts[0])
	if !ok {
		return nil
	}
	width := 100
	if end, ok := parseInt(parts[1]); ok {
		width = end - start + 1
	}
	return []string{
		fmt.Sprintf("%d-%d", start-width, start-1),
		fmt.Sprintf("%d-%d", start+width, start+(2*width)-1),
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func currentSeasonID(now time.Time) string {
	season := "s1"
	if now.Month() >= time.July {
		season = "s2"
	}
	return fmt.Sprintf("%d-%s", now.Year(), season)
}

func clamp(value, minValue, maxValue int) int {
	return int(math.Max(float64(minValue), math.Min(float64(maxValue), float64(value))))
}

func sortByBestScore(entries []LeaderboardEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Rating == entries[j].Rating {
			return entries[i].Matches > entries[j].Matches
		}
		return entries[i].Rating > entries[j].Rating
	})
}

func secondsRemaining(startedAt *time.Time, timerSeconds int) int {
	if startedAt == nil || timerSeconds <= 0 {
		return timerSeconds
	}
	remaining := timerSeconds - int(time.Since(*startedAt).Seconds())
	if remaining < 0 {
		return 0
	}
	return remaining
}
