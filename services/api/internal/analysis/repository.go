package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

type profileAnalysisData struct {
	Platforms      []platformAnalysisData
	Ratings        []analysisRatingEvent
	RecentProblems []analysisRecentProblem
	Snapshots      []analysisSnapshot
}

type platformAnalysisData struct {
	Platform               string
	Handle                 string
	Status                 string
	DataConfidence         string
	LastSyncedAt           *time.Time
	TotalSolved            int
	EasySolved             int
	MediumSolved           int
	HardSolved             int
	TopicStats             []analysisTopicStat
	ContestRanking         analysisContestRanking
	DifficultyDistribution map[string]int
	Window7Days            profilesync.ActivityWindow
	Window30Days           profilesync.ActivityWindow
	DataNotes              []string
}

type analysisTopicStat struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Solved   int    `json:"solved"`
}

type analysisContestRanking struct {
	CurrentRating *int
	MaxRating     *int
}

type analysisRatingEvent struct {
	Platform  string
	NewRating int
	RatedAt   time.Time
}

type analysisRecentProblem struct {
	Platform    string
	Title       string
	ExternalID  string
	URL         string
	Verdict     string
	SubmittedAt time.Time
	Difficulty  *int
	Tags        []string
}

type analysisSnapshot struct {
	CreatedAt  time.Time
	WeakTopics []snapshotTopicSignal
}

type snapshotTopicSignal struct {
	Topic    string
	Score    int
	HasScore bool
}

