package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/jackc/pgx/v5"
)

type codechefTopicStat struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Solved   int    `json:"solved"`
}

type codechefLanguageStat struct {
	Language string `json:"language"`
	Solved   int    `json:"solved"`
}

func (r *Repository) StoreCodeChefSync(ctx context.Context, profile profiles.ConnectedProfile, data *codechef.Profile) (*CodeChefSyncResult, error) {
	summary := buildCodeChefActivitySummary(data, time.Now().UTC())
	topicStats := buildCodeChefTopicStats(data.SolvedProblems)
	languageStats := buildCodeChefLanguageStats(data.RecentSubmissions)
	difficultyStats := buildCodeChefDifficultyStats(data)

	topicStatsPayload, err := json.Marshal(topicStats)
	if err != nil {
		return nil, fmt.Errorf("encode codechef topic stats: %w", err)
	}
	languageStatsPayload, err := json.Marshal(languageStats)
	if err != nil {
		return nil, fmt.Errorf("encode codechef language stats: %w", err)
	}
	badgesPayload, err := json.Marshal(data.Badges)
	if err != nil {
		return nil, fmt.Errorf("encode codechef badges: %w", err)
	}
	contestRankingPayload, err := json.Marshal(map[string]any{
		"rating":           data.Rating,
		"highestRating":    data.HighestRating,
		"division":         data.Division,
		"stars":            data.Stars,
		"globalRank":       data.GlobalRank,
		"countryRank":      data.CountryRank,
		"dsaRating":        data.DSARating,
		"dsaHighestRating": data.DSAHighestRating,
		"contestCount":     data.ContestCount,
	})
	if err != nil {
		return nil, fmt.Errorf("encode codechef contest ranking: %w", err)
	}
	topicDistributionPayload, err := json.Marshal(summary.TopicDistribution)
	if err != nil {
		return nil, fmt.Errorf("encode codechef topic distribution: %w", err)
	}
	difficultyDistributionPayload, err := json.Marshal(summary.DifficultyDistribution)
	if err != nil {
		return nil, fmt.Errorf("encode codechef difficulty distribution: %w", err)
	}
	recentProblemDetailsPayload, err := json.Marshal(summary.RecentProblemDetails)
	if err != nil {
		return nil, fmt.Errorf("encode codechef recent problems: %w", err)
	}
	window7DaysPayload, err := json.Marshal(summary.Window7Days)
	if err != nil {
		return nil, fmt.Errorf("encode codechef 7 day window: %w", err)
	}
	window30DaysPayload, err := json.Marshal(summary.Window30Days)
	if err != nil {
		return nil, fmt.Errorf("encode codechef 30 day window: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin codechef sync transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO raw_snapshots (
			connected_profile_id,
			source,
			payload
		)
		VALUES ($1, 'codechef.profile', $2)
	`, profile.ID, string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store codechef raw snapshot: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO platform_profile_stats (
			connected_profile_id,
			user_id,
			platform,
			handle,
			display_name,
			avatar_url,
			ranking,
			reputation,
			total_solved,
			easy_solved,
			medium_solved,
			hard_solved,
			topic_stats,
			language_stats,
			badges,
			contest_ranking,
			profile_payload
		)
		VALUES (
			$1, $2, 'codechef', $3, $4, NULL, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15
		)
		ON CONFLICT (connected_profile_id)
		DO UPDATE SET
			handle = EXCLUDED.handle,
			display_name = EXCLUDED.display_name,
			ranking = EXCLUDED.ranking,
			reputation = EXCLUDED.reputation,
			total_solved = EXCLUDED.total_solved,
			easy_solved = EXCLUDED.easy_solved,
			medium_solved = EXCLUDED.medium_solved,
			hard_solved = EXCLUDED.hard_solved,
			topic_stats = EXCLUDED.topic_stats,
			language_stats = EXCLUDED.language_stats,
			badges = EXCLUDED.badges,
			contest_ranking = EXCLUDED.contest_ranking,
			profile_payload = EXCLUDED.profile_payload,
			updated_at = now()
	`, profile.ID, profile.UserID, data.Handle, nullIfEmpty(data.DisplayName), nullableInt(data.Rating), nullableInt(data.HighestRating), data.TotalSolved, difficultyStats.Easy, difficultyStats.Medium, difficultyStats.Hard, string(topicStatsPayload), string(languageStatsPayload), string(badgesPayload), string(contestRankingPayload), string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store codechef profile stats: %w", err)
	}

	storedSolvedProblems, err := storeCodeChefSolvedProblems(ctx, tx, data.SolvedProblems)
	if err != nil {
		return nil, err
	}

	storedSubmissions, err := storeCodeChefRecentSubmissions(ctx, tx, profile, data.RecentSubmissions)
	if err != nil {
		return nil, err
	}

	storedRatingEvents, err := storeCodeChefRatingEvents(ctx, tx, profile, data.RatingHistory)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO platform_activity_summaries (
			connected_profile_id,
			user_id,
			platform,
			handle,
			topic_distribution,
			difficulty_distribution,
			recent_problem_details,
			window_7_days,
			window_30_days,
			data_notes,
			generated_at
		)
		VALUES ($1, $2, 'codechef', $3, $4, $5, $6, $7, $8, $9, now())
		ON CONFLICT (connected_profile_id)
		DO UPDATE SET
			handle = EXCLUDED.handle,
			topic_distribution = EXCLUDED.topic_distribution,
			difficulty_distribution = EXCLUDED.difficulty_distribution,
			recent_problem_details = EXCLUDED.recent_problem_details,
			window_7_days = EXCLUDED.window_7_days,
			window_30_days = EXCLUDED.window_30_days,
			data_notes = EXCLUDED.data_notes,
			generated_at = now()
	`, profile.ID, profile.UserID, data.Handle, string(topicDistributionPayload), string(difficultyDistributionPayload), string(recentProblemDetailsPayload), string(window7DaysPayload), string(window30DaysPayload), summary.DataNotes); err != nil {
		return nil, fmt.Errorf("store codechef activity summary: %w", err)
	}

	var syncedProfile profiles.ConnectedProfile
	if err := tx.QueryRow(ctx, `
		UPDATE connected_profiles
		SET
			status = 'active',
			data_confidence = 'medium',
			last_synced_at = now(),
			last_error = NULL,
			updated_at = now()
		WHERE id = $1
		RETURNING
			id::text,
			user_id::text,
			platform::text,
			handle,
			status::text,
			data_confidence::text,
			last_synced_at,
			last_error
	`, profile.ID).Scan(
		&syncedProfile.ID,
		&syncedProfile.UserID,
		&syncedProfile.Platform,
		&syncedProfile.Handle,
		&syncedProfile.Status,
		&syncedProfile.DataConfidence,
		&syncedProfile.LastSyncedAt,
		&syncedProfile.LastError,
	); err != nil {
		return nil, fmt.Errorf("mark codechef profile active: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit codechef sync transaction: %w", err)
	}

	return &CodeChefSyncResult{
		Profile:                 syncedProfile,
		TotalSolved:             data.TotalSolved,
		EasySolved:              difficultyStats.Easy,
		MediumSolved:            difficultyStats.Medium,
		HardSolved:              difficultyStats.Hard,
		ContestCount:            data.ContestCount,
		TopicCount:              len(topicStats),
		LanguageCount:           len(languageStats),
		SolvedProblemsStored:    storedSolvedProblems,
		RecentSubmissionsStored: storedSubmissions,
		RatingEventsStored:      storedRatingEvents,
		BadgesStored:            len(data.Badges),
		Window7Days:             summary.Window7Days,
		Window30Days:            summary.Window30Days,
		Warnings:                data.Warnings,
	}, nil
}

type codechefDifficultyStats struct {
	Easy    int
	Medium  int
	Hard    int
	Unknown int
}

func buildCodeChefDifficultyStats(profile *codechef.Profile) codechefDifficultyStats {
	var stats codechefDifficultyStats
	seen := make(map[string]struct{})
	for _, problem := range profile.SolvedProblems {
		code := strings.ToUpper(strings.TrimSpace(problem.Code))
		if code != "" {
			seen[code] = struct{}{}
		}
		switch codechefDifficultyLabel(problem.Rating) {
		case "Easy":
			stats.Easy++
		case "Medium":
			stats.Medium++
		case "Hard":
			stats.Hard++
		default:
			stats.Unknown++
		}
	}
	for _, submission := range profile.RecentSubmissions {
		if !codechefAccepted(submission.Verdict) {
			continue
		}
		code := strings.ToUpper(strings.TrimSpace(submission.ProblemCode))
		if code == "" {
			code = strings.ToUpper(strings.TrimSpace(submission.ProblemName))
		}
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}

		switch codechefDifficultyLabel(submission.ProblemRating) {
		case "Easy":
			stats.Easy++
		case "Medium":
			stats.Medium++
		case "Hard":
			stats.Hard++
		default:
			stats.Unknown++
		}
	}

	return stats
}

func buildCodeChefTopicStats(problems []codechef.Problem) []codechefTopicStat {
	counts := make(map[string]int)
	names := make(map[string]string)
	for _, problem := range problems {
		category := problem.Category
		if category == "" {
			category = "other"
		}
		counts[category]++
		names[category] = codechefCategoryName(category)
	}

	stats := make([]codechefTopicStat, 0, len(counts))
	for category, solved := range counts {
		stats = append(stats, codechefTopicStat{
			Category: "codechef",
			Name:     names[category],
			Slug:     category,
			Solved:   solved,
		})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Solved == stats[j].Solved {
			return stats[i].Name < stats[j].Name
		}
		return stats[i].Solved > stats[j].Solved
	})

	return stats
}

func buildCodeChefLanguageStats(submissions []codechef.RecentSubmission) []codechefLanguageStat {
	counts := make(map[string]int)
	for _, submission := range submissions {
		if !codechefAccepted(submission.Verdict) {
			continue
		}
		language := strings.TrimSpace(submission.Language)
		if language == "" {
			continue
		}
		counts[language]++
	}

	stats := make([]codechefLanguageStat, 0, len(counts))
	for language, solved := range counts {
		stats = append(stats, codechefLanguageStat{Language: language, Solved: solved})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Solved == stats[j].Solved {
			return stats[i].Language < stats[j].Language
		}
		return stats[i].Solved > stats[j].Solved
	})

	return stats
}

func storeCodeChefSolvedProblems(ctx context.Context, tx pgx.Tx, problems []codechef.Problem) (int, error) {
	stored := 0
	batch := &pgx.Batch{}
	for _, problem := range problems {
		externalID := strings.TrimSpace(problem.Code)
		if externalID == "" {
			continue
		}
		title := strings.TrimSpace(problem.Name)
		if title == "" {
			title = externalID
		}

		batch.Queue(`
			INSERT INTO problems (
				platform,
				external_id,
				title,
				url,
				difficulty,
				tags
			)
			VALUES ('codechef', $1, $2, $3, $4, $5)
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				title = EXCLUDED.title,
				url = EXCLUDED.url,
				difficulty = COALESCE(EXCLUDED.difficulty, problems.difficulty),
				tags = EXCLUDED.tags,
				updated_at = now()
		`, externalID, title, codechefProblemURL(externalID), nullableInt(problem.Rating), codechefProblemTags(problem))
	}

	if batch.Len() == 0 {
		return 0, nil
	}

	results := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()
			return stored, fmt.Errorf("upsert codechef solved problem: %w", err)
		}
		stored++
	}
	if err := results.Close(); err != nil {
		return stored, fmt.Errorf("close codechef solved problem batch: %w", err)
	}

	return stored, nil
}

func storeCodeChefRecentSubmissions(ctx context.Context, tx pgx.Tx, profile profiles.ConnectedProfile, submissions []codechef.RecentSubmission) (int, error) {
	stored := 0
	for _, submission := range submissions {
		problemExternalID := strings.TrimSpace(submission.ProblemCode)
		if problemExternalID == "" {
			problemExternalID = slugifyTag(submission.ProblemName)
		}
		if problemExternalID == "" {
			continue
		}

		title := strings.TrimSpace(submission.ProblemName)
		if title == "" {
			title = problemExternalID
		}

		var problemID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO problems (
				platform,
				external_id,
				title,
				url,
				difficulty,
				tags
			)
			VALUES ('codechef', $1, $2, $3, $4, '{}')
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				title = EXCLUDED.title,
				url = EXCLUDED.url,
				difficulty = COALESCE(EXCLUDED.difficulty, problems.difficulty),
				updated_at = now()
			RETURNING id::text
		`, problemExternalID, title, codechefProblemURL(problemExternalID), nullableInt(submission.ProblemRating)).Scan(&problemID); err != nil {
			return stored, fmt.Errorf("upsert codechef recent problem %q: %w", problemExternalID, err)
		}

		externalID := strings.TrimSpace(submission.ID)
		if externalID == "" {
			externalID = fmt.Sprintf("%s:%s:%d:%s", profile.ID, problemExternalID, submission.SubmittedAtUnix, submission.Verdict)
		}
		if submission.SubmittedAtUnix <= 0 {
			continue
		}

		submittedAt := time.Unix(submission.SubmittedAtUnix, 0).UTC()
		if _, err := tx.Exec(ctx, `
			INSERT INTO submissions (
				user_id,
				connected_profile_id,
				problem_id,
				platform,
				external_id,
				verdict,
				language,
				submitted_at
			)
			VALUES ($1, $2, $3, 'codechef', $4, $5, $6, $7)
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				problem_id = EXCLUDED.problem_id,
				verdict = EXCLUDED.verdict,
				language = EXCLUDED.language,
				submitted_at = EXCLUDED.submitted_at
		`, profile.UserID, profile.ID, problemID, externalID, codechefVerdict(submission.Verdict), nullIfEmpty(submission.Language), submittedAt); err != nil {
			return stored, fmt.Errorf("upsert codechef submission %q: %w", externalID, err)
		}

		stored++
	}

	return stored, nil
}

