package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/jackc/pgx/v5"
)

type codeforcesTagStat struct {
	Name   string `json:"name"`
	Solved int    `json:"solved"`
}

type codeforcesLanguageStat struct {
	Language string `json:"language"`
	Solved   int    `json:"solved"`
}

func (r *Repository) StoreCodeforcesSync(ctx context.Context, profile profiles.ConnectedProfile, data *codeforces.Profile) (*CodeforcesSyncResult, error) {
	summary := buildCodeforcesActivitySummary(data, time.Now().UTC())
	solvedStats := buildCodeforcesSolvedStats(data)

	topicStats, err := json.Marshal(solvedStats.TagStats)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces topic stats: %w", err)
	}

	languageStats, err := json.Marshal(solvedStats.LanguageStats)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces language stats: %w", err)
	}

	contestRanking, err := json.Marshal(map[string]any{
		"currentRating": data.Rating,
		"maxRating":     data.MaxRating,
		"rank":          data.Rank,
		"maxRank":       data.MaxRank,
		"contestCount":  len(data.RatingHistory),
	})
	if err != nil {
		return nil, fmt.Errorf("encode codeforces contest ranking: %w", err)
	}

	topicDistribution, err := json.Marshal(summary.TopicDistribution)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces topic distribution: %w", err)
	}

	difficultyDistribution, err := json.Marshal(summary.DifficultyDistribution)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces difficulty distribution: %w", err)
	}

	recentProblemDetails, err := json.Marshal(summary.RecentProblemDetails)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces recent problems: %w", err)
	}

	window7Days, err := json.Marshal(summary.Window7Days)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces 7 day window: %w", err)
	}

	window30Days, err := json.Marshal(summary.Window30Days)
	if err != nil {
		return nil, fmt.Errorf("encode codeforces 30 day window: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin codeforces sync transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO raw_snapshots (
			connected_profile_id,
			source,
			payload
		)
		VALUES ($1, 'codeforces.profile', $2)
	`, profile.ID, string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store codeforces raw snapshot: %w", err)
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
			$1, $2, 'codeforces', $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, '[]'::jsonb, $14, $15
		)
		ON CONFLICT (connected_profile_id)
		DO UPDATE SET
			handle = EXCLUDED.handle,
			display_name = EXCLUDED.display_name,
			avatar_url = EXCLUDED.avatar_url,
			ranking = EXCLUDED.ranking,
			reputation = EXCLUDED.reputation,
			total_solved = EXCLUDED.total_solved,
			easy_solved = EXCLUDED.easy_solved,
			medium_solved = EXCLUDED.medium_solved,
			hard_solved = EXCLUDED.hard_solved,
			topic_stats = EXCLUDED.topic_stats,
			language_stats = EXCLUDED.language_stats,
			contest_ranking = EXCLUDED.contest_ranking,
			profile_payload = EXCLUDED.profile_payload,
			updated_at = now()
	`, profile.ID, profile.UserID, data.Handle, nullIfEmpty(data.DisplayName), nullIfEmpty(data.AvatarURL), nullableInt(data.Rating), nullableInt(data.MaxRating), solvedStats.TotalSolved, solvedStats.EasySolved, solvedStats.MediumSolved, solvedStats.HardSolved, string(topicStats), string(languageStats), string(contestRanking), string(data.RawPayload)); err != nil {
		return nil, fmt.Errorf("store codeforces profile stats: %w", err)
	}

	storedSubmissions, err := storeCodeforcesSubmissions(ctx, tx, profile, data)
	if err != nil {
		return nil, err
	}

	storedRatingEvents, err := storeCodeforcesRatingEvents(ctx, tx, profile, data.RatingHistory)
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
		VALUES ($1, $2, 'codeforces', $3, $4, $5, $6, $7, $8, $9, now())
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
	`, profile.ID, profile.UserID, data.Handle, string(topicDistribution), string(difficultyDistribution), string(recentProblemDetails), string(window7Days), string(window30Days), summary.DataNotes); err != nil {
		return nil, fmt.Errorf("store codeforces activity summary: %w", err)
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
		return nil, fmt.Errorf("mark codeforces profile active: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit codeforces sync transaction: %w", err)
	}

	return &CodeforcesSyncResult{
		Profile:             syncedProfile,
		TotalSolved:         solvedStats.TotalSolved,
		EasySolved:          solvedStats.EasySolved,
		MediumSolved:        solvedStats.MediumSolved,
		HardSolved:          solvedStats.HardSolved,
		TagCount:            len(solvedStats.TagStats),
		SubmissionsStored:   storedSubmissions,
		RatingEventsStored:  storedRatingEvents,
		SolvedProblemsCount: solvedStats.TotalSolved,
		Window7Days:         summary.Window7Days,
		Window30Days:        summary.Window30Days,
	}, nil
}

type codeforcesSolvedStats struct {
	TotalSolved   int
	EasySolved    int
	MediumSolved  int
	HardSolved    int
	TagStats      []codeforcesTagStat
	LanguageStats []codeforcesLanguageStat
}

func buildCodeforcesSolvedStats(profile *codeforces.Profile) codeforcesSolvedStats {
	solved := make(map[string]codeforces.Submission)
	for _, submission := range profile.Submissions {
		if !strings.EqualFold(submission.Verdict, "OK") {
			continue
		}

		externalID := submission.ProblemExternalID()
		if externalID == "" {
			continue
		}

		if existing, ok := solved[externalID]; ok {
			if submission.CreationTimeSeconds < existing.CreationTimeSeconds {
				solved[externalID] = submission
			}
			continue
		}

		solved[externalID] = submission
	}

	tagCounts := make(map[string]int)
	languageCounts := make(map[string]int)

	stats := codeforcesSolvedStats{TotalSolved: len(solved)}
	for _, submission := range solved {
		for _, tag := range submission.Tags {
			normalized := strings.TrimSpace(tag)
			if normalized == "" {
				continue
			}
			tagCounts[normalized]++
		}

		language := strings.TrimSpace(submission.ProgrammingLanguage)
		if language != "" {
			languageCounts[language]++
		}

		rating := 0
		if submission.ProblemRating != nil {
			rating = *submission.ProblemRating
		}
		switch {
		case rating > 0 && rating <= 1200:
			stats.EasySolved++
		case rating > 1200 && rating <= 1800:
			stats.MediumSolved++
		case rating > 1800:
			stats.HardSolved++
		}
	}

	stats.TagStats = make([]codeforcesTagStat, 0, len(tagCounts))
	for name, count := range tagCounts {
		stats.TagStats = append(stats.TagStats, codeforcesTagStat{Name: name, Solved: count})
	}
	sort.Slice(stats.TagStats, func(i, j int) bool {
		if stats.TagStats[i].Solved == stats.TagStats[j].Solved {
			return stats.TagStats[i].Name < stats.TagStats[j].Name
		}
		return stats.TagStats[i].Solved > stats.TagStats[j].Solved
	})

	stats.LanguageStats = make([]codeforcesLanguageStat, 0, len(languageCounts))
	for language, count := range languageCounts {
		stats.LanguageStats = append(stats.LanguageStats, codeforcesLanguageStat{Language: language, Solved: count})
	}
	sort.Slice(stats.LanguageStats, func(i, j int) bool {
		if stats.LanguageStats[i].Solved == stats.LanguageStats[j].Solved {
			return stats.LanguageStats[i].Language < stats.LanguageStats[j].Language
		}
		return stats.LanguageStats[i].Solved > stats.LanguageStats[j].Solved
	})

	return stats
}

func storeCodeforcesSubmissions(ctx context.Context, tx pgx.Tx, profile profiles.ConnectedProfile, data *codeforces.Profile) (int, error) {
	stored := 0
	problemIDs := make(map[string]string)

	// Batch problem inserts
	problemBatch := &pgx.Batch{}
	problemOrder := make([]string, 0)
	queuedProblems := make(map[string]struct{})

	for _, submission := range data.Submissions {
		externalID := submission.ProblemExternalID()
		if externalID == "" {
			continue
		}

		if _, queued := queuedProblems[externalID]; queued {
			continue
		}

		queuedProblems[externalID] = struct{}{}
		problemOrder = append(problemOrder, externalID)
		problemURL := codeforcesProblemURL(submission.ContestID, submission.ProblemIndex)
		problemBatch.Queue(`
			INSERT INTO problems (
				platform,
				external_id,
				title,
				url,
				difficulty,
				tags
			)
			VALUES ('codeforces', $1, $2, $3, $4, $5)
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				title = EXCLUDED.title,
				url = EXCLUDED.url,
				difficulty = EXCLUDED.difficulty,
				tags = EXCLUDED.tags,
				updated_at = now()
			RETURNING id::text
		`, externalID, submission.ProblemName, nullIfEmpty(problemURL), nullableInt(submission.ProblemRating), nonNilStringSlice(submission.Tags))
	}

	// Execute all problem inserts at once
	if len(problemOrder) > 0 {
		results := tx.SendBatch(ctx, problemBatch)
		for _, externalID := range problemOrder {
			var problemID string
			if err := results.QueryRow().Scan(&problemID); err != nil {
				_ = results.Close()
				return stored, fmt.Errorf("upsert codeforces problem %q: %w", externalID, err)
			}
			problemIDs[externalID] = problemID
		}
		if err := results.Close(); err != nil {
			return stored, fmt.Errorf("close codeforces problem batch: %w", err)
		}
	}

	// Batch submission inserts
	submissionBatch := &pgx.Batch{}
	for _, submission := range data.Submissions {
		externalID := submission.ProblemExternalID()
		if externalID == "" {
			continue
		}

		problemID, ok := problemIDs[externalID]
		if !ok {
			continue
		}

		submittedAt := time.Unix(submission.CreationTimeSeconds, 0).UTC()
		submissionExternalID := fmt.Sprintf("%d", submission.ID)
		submissionBatch.Queue(`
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
			VALUES ($1, $2, $3, 'codeforces', $4, $5, $6, $7)
			ON CONFLICT (platform, external_id)
			DO UPDATE SET
				problem_id = EXCLUDED.problem_id,
				verdict = EXCLUDED.verdict,
				language = EXCLUDED.language,
				submitted_at = EXCLUDED.submitted_at
		`, profile.UserID, profile.ID, problemID, submissionExternalID, submission.Verdict, nullIfEmpty(submission.ProgrammingLanguage), submittedAt)
	}

	// Execute all submission inserts at once
	if submissionBatch.Len() > 0 {
		results := tx.SendBatch(ctx, submissionBatch)
		for i := 0; i < submissionBatch.Len(); i++ {
			if _, err := results.Exec(); err != nil {
				_ = results.Close()
				return stored, fmt.Errorf("upsert codeforces submission: %w", err)
			}
			stored++
		}
		if err := results.Close(); err != nil {
			return stored, fmt.Errorf("close codeforces submission batch: %w", err)
		}
	}

	return stored, nil
}

func storeCodeforcesRatingEvents(ctx context.Context, tx pgx.Tx, profile profiles.ConnectedProfile, history []codeforces.RatingChange) (int, error) {
	stored := 0
	batch := &pgx.Batch{}

	for _, event := range history {
		if event.ContestID <= 0 || event.RatingUpdateTimeSeconds <= 0 {
			continue
		}

		contestID := fmt.Sprintf("%d", event.ContestID)
		ratedAt := time.Unix(event.RatingUpdateTimeSeconds, 0).UTC()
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
			VALUES ($1, $2, 'codeforces', $3, $4, $5, $6, $7, $8)
			ON CONFLICT (platform, connected_profile_id, contest_id)
			DO UPDATE SET
				contest_name = EXCLUDED.contest_name,
				rank = EXCLUDED.rank,
				old_rating = EXCLUDED.old_rating,
				new_rating = EXCLUDED.new_rating,
				rated_at = EXCLUDED.rated_at
		`, profile.UserID, profile.ID, contestID, event.ContestName, event.Rank, nullableRating(event.OldRating), event.NewRating, ratedAt)
	}

	if batch.Len() > 0 {
		results := tx.SendBatch(ctx, batch)
		for i := 0; i < batch.Len(); i++ {
			if _, err := results.Exec(); err != nil {
				_ = results.Close()
				return stored, fmt.Errorf("upsert codeforces rating event: %w", err)
			}
			stored++
		}
		if err := results.Close(); err != nil {
			return stored, fmt.Errorf("close codeforces rating batch: %w", err)
		}
	}

	return stored, nil
}