func (r *Repository) LoadProfileAnalysisData(ctx context.Context, userID string) (*profileAnalysisData, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			profiles.platform::text,
			profiles.handle,
			profiles.status::text,
			profiles.data_confidence::text,
			profiles.last_synced_at,
			COALESCE(stats.total_solved, 0),
			COALESCE(stats.easy_solved, 0),
			COALESCE(stats.medium_solved, 0),
			COALESCE(stats.hard_solved, 0),
			COALESCE(stats.topic_stats, '[]'::jsonb),
			COALESCE(stats.contest_ranking, '{}'::jsonb),
			COALESCE(activity.difficulty_distribution, '{}'::jsonb),
			COALESCE(activity.window_7_days, '{}'::jsonb),
			COALESCE(activity.window_30_days, '{}'::jsonb),
			COALESCE(activity.data_notes, '{}'::text[])
		FROM connected_profiles profiles
		LEFT JOIN platform_profile_stats stats
			ON stats.connected_profile_id = profiles.id
		LEFT JOIN platform_activity_summaries activity
			ON activity.connected_profile_id = profiles.id
		WHERE profiles.user_id = $1
		ORDER BY profiles.platform ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("load analysis profile rows: %w", err)
	}
	defer rows.Close()

	data := &profileAnalysisData{
		Platforms:      []platformAnalysisData{},
		Ratings:        []analysisRatingEvent{},
		RecentProblems: []analysisRecentProblem{},
		Snapshots:      []analysisSnapshot{},
	}
	for rows.Next() {
		var item platformAnalysisData
		var topicStatsBytes []byte
		var contestRankingBytes []byte
		var difficultyBytes []byte
		var window7Bytes []byte
		var window30Bytes []byte

		if err := rows.Scan(
			&item.Platform,
			&item.Handle,
			&item.Status,
			&item.DataConfidence,
			&item.LastSyncedAt,
			&item.TotalSolved,
			&item.EasySolved,
			&item.MediumSolved,
			&item.HardSolved,
			&topicStatsBytes,
			&contestRankingBytes,
			&difficultyBytes,
			&window7Bytes,
			&window30Bytes,
			&item.DataNotes,
		); err != nil {
			return nil, fmt.Errorf("scan analysis profile row: %w", err)
		}

		item.TopicStats = decodeAnalysisTopicStats(topicStatsBytes)
		item.ContestRanking = decodeAnalysisContestRanking(contestRankingBytes)
		item.DifficultyDistribution = decodeIntMap(difficultyBytes)
		item.Window7Days = decodeActivityWindow(window7Bytes)
		item.Window30Days = decodeActivityWindow(window30Bytes)
		data.Platforms = append(data.Platforms, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analysis profile rows: %w", err)
	}

	ratingRows, err := r.pool.Query(ctx, `
		SELECT
			events.platform::text,
			events.new_rating,
			events.rated_at
		FROM rating_events events
		INNER JOIN connected_profiles profiles
			ON profiles.id = events.connected_profile_id
		WHERE events.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
		ORDER BY events.platform ASC, events.rated_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("load analysis rating rows: %w", err)
	}
	defer ratingRows.Close()

	for ratingRows.Next() {
		var event analysisRatingEvent
		if err := ratingRows.Scan(&event.Platform, &event.NewRating, &event.RatedAt); err != nil {
			return nil, fmt.Errorf("scan analysis rating row: %w", err)
		}
		data.Ratings = append(data.Ratings, event)
	}
	if err := ratingRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analysis rating rows: %w", err)
	}

	recentProblems, err := r.loadRecentProblems(ctx, userID, 25)
	if err != nil {
		return nil, err
	}
	data.RecentProblems = recentProblems

	snapshots, err := r.loadAnalysisSnapshots(ctx, userID, 5)
	if err != nil {
		return nil, err
	}
	data.Snapshots = snapshots

	return data, nil
}

func (r *Repository) loadRecentProblems(ctx context.Context, userID string, limit int) ([]analysisRecentProblem, error) {
	if limit <= 0 {
		limit = 25
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			submissions.platform::text,
			COALESCE(problems.title, submissions.external_id),
			COALESCE(problems.external_id, submissions.external_id),
			COALESCE(problems.url, ''),
			submissions.verdict,
			submissions.submitted_at,
			problems.difficulty,
			COALESCE(problems.tags, '{}'::text[])
		FROM submissions
		INNER JOIN connected_profiles profiles
			ON profiles.id = submissions.connected_profile_id
		LEFT JOIN problems
			ON problems.id = submissions.problem_id
		WHERE submissions.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
		ORDER BY submissions.submitted_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("load analysis recent problems: %w", err)
	}
	defer rows.Close()

	result := []analysisRecentProblem{}
	for rows.Next() {
		var item analysisRecentProblem
		if err := rows.Scan(
			&item.Platform,
			&item.Title,
			&item.ExternalID,
			&item.URL,
			&item.Verdict,
			&item.SubmittedAt,
			&item.Difficulty,
			&item.Tags,
		); err != nil {
			return nil, fmt.Errorf("scan analysis recent problem: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analysis recent problems: %w", err)
	}

	return result, nil
}

func (r *Repository) loadAnalysisSnapshots(ctx context.Context, userID string, limit int) ([]analysisSnapshot, error) {
	if limit <= 0 {
		limit = 5
	}

	rows, err := r.pool.Query(ctx, `
		SELECT weak_topics, created_at
		FROM analysis_snapshots
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("load analysis snapshots: %w", err)
	}
	defer rows.Close()

	result := []analysisSnapshot{}
	for rows.Next() {
		var weakTopicsBytes []byte
		var item analysisSnapshot
		if err := rows.Scan(&weakTopicsBytes, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan analysis snapshot: %w", err)
		}
		item.WeakTopics = decodeSnapshotTopicSignals(weakTopicsBytes)
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analysis snapshots: %w", err)
	}

	return result, nil
}

func decodeAnalysisTopicStats(payload []byte) []analysisTopicStat {
	var decoded []analysisTopicStat
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return []analysisTopicStat{}
	}

	result := make([]analysisTopicStat, 0, len(decoded))
	for _, item := range decoded {
		item.Name = strings.TrimSpace(item.Name)
		if item.Name == "" || item.Solved <= 0 {
			continue
		}
		if item.Slug == "" {
			item.Slug = strings.ToLower(strings.ReplaceAll(item.Name, " ", "-"))
		}
		result = append(result, item)
	}

	return result
}