func storeCodeChefRatingEvents(ctx context.Context, tx pgx.Tx, profile profiles.ConnectedProfile, history []codechef.RatingChange) (int, error) {
	stored := 0
	batch := &pgx.Batch{}
	for _, event := range history {
		if event.ContestID == "" || event.NewRating <= 0 || event.RatedAtUnix <= 0 {
			continue
		}

		ratedAt := time.Unix(event.RatedAtUnix, 0).UTC()
		batch.Queue(`
			INSERT INTO rating_events (
				user_id,
				connected_profile_id,
				platform,
				contest_id,
				contest_name,
				rank,
				old_rating,
				new_rating,
				rated_at
			)
			VALUES ($1, $2, 'codechef', $3, $4, $5, $6, $7, $8)
			ON CONFLICT (platform, connected_profile_id, contest_id)
			DO UPDATE SET
				contest_name = EXCLUDED.contest_name,
				rank = EXCLUDED.rank,
				old_rating = EXCLUDED.old_rating,
				new_rating = EXCLUDED.new_rating,
				rated_at = EXCLUDED.rated_at
		`, profile.UserID, profile.ID, event.ContestID, event.ContestName, nullableRank(event.Rank), nullableRating(event.OldRating), event.NewRating, ratedAt)
	}

	if batch.Len() == 0 {
		return 0, nil
	}

	results := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()
			return stored, fmt.Errorf("upsert codechef rating event: %w", err)
		}
		stored++
	}
	if err := results.Close(); err != nil {
		return stored, fmt.Errorf("close codechef rating batch: %w", err)
	}

	return stored, nil
}

