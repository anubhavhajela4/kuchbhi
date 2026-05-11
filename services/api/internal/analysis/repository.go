package analysis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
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