func decodeAnalysisContestRanking(payload []byte) analysisContestRanking {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(payload, &raw); err != nil {
		return analysisContestRanking{}
	}

	return analysisContestRanking{
		CurrentRating: firstJSONInt(raw, "currentRating", "rating"),
		MaxRating:     firstJSONInt(raw, "maxRating", "highestRating", "dsaHighestRating"),
	}
}

func decodeIntMap(payload []byte) map[string]int {
	var decoded map[string]int
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return map[string]int{}
	}
	if decoded == nil {
		return map[string]int{}
	}

	return decoded
}

func decodeActivityWindow(payload []byte) profilesync.ActivityWindow {
	var decoded profilesync.ActivityWindow
	_ = json.Unmarshal(payload, &decoded)
	return decoded
}

func decodeSnapshotTopicSignals(payload []byte) []snapshotTopicSignal {
	var names []string
	if err := json.Unmarshal(payload, &names); err == nil {
		result := make([]snapshotTopicSignal, 0, len(names))
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			result = append(result, snapshotTopicSignal{Topic: name})
		}
		return result
	}

	var details []TopicSignalDetail
	if err := json.Unmarshal(payload, &details); err == nil {
		result := make([]snapshotTopicSignal, 0, len(details))
		for _, detail := range details {
			if strings.TrimSpace(detail.Topic) == "" {
				continue
			}
			result = append(result, snapshotTopicSignal{Topic: detail.Topic, Score: detail.Score, HasScore: true})
		}
		return result
	}

	return []snapshotTopicSignal{}
}

func firstJSONInt(values map[string]json.RawMessage, keys ...string) *int {
	for _, key := range keys {
		value, ok := values[key]
		if !ok || string(value) == "null" {
			continue
		}

		var number int
		if err := json.Unmarshal(value, &number); err == nil {
			return &number
		}
	}

	return nil
}

func (r *Repository) CodeforcesTagDistribution(ctx context.Context, userID string, limit int) (int, []TagCount, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var totalSolved int
	if err := r.pool.QueryRow(ctx, `
		WITH solved AS (
			SELECT DISTINCT COALESCE(problem_id::text, external_id) AS solved_key
			FROM submissions
			WHERE user_id = $1
				AND platform = 'codeforces'
				AND lower(verdict) = 'ok'
		)
		SELECT count(*)
		FROM solved
	`, userID).Scan(&totalSolved); err != nil {
		return 0, nil, fmt.Errorf("count codeforces solved problems: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		WITH solved AS (
			SELECT DISTINCT problem_id
			FROM submissions
			WHERE user_id = $1
				AND platform = 'codeforces'
				AND lower(verdict) = 'ok'
				AND problem_id IS NOT NULL
		)
		SELECT
			tag,
			count(*)::int AS solved_count
		FROM solved
		INNER JOIN problems p ON p.id = solved.problem_id
		CROSS JOIN LATERAL unnest(p.tags) AS tag
		GROUP BY tag
		ORDER BY solved_count DESC, tag ASC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return 0, nil, fmt.Errorf("list codeforces tag distribution: %w", err)
	}
	defer rows.Close()

	tags := []TagCount{}
	for rows.Next() {
		var item TagCount
		if err := rows.Scan(&item.Tag, &item.SolvedCount); err != nil {
			return 0, nil, fmt.Errorf("scan codeforces tag distribution: %w", err)
		}
		tags = append(tags, item)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("iterate codeforces tag distribution: %w", err)
	}

	return totalSolved, tags, nil
}