func buildCodeChefActivitySummary(profile *codechef.Profile, now time.Time) ActivitySummary {
	topicStats := buildCodeChefTopicStats(profile.SolvedProblems)
	topicDistribution := make([]TopicDistributionPoint, 0, len(topicStats))
	totalSolvedWithCategory := 0
	for _, stat := range topicStats {
		totalSolvedWithCategory += stat.Solved
	}
	for _, stat := range topicStats {
		share := 0.0
		if totalSolvedWithCategory > 0 {
			share = roundFloat((float64(stat.Solved)/float64(totalSolvedWithCategory))*100, 2)
		}
		topicDistribution = append(topicDistribution, TopicDistributionPoint{
			Category: stat.Category,
			Name:     stat.Name,
			Slug:     stat.Slug,
			Solved:   stat.Solved,
			Share:    share,
		})
	}

	recentDetails := make([]RecentProblemDetail, 0, len(profile.RecentSubmissions))
	for _, submission := range profile.RecentSubmissions {
		if len(recentDetails) >= 25 || submission.SubmittedAtUnix <= 0 {
			continue
		}
		recentDetails = append(recentDetails, RecentProblemDetail{
			Title:         firstNonEmptyString(submission.ProblemName, submission.ProblemCode),
			TitleSlug:     strings.ToLower(submission.ProblemCode),
			StatusDisplay: codechefVerdict(submission.Verdict),
			Language:      submission.Language,
			Difficulty:    codechefDifficultyLabel(submission.ProblemRating),
			TopicTags:     []string{},
			SubmittedAt:   time.Unix(submission.SubmittedAtUnix, 0).UTC().Format(time.RFC3339),
		})
	}

	notes := []string{
		"CodeChef sync reads public profile data because CodeChef does not expose the same stable public JSON API as Codeforces.",
		"CodeChef difficulty buckets use public difficulty ratings when available: Easy <1100, Medium 1100-1900, Hard >1900.",
		"CodeChef topic coverage is grouped by contest/source buckets because public profile pages do not expose algorithm tags.",
	}
	if len(profile.Warnings) > 0 {
		notes = append(notes, profile.Warnings...)
	}

	difficultyStats := buildCodeChefDifficultyStats(profile)
	unknownDifficulty := profile.TotalSolved - difficultyStats.Easy - difficultyStats.Medium - difficultyStats.Hard
	if unknownDifficulty < difficultyStats.Unknown {
		unknownDifficulty = difficultyStats.Unknown
	}

	return ActivitySummary{
		TopicDistribution: topicDistribution,
		DifficultyDistribution: map[string]int{
			"Easy":    difficultyStats.Easy,
			"Medium":  difficultyStats.Medium,
			"Hard":    difficultyStats.Hard,
			"Unknown": unknownDifficulty,
		},
		RecentProblemDetails: recentDetails,
		Window7Days:          buildCodeChefActivityWindow(profile.RecentSubmissions, now, 7),
		Window30Days:         buildCodeChefActivityWindow(profile.RecentSubmissions, now, 30),
		DataNotes:            notes,
	}
}