func buildCodeforcesActivitySummary(profile *codeforces.Profile, now time.Time) ActivitySummary {
	tagDistribution := make(map[string]int)
	recentDetails := make([]RecentProblemDetail, 0, min(len(profile.Submissions), 25))
	difficultyDistribution := map[string]int{
		"<=1200":    0,
		"1201-1800": 0,
		">1800":     0,
		"Unknown":   0,
	}

	solvedProblems := make(map[string]struct{})
	for _, submission := range profile.Submissions {
		if len(recentDetails) < 25 {
			recentDetails = append(recentDetails, RecentProblemDetail{
				Title:         submission.ProblemName,
				TitleSlug:     submission.ProblemExternalID(),
				StatusDisplay: submission.Verdict,
				Language:      submission.ProgrammingLanguage,
				Difficulty:    codeforcesDifficultyLabel(submission.ProblemRating),
				TopicTags:     append([]string(nil), submission.Tags...),
				SubmittedAt:   time.Unix(submission.CreationTimeSeconds, 0).UTC().Format(time.RFC3339),
			})
		}

		if !strings.EqualFold(submission.Verdict, "OK") {
			continue
		}

		externalID := submission.ProblemExternalID()
		if externalID == "" {
			continue
		}
		if _, seen := solvedProblems[externalID]; seen {
			continue
		}
		solvedProblems[externalID] = struct{}{}

		for _, tag := range submission.Tags {
			normalized := strings.TrimSpace(tag)
			if normalized == "" {
				continue
			}
			tagDistribution[normalized]++
		}

		difficultyDistribution[codeforcesDifficultyLabel(submission.ProblemRating)]++
	}

	totalTaggedSolved := 0
	for _, solved := range tagDistribution {
		totalTaggedSolved += solved
	}

	distribution := make([]TopicDistributionPoint, 0, len(tagDistribution))
	for tag, solved := range tagDistribution {
		share := 0.0
		if totalTaggedSolved > 0 {
			share = roundFloat((float64(solved)/float64(totalTaggedSolved))*100, 2)
		}

		distribution = append(distribution, TopicDistributionPoint{
			Category: "codeforces",
			Name:     tag,
			Slug:     slugifyTag(tag),
			Solved:   solved,
			Share:    share,
		})
	}
	sort.Slice(distribution, func(i, j int) bool {
		if distribution[i].Solved == distribution[j].Solved {
			return distribution[i].Name < distribution[j].Name
		}
		return distribution[i].Solved > distribution[j].Solved
	})

	return ActivitySummary{
		TopicDistribution:      distribution,
		DifficultyDistribution: difficultyDistribution,
		RecentProblemDetails:   recentDetails,
		Window7Days:            buildCodeforcesActivityWindow(profile.Submissions, now, 7),
		Window30Days:           buildCodeforcesActivityWindow(profile.Submissions, now, 30),
		DataNotes: []string{
			"Codeforces activity is computed from user.status submissions and enriched with problemset tags.",
			"Tag distribution counts unique accepted problems per tag.",
		},
	}
}

