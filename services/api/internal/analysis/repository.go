package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/jackc/pgx/v5"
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
}

type platformAnalysisData struct {
	Platform               string
	Handle                 string
	Status                 string
	DataConfidence         string
	LastSyncedAt           *time.Time
	TotalSolved            int
	TotalAccepted          int
	TotalSubmissions       int
	CareerActiveDays       int
	EasySolved             int
	MediumSolved           int
	HardSolved             int
	AvatarURL              string
	TopicStats             []analysisTopicStat
	ContestRanking         analysisContestRanking
	DifficultyDistribution map[string]int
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
	Rank          string
	MaxRank       string
	ContestCount  int
}

type analysisRatingEvent struct {
	Platform  string
	NewRating int
	Rank      int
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
			COALESCE(stats.avatar_url, ''),
			COALESCE(stats.topic_stats, '[]'::jsonb),
			COALESCE(stats.contest_ranking, '{}'::jsonb),
			COALESCE(submission_stats.total_accepted, 0),
			COALESCE(submission_stats.total_submissions, 0),
			COALESCE(submission_stats.career_active_days, 0),
			COALESCE(activity.difficulty_distribution, '{}'::jsonb),
			COALESCE(activity.window_30_days, '{}'::jsonb),
			COALESCE(activity.data_notes, '{}'::text[])
		FROM connected_profiles profiles
		LEFT JOIN platform_profile_stats stats
			ON stats.connected_profile_id = profiles.id
		LEFT JOIN (
			SELECT
				connected_profile_id,
				count(*) FILTER (WHERE lower(verdict) IN ('accepted', 'ok', 'ac', 'correct answer'))::int AS total_accepted,
				count(*)::int AS total_submissions,
				count(DISTINCT (submitted_at AT TIME ZONE 'UTC')::date)::int AS career_active_days
			FROM submissions
			WHERE user_id = $1
			GROUP BY connected_profile_id
		) submission_stats
			ON submission_stats.connected_profile_id = profiles.id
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
	}
	for rows.Next() {
		var item platformAnalysisData
		var topicStatsBytes []byte
		var contestRankingBytes []byte
		var difficultyBytes []byte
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
			&item.AvatarURL,
			&topicStatsBytes,
			&contestRankingBytes,
			&item.TotalAccepted,
			&item.TotalSubmissions,
			&item.CareerActiveDays,
			&difficultyBytes,
			&window30Bytes,
			&item.DataNotes,
		); err != nil {
			return nil, fmt.Errorf("scan analysis profile row: %w", err)
		}

		item.TopicStats = decodeAnalysisTopicStats(topicStatsBytes)
		item.ContestRanking = decodeAnalysisContestRanking(contestRankingBytes)
		item.DifficultyDistribution = decodeIntMap(difficultyBytes)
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
			COALESCE(events.rank, 0),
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
		if err := ratingRows.Scan(&event.Platform, &event.NewRating, &event.Rank, &event.RatedAt); err != nil {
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
	if len(recentProblems) == 0 {
		recentProblems, err = r.loadRecentProblemDetailsFallback(ctx, userID, 25)
		if err != nil {
			return nil, err
		}
	}
	data.RecentProblems = recentProblems

	return data, nil
}

