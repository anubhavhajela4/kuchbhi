package planner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) LoadPlanSnapshot(ctx context.Context, userID string, planDate string) (*Plan, error) {
	if r == nil || r.pool == nil {
		return nil, nil
	}

	var payload []byte
	err := r.pool.QueryRow(ctx, `
		SELECT payload
		FROM study_plan_snapshots
		WHERE user_id = $1
			AND plan_date = $2
	`, userID, planDate).Scan(&payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isUndefinedTable(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("load study plan snapshot: %w", err)
	}

	plan, err := decodePlanSnapshot(payload)
	if err != nil {
		return nil, err
	}
	return plan, nil
}

func (r *Repository) LoadPlanSnapshotsBefore(ctx context.Context, userID string, beforeDate string, limit int) ([]*Plan, error) {
	if r == nil || r.pool == nil {
		return []*Plan{}, nil
	}
	if limit <= 0 {
		limit = 7
	}

	rows, err := r.pool.Query(ctx, `
		SELECT payload
		FROM study_plan_snapshots
		WHERE user_id = $1
			AND plan_date < $2
		ORDER BY plan_date DESC
		LIMIT $3
	`, userID, beforeDate, limit)
	if err != nil {
		if isUndefinedTable(err) {
			return []*Plan{}, nil
		}
		return nil, fmt.Errorf("load study plan history snapshots: %w", err)
	}
	defer rows.Close()

	plans := []*Plan{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan study plan snapshot: %w", err)
		}
		plan, err := decodePlanSnapshot(payload)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate study plan snapshots: %w", err)
	}

	return plans, nil
}