func codechefDifficultyLabel(rating *int) string {
	if rating == nil || *rating <= 0 {
		return "Unknown"
	}
	if *rating < 1100 {
		return "Easy"
	}
	if *rating > 1900 {
		return "Hard"
	}
	return "Medium"
}

func buildCodeChefActivityWindow(submissions []codechef.RecentSubmission, now time.Time, days int) ActivityWindow {
	start := beginningOfDay(now.UTC()).AddDate(0, 0, -(days - 1))
	daily := make([]DailyActivity, 0, days)
	byDate := make(map[string]*DailyActivity, days)

	for day := 0; day < days; day++ {
		date := start.AddDate(0, 0, day).Format("2006-01-02")
		daily = append(daily, DailyActivity{Date: date})
		byDate[date] = &daily[len(daily)-1]
	}

	for _, submission := range submissions {
		if submission.SubmittedAtUnix <= 0 {
			continue
		}
		submittedAt := time.Unix(submission.SubmittedAtUnix, 0).UTC()
		if submittedAt.Before(start) || submittedAt.After(now.UTC()) {
			continue
		}

		date := beginningOfDay(submittedAt).Format("2006-01-02")
		entry, ok := byDate[date]
		if !ok {
			continue
		}
		entry.Submitted++
		if codechefAccepted(submission.Verdict) {
			entry.Accepted++
		}
	}

	window := ActivityWindow{Days: days, DailyActivity: daily}
	for _, day := range daily {
		window.Submissions += day.Submitted
		window.AcceptedSubmissions += day.Accepted
		if day.Submitted > 0 {
			window.ActiveDays++
		}
	}
	if days > 0 {
		window.AverageAcceptedDaily = roundFloat(float64(window.AcceptedSubmissions)/float64(days), 2)
	}
	window.CurrentStreakDays = currentStreakDays(daily)

	return window
}