func (r *Repository) LoadFlexCardCopy(ctx context.Context, userID string) (FlexCard, bool, error) {
	var payload []byte
	err := r.pool.QueryRow(ctx, `
		SELECT summary->'flexCard'
		FROM analysis_snapshots
		WHERE user_id = $1
			AND summary ? 'flexCard'
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FlexCard{}, false, nil
		}
		return FlexCard{}, false, fmt.Errorf("load flex card copy: %w", err)
	}

	var card FlexCard
	if err := json.Unmarshal(payload, &card); err != nil {
		return FlexCard{}, false, fmt.Errorf("decode flex card copy: %w", err)
	}
	if !hasFlexCardCopy(card) {
		return FlexCard{}, false, nil
	}

	return card, true, nil
}

func (r *Repository) StoreFlexCardCopy(ctx context.Context, userID string, result *ProfileAnalysisResponse) error {
	if result == nil || !hasFlexCardCopy(result.FlexCard) {
		return nil
	}

	summary, err := json.Marshal(map[string]FlexCard{
		"flexCard": {
			Title:   result.FlexCard.Title,
			Trait:   result.FlexCard.Trait,
			Tagline: result.FlexCard.Tagline,
			Source:  result.FlexCard.Source,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal flex card copy: %w", err)
	}

	strongTopics, err := json.Marshal(topicNames(result.TopicAnalysis.Strong))
	if err != nil {
		return fmt.Errorf("marshal strong topics snapshot: %w", err)
	}
	weakTopics, err := json.Marshal(topicNames(append(append([]TopicSignalDetail{}, result.TopicAnalysis.Weak...), result.TopicAnalysis.Gaps...)))
	if err != nil {
		return fmt.Errorf("marshal weak topics snapshot: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO analysis_snapshots (
			user_id,
			consistency_score,
			strong_topics,
			weak_topics,
			recommended_difficulty,
			summary
		)
		VALUES ($1, $2, $3::jsonb, $4::jsonb, $5, $6::jsonb)
	`, userID, result.Consistency.Score, string(strongTopics), string(weakTopics), result.DifficultyAnalysis.RecommendedBand, string(summary))
	if err != nil {
		return fmt.Errorf("store flex card copy: %w", err)
	}

	return nil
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

func (r *Repository) loadRecentProblemDetailsFallback(ctx context.Context, userID string, limit int) ([]analysisRecentProblem, error) {
	if limit <= 0 {
		limit = 25
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			activity.platform::text,
			activity.recent_problem_details
		FROM platform_activity_summaries activity
		INNER JOIN connected_profiles profiles
			ON profiles.id = activity.connected_profile_id
		WHERE activity.user_id = $1
			AND profiles.user_id = $1
			AND profiles.status = 'active'
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("load activity recent problem details: %w", err)
	}
	defer rows.Close()

	result := []analysisRecentProblem{}
	for rows.Next() {
		var platform string
		var detailsBytes []byte
		if err := rows.Scan(&platform, &detailsBytes); err != nil {
			return nil, fmt.Errorf("scan activity recent problem details: %w", err)
		}

		var details []profilesync.RecentProblemDetail
		if err := json.Unmarshal(detailsBytes, &details); err != nil {
			return nil, fmt.Errorf("decode activity recent problem details for %s: %w", platform, err)
		}

		for _, detail := range details {
			problem, ok := recentProblemFromActivityDetail(platform, detail)
			if !ok {
				continue
			}
			result = append(result, problem)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate activity recent problem details: %w", err)
	}

	if err := r.enrichRecentProblemsFromProblemTable(ctx, result); err != nil {
		return nil, err
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].SubmittedAt.After(result[j].SubmittedAt)
	})
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func recentProblemFromActivityDetail(platform string, detail profilesync.RecentProblemDetail) (analysisRecentProblem, bool) {
	title := strings.TrimSpace(detail.Title)
	if title == "" {
		title = strings.TrimSpace(detail.TitleSlug)
	}
	submittedAt, err := time.Parse(time.RFC3339, strings.TrimSpace(detail.SubmittedAt))
	if title == "" || err != nil {
		return analysisRecentProblem{}, false
	}

	return analysisRecentProblem{
		Platform:    platform,
		Title:       title,
		ExternalID:  activityDetailExternalID(platform, detail),
		URL:         activityDetailURL(platform, detail),
		Verdict:     detail.StatusDisplay,
		SubmittedAt: submittedAt,
		Difficulty:  activityDetailDifficulty(platform, detail.Difficulty),
		Tags:        activityDetailTags(detail.TopicTags),
	}, true
}

func (r *Repository) enrichRecentProblemsFromProblemTable(ctx context.Context, problems []analysisRecentProblem) error {
	if len(problems) == 0 {
		return nil
	}

	for i := range problems {
		if strings.TrimSpace(problems[i].ExternalID) == "" {
			continue
		}

		var title string
		var url string
		var difficulty *int
		var tags []string
		err := r.pool.QueryRow(ctx, `
			SELECT
				COALESCE(title, ''),
				COALESCE(url, ''),
				difficulty,
				COALESCE(tags, '{}'::text[])
			FROM problems
			WHERE platform = $1
				AND external_id = $2
		`, problems[i].Platform, problems[i].ExternalID).Scan(&title, &url, &difficulty, &tags)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return fmt.Errorf("enrich recent problem %s/%s: %w", problems[i].Platform, problems[i].ExternalID, err)
		}

		if strings.TrimSpace(title) != "" {
			problems[i].Title = title
		}
		if strings.TrimSpace(url) != "" {
			problems[i].URL = url
		}
		if problems[i].Difficulty == nil && difficulty != nil {
			problems[i].Difficulty = difficulty
		}
		if len(problems[i].Tags) == 0 && len(tags) > 0 {
			problems[i].Tags = tags
		}
	}

	return nil
}

func activityDetailExternalID(platform string, detail profilesync.RecentProblemDetail) string {
	slug := strings.TrimSpace(detail.TitleSlug)
	if slug != "" {
		return slug
	}
	return strings.TrimSpace(detail.Title)
}

func activityDetailURL(platform string, detail profilesync.RecentProblemDetail) string {
	slug := strings.TrimSpace(detail.TitleSlug)
	if slug == "" {
		return ""
	}

	switch platform {
	case "leetcode":
		return "https://leetcode.com/problems/" + slug + "/"
	case "codeforces":
		parts := strings.SplitN(slug, ":", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return ""
		}
		return fmt.Sprintf("https://codeforces.com/problemset/problem/%s/%s", strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	case "codechef":
		return "https://www.codechef.com/problems/" + strings.ToUpper(slug)
	default:
		return ""
	}
}

func activityDetailDifficulty(platform string, difficulty string) *int {
	normalized := strings.TrimSpace(difficulty)
	if normalized == "" || strings.EqualFold(normalized, "unknown") {
		return nil
	}

	if value, err := strconv.Atoi(normalized); err == nil && value > 0 {
		return &value
	}

	var value int
	switch platform {
	case "leetcode":
		switch strings.ToLower(normalized) {
		case "easy":
			value = 1
		case "medium":
			value = 2
		case "hard":
			value = 3
		}
	case "codeforces":
		switch normalized {
		case "<=1200":
			value = 1200
		case "1201-1800":
			value = 1500
		case ">1800":
			value = 1900
		}
	case "codechef":
		switch strings.ToLower(normalized) {
		case "easy":
			value = 1000
		case "medium":
			value = 1500
		case "hard":
			value = 2000
		}
	}
	if value <= 0 {
		return nil
	}
	return &value
}

func activityDetailTags(tags []string) []string {
	result := []string{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		result = append(result, tag)
	}
	return result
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
		Rank:          firstJSONString(raw, "rank"),
		MaxRank:       firstJSONString(raw, "maxRank"),
		ContestCount:  intValue(firstJSONInt(raw, "contestCount")),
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

func firstJSONString(values map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		value, ok := values[key]
		if !ok || string(value) == "null" {
			continue
		}

		var text string
		if err := json.Unmarshal(value, &text); err == nil {
			return strings.TrimSpace(text)
		}
	}

	return ""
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