func (r *Repository) CodeforcesSolvedProblems(ctx context.Context, userID string, filters SolvedProblemFilters) (int, []SolvedProblem, error) {
	if filters.Limit <= 0 || filters.Limit > 200 {
		filters.Limit = 50
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	sortOrder := "solved_at DESC"
	if strings.EqualFold(filters.Sort, "rating") {
		sortOrder = "rating DESC NULLS LAST, solved_at DESC"
	}

	where := []string{"s.user_id = $1", "s.platform = 'codeforces'", "lower(s.verdict) = 'ok'", "s.problem_id IS NOT NULL"}
	args := []any{userID}
	argIndex := 2

	if strings.TrimSpace(filters.Tag) != "" {
		where = append(where, fmt.Sprintf("$%d = ANY(p.tags)", argIndex))
		args = append(args, strings.TrimSpace(filters.Tag))
		argIndex++
	}
	if filters.RatingMin != nil {
		where = append(where, fmt.Sprintf("p.difficulty >= $%d", argIndex))
		args = append(args, *filters.RatingMin)
		argIndex++
	}
	if filters.RatingMax != nil {
		where = append(where, fmt.Sprintf("p.difficulty <= $%d", argIndex))
		args = append(args, *filters.RatingMax)
		argIndex++
	}

	whereClause := strings.Join(where, " AND ")

	countQuery := fmt.Sprintf(`
		WITH solved AS (
			SELECT DISTINCT ON (s.problem_id)
				s.problem_id
			FROM submissions s
			INNER JOIN problems p ON p.id = s.problem_id
			WHERE %s
			ORDER BY s.problem_id, s.submitted_at DESC
		)
		SELECT count(*)
		FROM solved
	`, whereClause)

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return 0, nil, fmt.Errorf("count codeforces solved problems list: %w", err)
	}

	args = append(args, filters.Limit, filters.Offset)
	limitIndex := argIndex
	offsetIndex := argIndex + 1

	query := fmt.Sprintf(`
		WITH solved AS (
			SELECT DISTINCT ON (s.problem_id)
				p.external_id,
				p.title,
				COALESCE(p.url, '') AS url,
				p.difficulty,
				p.tags,
				s.submitted_at AS solved_at
			FROM submissions s
			INNER JOIN problems p ON p.id = s.problem_id
			WHERE %s
			ORDER BY s.problem_id, s.submitted_at DESC
		)
		SELECT
			external_id,
			title,
			url,
			difficulty,
			tags,
			solved_at
		FROM solved
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, sortOrder, limitIndex, offsetIndex)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return 0, nil, fmt.Errorf("list codeforces solved problems: %w", err)
	}
	defer rows.Close()

	items := []SolvedProblem{}
	for rows.Next() {
		var item SolvedProblem
		var solvedAt time.Time
		if err := rows.Scan(&item.ExternalID, &item.Title, &item.URL, &item.Rating, &item.Tags, &solvedAt); err != nil {
			return 0, nil, fmt.Errorf("scan codeforces solved problem: %w", err)
		}
		item.SolvedAt = solvedAt.UTC().Format(time.RFC3339)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("iterate codeforces solved problems: %w", err)
	}

	return total, items, nil
}

func (r *Repository) CodeforcesSummary(ctx context.Context, userID string) (*CodeforcesSummaryResponse, error) {
	response := &CodeforcesSummaryResponse{Platform: "codeforces", StrongTopics: []TagCount{}, WeakTopics: []TagCount{}}

	if err := r.pool.QueryRow(ctx, `
		WITH solved AS (
			SELECT DISTINCT COALESCE(problem_id::text, external_id) AS solved_key
			FROM submissions
			WHERE user_id = $1
				AND platform = 'codeforces'
				AND lower(verdict) = 'ok'
		)
		SELECT count(*)
		FROM solved
	`, userID).Scan(&response.TotalSolved); err != nil {
		return nil, fmt.Errorf("count codeforces solved summary: %w", err)
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE lower(verdict) = 'ok')::int AS accepted_30,
			count(*)::int AS submissions_30
		FROM submissions
		WHERE user_id = $1
			AND platform = 'codeforces'
			AND submitted_at >= now() - interval '30 days'
	`, userID).Scan(&response.Accepted30Days, &response.Submissions30Days); err != nil {
		return nil, fmt.Errorf("compute codeforces 30 day summary: %w", err)
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)::int
		FROM (
			SELECT DISTINCT date_trunc('day', submitted_at)
			FROM submissions
			WHERE user_id = $1
				AND platform = 'codeforces'
				AND submitted_at >= now() - interval '7 days'
		) days
	`, userID).Scan(&response.ActiveDays7); err != nil {
		return nil, fmt.Errorf("compute codeforces active days: %w", err)
	}

	var currentRating *int
	if err := r.pool.QueryRow(ctx, `
		SELECT new_rating
		FROM rating_events
		WHERE user_id = $1
			AND platform = 'codeforces'
		ORDER BY rated_at DESC
		LIMIT 1
	`, userID).Scan(&currentRating); err == nil {
		response.CurrentRating = currentRating
	}

	var latest90 *int
	var earliest90 *int
	if err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT new_rating FROM rating_events WHERE user_id = $1 AND platform = 'codeforces' AND rated_at >= now() - interval '90 days' ORDER BY rated_at DESC LIMIT 1),
			(SELECT new_rating FROM rating_events WHERE user_id = $1 AND platform = 'codeforces' AND rated_at >= now() - interval '90 days' ORDER BY rated_at ASC LIMIT 1)
	`, userID).Scan(&latest90, &earliest90); err == nil && latest90 != nil && earliest90 != nil {
		response.RatingChange90Days = *latest90 - *earliest90
	}

	tags, err := r.topAndBottomTags(ctx, userID, 3)
	if err != nil {
		return nil, err
	}
	response.StrongTopics = tags.strong
	response.WeakTopics = tags.weak
	response.RecommendedDifficulty = recommendedDifficultyBand(response.CurrentRating)

	return response, nil
}