func codechefProblemURL(problemCode string) string {
	problemCode = strings.TrimSpace(problemCode)
	if problemCode == "" {
		return ""
	}

	return "https://www.codechef.com/problems/" + problemCode
}

func codechefProblemTags(problem codechef.Problem) []string {
	tags := []string{}
	if problem.Category != "" {
		tags = append(tags, problem.Category)
	}
	if problem.ContestName != "" {
		tags = append(tags, problem.ContestName)
	}

	return tags
}

func codechefAccepted(verdict string) bool {
	normalized := strings.ToLower(strings.TrimSpace(verdict))
	return normalized == "ac" ||
		normalized == "accepted" ||
		strings.Contains(normalized, "accepted") ||
		strings.Contains(normalized, "correct answer")
}

func codechefVerdict(verdict string) string {
	normalized := strings.ToLower(strings.TrimSpace(verdict))
	switch {
	case codechefAccepted(verdict):
		return "AC"
	case strings.Contains(normalized, "time") || normalized == "tle":
		return "TLE"
	case strings.Contains(normalized, "runtime") || normalized == "rte":
		return "RTE"
	case strings.Contains(normalized, "compilation") || normalized == "ce":
		return "CE"
	case strings.Contains(normalized, "wrong") || normalized == "wa":
		return "WA"
	default:
		if verdict == "" {
			return "UNKNOWN"
		}
		return verdict
	}
}

func codechefCategoryName(category string) string {
	switch category {
	case "starters":
		return "Starters"
	case "cook-off":
		return "Cook-Off"
	case "lunchtime":
		return "Lunchtime"
	case "long-challenge":
		return "Long Challenge"
	case "snackdown":
		return "SnackDown"
	case "challenge":
		return "Challenge"
	case "practice":
		return "Practice"
	default:
		return "Other"
	}
}

func nullableRank(value int) any {
	if value <= 0 {
		return nil
	}

	return value
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}