func buildCodeforcesActivityWindow(submissions []codeforces.Submission, now time.Time, days int) ActivityWindow {
	start := beginningOfDay(now.UTC()).AddDate(0, 0, -(days - 1))
	daily := make([]DailyActivity, 0, days)
	byDate := make(map[string]*DailyActivity, days)

	for day := 0; day < days; day++ {
		date := start.AddDate(0, 0, day).Format("2006-01-02")
		daily = append(daily, DailyActivity{Date: date})
		byDate[date] = &daily[len(daily)-1]
	}

	for _, submission := range submissions {
		submittedAt := time.Unix(submission.CreationTimeSeconds, 0).UTC()
		if submittedAt.Before(start) || submittedAt.After(now.UTC()) {
			continue
		}

		date := beginningOfDay(submittedAt).Format("2006-01-02")
		entry, ok := byDate[date]
		if !ok {
			continue
		}

		entry.Submitted++
		if strings.EqualFold(submission.Verdict, "OK") {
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

func codeforcesProblemURL(contestID int, index string) string {
	if contestID <= 0 || strings.TrimSpace(index) == "" {
		return ""
	}

	return fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", contestID, strings.TrimSpace(index))
}

func codeforcesDifficultyLabel(rating *int) string {
	if rating == nil || *rating <= 0 {
		return "Unknown"
	}
	if *rating <= 1200 {
		return "<=1200"
	}
	if *rating <= 1800 {
		return "1201-1800"
	}
	return ">1800"
}

func slugifyTag(tag string) string {
	normalized := strings.ToLower(strings.TrimSpace(tag))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	normalized = strings.ReplaceAll(normalized, "/", "-")
	return normalized
}

func nonNilStringSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