func (r *Repository) StorePlanSnapshot(ctx context.Context, userID string, plan *Plan) error {
	if r == nil || r.pool == nil || plan == nil || strings.TrimSpace(plan.Date) == "" {
		return nil
	}

	payload, err := json.Marshal(planSnapshotPayload(plan))
	if err != nil {
		return fmt.Errorf("encode study plan snapshot: %w", err)
	}

	generatedAt := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339, plan.GeneratedAt); err == nil {
		generatedAt = parsed.UTC()
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO study_plan_snapshots (
			user_id,
			plan_date,
			payload,
			generated_at
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, plan_date)
		DO UPDATE SET
			payload = EXCLUDED.payload,
			generated_at = EXCLUDED.generated_at,
			updated_at = now()
	`, userID, plan.Date, payload, generatedAt)
	if err != nil {
		if isUndefinedTable(err) {
			return nil
		}
		return fmt.Errorf("store study plan snapshot: %w", err)
	}

	return nil
}

func (r *Repository) LoadPracticeContext(ctx context.Context, userID string, limit int) (PracticeContext, error) {
	if limit <= 0 {
		limit = 10
	}

	context := PracticeContext{
		SolvedKeys:   map[string]struct{}{},
		SolvedURLs:   map[string]struct{}{},
		RecentSolved: []PracticeProblem{},
	}
	if r == nil || r.pool == nil {
		return context, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT
			submissions.platform::text,
			COALESCE(problems.external_id, ''),
			COALESCE(problems.url, '')
		FROM submissions
		INNER JOIN connected_profiles profiles
			ON profiles.id = submissions.connected_profile_id
		LEFT JOIN problems
			ON problems.id = submissions.problem_id
		WHERE submissions.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
			AND lower(submissions.verdict) = ANY($2)
	`, userID, acceptedVerdicts())
	if err != nil {
		return context, fmt.Errorf("load solved problem keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var platform string
		var externalID string
		var url string
		if err := rows.Scan(&platform, &externalID, &url); err != nil {
			return context, fmt.Errorf("scan solved problem key: %w", err)
		}
		if key := problemKey(platform, externalID); key != "" {
			context.SolvedKeys[key] = struct{}{}
		}
		if normalizedURL := normalizeURL(url); normalizedURL != "" {
			context.SolvedURLs[normalizedURL] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return context, fmt.Errorf("iterate solved problem keys: %w", err)
	}

	recentRows, err := r.pool.Query(ctx, `
		WITH accepted AS (
			SELECT
				submissions.platform::text AS platform,
				COALESCE(problems.external_id, '') AS external_id,
				COALESCE(problems.title, submissions.external_id) AS title,
				COALESCE(problems.url, '') AS url,
				problems.difficulty,
				COALESCE(problems.tags, '{}'::text[]) AS tags,
				submissions.submitted_at,
				row_number() OVER (
					PARTITION BY submissions.platform, COALESCE(problems.external_id, submissions.external_id)
					ORDER BY submissions.submitted_at DESC
				) AS row_number
			FROM submissions
			INNER JOIN connected_profiles profiles
				ON profiles.id = submissions.connected_profile_id
			LEFT JOIN problems
				ON problems.id = submissions.problem_id
			WHERE submissions.user_id = $1
				AND profiles.user_id = $1
				AND profiles.status = 'active'
				AND lower(submissions.verdict) = ANY($2)
		)
		SELECT
			platform,
			external_id,
			title,
			url,
			difficulty,
			tags,
			submitted_at
		FROM accepted
		WHERE row_number = 1
		ORDER BY submitted_at DESC
		LIMIT $3
	`, userID, acceptedVerdicts(), limit)
	if err != nil {
		return context, fmt.Errorf("load recent solved practice: %w", err)
	}
	defer recentRows.Close()

	for recentRows.Next() {
		var item PracticeProblem
		if err := recentRows.Scan(
			&item.Platform,
			&item.ExternalID,
			&item.Title,
			&item.URL,
			&item.Difficulty,
			&item.Tags,
			&item.SolvedAt,
		); err != nil {
			return context, fmt.Errorf("scan recent solved practice: %w", err)
		}
		context.RecentSolved = append(context.RecentSolved, item)
	}
	if err := recentRows.Err(); err != nil {
		return context, fmt.Errorf("iterate recent solved practice: %w", err)
	}

	return context, nil
}

func (r *Repository) LoadStoredProblemCandidates(ctx context.Context, userID string, topics []string, low int, high int, limit int) ([]problemCandidate, error) {
	if r == nil || r.pool == nil {
		return []problemCandidate{}, nil
	}
	if limit <= 0 {
		limit = 80
	}
	if low <= 0 {
		low = 800
	}
	if high <= 0 {
		high = low + 400
	}
	minDifficulty := max(1, low-350)
	maxDifficulty := high + 350

	rows, err := r.pool.Query(ctx, `
		SELECT
			problems.platform::text,
			problems.external_id,
			problems.title,
			COALESCE(problems.url, ''),
			problems.difficulty,
			COALESCE(problems.tags, '{}'::text[])
		FROM problems
		WHERE problems.difficulty IS NOT NULL
			AND problems.difficulty BETWEEN $2 AND $3
			AND NOT EXISTS (
				SELECT 1
				FROM submissions
				WHERE submissions.user_id = $1
					AND submissions.problem_id = problems.id
					AND lower(submissions.verdict) = ANY($4)
			)
		ORDER BY problems.updated_at DESC
		LIMIT $5
	`, userID, minDifficulty, maxDifficulty, acceptedVerdicts(), limit*4)
	if err != nil {
		return nil, fmt.Errorf("load stored planner problem candidates: %w", err)
	}
	defer rows.Close()

	allowedTopics := normalizedTopicSet(topics)
	candidates := []problemCandidate{}
	for rows.Next() {
		var platform string
		var externalID string
		var title string
		var url string
		var difficulty *int
		var tags []string
		if err := rows.Scan(&platform, &externalID, &title, &url, &difficulty, &tags); err != nil {
			return nil, fmt.Errorf("scan stored planner problem candidate: %w", err)
		}
		if difficulty == nil {
			continue
		}

		topic, ok := matchingStoredTopic(tags, allowedTopics)
		if !ok {
			continue
		}
		if strings.TrimSpace(url) == "" {
			url = problemURL(platform, externalID)
		}
		if strings.TrimSpace(url) == "" || strings.TrimSpace(title) == "" {
			continue
		}

		candidates = append(candidates, problemCandidate{
			title:      title,
			platform:   platform,
			externalID: externalID,
			topic:      topic,
			difficulty: difficultyLabel(platform, *difficulty),
			rating:     *difficulty,
			url:        url,
			teaches:    storedProblemTeaches(topic, platform),
			source:     "stored-problemset",
		})
		if len(candidates) == limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stored planner problem candidates: %w", err)
	}

	return candidates, nil
}

func (r *Repository) LoadCompletions(ctx context.Context, userID string, planDate string) (map[string]*time.Time, error) {
	result := map[string]*time.Time{}
	if r == nil || r.pool == nil {
		return result, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT item_id, completed_at
		FROM study_plan_item_completions
		WHERE user_id = $1
			AND plan_date = $2
	`, userID, planDate)
	if err != nil {
		if isUndefinedTable(err) {
			return result, nil
		}
		return nil, fmt.Errorf("load study plan completions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var itemID string
		var completedAt time.Time
		if err := rows.Scan(&itemID, &completedAt); err != nil {
			return nil, fmt.Errorf("scan study plan completion: %w", err)
		}
		value := completedAt.UTC()
		result[itemID] = &value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate study plan completions: %w", err)
	}

	return result, nil
}

func isUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42P01"
}

func (r *Repository) SetCompletion(ctx context.Context, userID string, planDate string, itemID string, completed bool) (*time.Time, error) {
	if r == nil || r.pool == nil {
		return nil, nil
	}
	if strings.TrimSpace(itemID) == "" {
		return nil, fmt.Errorf("study plan item id is required")
	}

	if !completed {
		_, err := r.pool.Exec(ctx, `
			DELETE FROM study_plan_item_completions
			WHERE user_id = $1
				AND plan_date = $2
				AND item_id = $3
		`, userID, planDate, itemID)
		if err != nil {
			return nil, fmt.Errorf("clear study plan completion: %w", err)
		}
		return nil, nil
	}

	var completedAt time.Time
	if err := r.pool.QueryRow(ctx, `
		INSERT INTO study_plan_item_completions (
			user_id,
			plan_date,
			item_id,
			completed_at
		)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (user_id, plan_date, item_id)
		DO UPDATE SET
			completed_at = study_plan_item_completions.completed_at,
			updated_at = now()
		RETURNING completed_at
	`, userID, planDate, itemID).Scan(&completedAt); err != nil {
		return nil, fmt.Errorf("set study plan completion: %w", err)
	}

	value := completedAt.UTC()
	return &value, nil
}

func acceptedVerdicts() []string {
	return []string{"ok", "accepted", "ac", "correct", "correct answer", "passed"}
}

func matchingStoredTopic(tags []string, allowed map[string]string) (string, bool) {
	for _, tag := range tags {
		normalized := normalizePracticeTopic(tag)
		if topic, ok := allowed[normalized]; ok {
			return topic, true
		}
	}
	return "", false
}

func normalizedTopicSet(topics []string) map[string]string {
	result := map[string]string{}
	for _, topic := range topics {
		if strings.TrimSpace(topic) == "" {
			continue
		}
		result[normalizePracticeTopic(topic)] = topic
	}
	return result
}

func normalizeURL(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	return strings.TrimRight(value, "/")
}

func problemURL(platform string, externalID string) string {
	switch platform {
	case "leetcode":
		if strings.TrimSpace(externalID) == "" {
			return ""
		}
		return "https://leetcode.com/problems/" + strings.TrimSpace(externalID) + "/"
	case "codeforces":
		parts := strings.SplitN(externalID, ":", 2)
		if len(parts) != 2 {
			return ""
		}
		return fmt.Sprintf("https://codeforces.com/problemset/problem/%s/%s", strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	default:
		return ""
	}
}

func difficultyLabel(platform string, value int) string {
	if platform == "leetcode" {
		switch value {
		case 1:
			return "Easy"
		case 2:
			return "Medium"
		case 3:
			return "Hard"
		}
	}
	return fmt.Sprintf("%d", value)
}

func storedProblemTeaches(topic string, platform string) string {
	if platform == "codeforces" {
		return fmt.Sprintf("Applying %s under contest constraints with implementation pressure.", topic)
	}
	return fmt.Sprintf("Practicing the core %s pattern on a problem not found in your solved history.", topic)
}

func decodePlanSnapshot(payload []byte) (*Plan, error) {
	var plan Plan
	if err := json.Unmarshal(payload, &plan); err != nil {
		return nil, fmt.Errorf("decode study plan snapshot: %w", err)
	}
	if plan.Items == nil {
		plan.Items = []PlanItem{}
	}
	if plan.Videos == nil {
		plan.Videos = []VideoRecommendation{}
	}
	if plan.KeyPoints == nil {
		plan.KeyPoints = []string{}
	}
	if plan.SelectionLogic == nil {
		plan.SelectionLogic = []string{}
	}
	if plan.CoachNotes == nil {
		plan.CoachNotes = []string{}
	}
	if plan.RecentVariety.AvoidedTopics == nil {
		plan.RecentVariety.AvoidedTopics = []string{}
	}
	if plan.RecentVariety.TopicMix == nil {
		plan.RecentVariety.TopicMix = []TopicFrequency{}
	}
	if plan.MicroLesson.Checklist == nil {
		plan.MicroLesson.Checklist = []string{}
	}
	return &plan, nil
}

func planSnapshotPayload(plan *Plan) Plan {
	snapshot := *plan
	snapshot.Items = make([]PlanItem, len(plan.Items))
	for index, item := range plan.Items {
		item.CompletedAt = nil
		snapshot.Items[index] = item
	}
	return snapshot
}

type PracticeContext struct {
	SolvedKeys   map[string]struct{}
	SolvedURLs   map[string]struct{}
	RecentSolved []PracticeProblem
}

type PracticeProblem struct {
	Platform   string
	ExternalID string
	Title      string
	URL        string
	Difficulty *int
	Tags       []string
	SolvedAt   time.Time
}