type tagStrength struct {
	strong []TagCount
	weak   []TagCount
}

func (r *Repository) topAndBottomTags(ctx context.Context, userID string, limit int) (tagStrength, error) {
	rows, err := r.pool.Query(ctx, `
		WITH solved AS (
			SELECT DISTINCT s.problem_id
			FROM submissions s
			WHERE s.user_id = $1
				AND s.platform = 'codeforces'
				AND lower(s.verdict) = 'ok'
				AND s.problem_id IS NOT NULL
		)
		SELECT
			tag,
			count(*)::int AS solved_count
		FROM solved
		INNER JOIN problems p ON p.id = solved.problem_id
		CROSS JOIN LATERAL unnest(p.tags) AS tag
		GROUP BY tag
		ORDER BY solved_count DESC, tag ASC
	`, userID)
	if err != nil {
		return tagStrength{}, fmt.Errorf("list codeforces summary tags: %w", err)
	}
	defer rows.Close()

	all := []TagCount{}
	for rows.Next() {
		var item TagCount
		if err := rows.Scan(&item.Tag, &item.SolvedCount); err != nil {
			return tagStrength{}, fmt.Errorf("scan codeforces summary tag: %w", err)
		}
		all = append(all, item)
	}
	if err := rows.Err(); err != nil {
		return tagStrength{}, fmt.Errorf("iterate codeforces summary tags: %w", err)
	}

	if limit > len(all) {
		limit = len(all)
	}

	strong := append([]TagCount(nil), all[:limit]...)
	weak := make([]TagCount, 0, limit)
	for index := len(all) - 1; index >= 0 && len(weak) < limit; index-- {
		weak = append(weak, all[index])
	}

	return tagStrength{strong: strong, weak: weak}, nil
}

func recommendedDifficultyBand(rating *int) string {
	if rating == nil || *rating <= 0 {
		return "1200-1400"
	}

	switch {
	case *rating < 1200:
		return "1000-1200"
	case *rating < 1400:
		return "1200-1400"
	case *rating < 1700:
		return "1400-1700"
	case *rating < 2000:
		return "1700-2000"
	default:
		return "2000+"
	}
}
