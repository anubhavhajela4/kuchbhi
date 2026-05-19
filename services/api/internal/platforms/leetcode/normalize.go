package leetcode

import (
	"encoding/json"
	"fmt"
	"strconv"
)

func normalizeProfile(payload []byte) (*Profile, error) {
	var response graphQLResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return nil, fmt.Errorf("decode leetcode response: %w", err)
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("leetcode graphql error: %s", response.Errors[0].Message)
	}

	if response.Data.MatchedUser == nil {
		return nil, ErrProfileNotFound
	}

	user := response.Data.MatchedUser
	profile := &Profile{
		Username:            user.Username,
		DisplayName:         user.Profile.RealName,
		AvatarURL:           user.Profile.UserAvatar,
		Ranking:             user.Profile.Ranking,
		Reputation:          user.Profile.Reputation,
		TopicStats:          normalizeTopicStats(user.TagProblemCounts),
		LanguageStats:       normalizeLanguageStats(user.LanguageProblemCount),
		Badges:              normalizeBadges(user.Badges),
		ContestRanking:      normalizeContestRanking(response.Data.UserContestRanking),
		ContestHistory:      normalizeContestHistory(response.Data.UserContestHistory),
		UserCalendar:        normalizeUserCalendar(user.UserCalendar),
		RecentSubmissions:   normalizeRecentSubmissions(response.Data.RecentSubmissionList),
		AcceptedSubmissions: normalizeRecentAcceptedSubmissions(response.Data.RecentAcceptedSubmissionList),
		RawPayload:          append([]byte(nil), payload...),
	}

	for _, stat := range user.SubmitStatsGlobal.ACSubmissionNum {
		switch stat.Difficulty {
		case "All":
			profile.TotalSolved = stat.Count
		case "Easy":
			profile.EasySolved = stat.Count
		case "Medium":
			profile.MediumSolved = stat.Count
		case "Hard":
			profile.HardSolved = stat.Count
		}
	}

	return profile, nil
}

func normalizeTopicStats(counts tagProblemCounts) []TopicStat {
	stats := make([]TopicStat, 0, len(counts.Fundamental)+len(counts.Intermediate)+len(counts.Advanced))
	stats = appendTopicStats(stats, "fundamental", counts.Fundamental)
	stats = appendTopicStats(stats, "intermediate", counts.Intermediate)
	stats = appendTopicStats(stats, "advanced", counts.Advanced)

	return stats
}

func appendTopicStats(stats []TopicStat, category string, counts []tagProblemCount) []TopicStat {
	for _, count := range counts {
		stats = append(stats, TopicStat{
			Category: category,
			Name:     count.TagName,
			Slug:     count.TagSlug,
			Solved:   count.ProblemsSolved,
		})
	}

	return stats
}

func normalizeLanguageStats(counts []languageProblemCount) []LanguageStat {
	stats := make([]LanguageStat, 0, len(counts))
	for _, count := range counts {
		stats = append(stats, LanguageStat{
			Language: count.LanguageName,
			Solved:   count.ProblemsSolved,
		})
	}

	return stats
}

func normalizeBadges(rawBadges []badgeRaw) []Badge {
	badges := make([]Badge, 0, len(rawBadges))
	for _, badge := range rawBadges {
		badges = append(badges, Badge{
			Name: badge.DisplayName,
			Icon: badge.Icon,
		})
	}

	return badges
}

func normalizeContestRanking(raw *userContestRanking) *ContestRanking {
	if raw == nil {
		return nil
	}

	return &ContestRanking{
		AttendedContests: raw.AttendedContestsCount,
		Rating:           raw.Rating,
		GlobalRanking:    raw.GlobalRanking,
		TopPercentage:    raw.TopPercentage,
	}
}

func normalizeUserCalendar(raw *userCalendarRaw) *UserCalendar {
	if raw == nil {
		return nil
	}

	return &UserCalendar{
		Streak:             raw.Streak,
		TotalActiveDays:    raw.TotalActiveDays,
		ActiveYears:        append([]int(nil), raw.ActiveYears...),
		SubmissionCalendar: raw.SubmissionCalendar,
	}
}

func normalizeContestHistory(rawHistory []contestHistoryRaw) []ContestHistoryPoint {
	history := make([]ContestHistoryPoint, 0, len(rawHistory))
	for _, point := range rawHistory {
		if !point.Attended || point.Contest.Title == "" || point.Contest.StartTime <= 0 {
			continue
		}

		history = append(history, ContestHistoryPoint{
			ContestID:      fmt.Sprintf("%d", point.Contest.StartTime),
			ContestName:    point.Contest.Title,
			Rank:           point.Ranking,
			Rating:         point.Rating,
			RatedAtUnix:    point.Contest.StartTime,
			ProblemsSolved: point.ProblemsSolved,
			TotalProblems:  point.TotalProblems,
		})
	}

	return history
}

func normalizeRecentSubmissions(rawSubmissions []recentSubmissionRaw) []RecentSubmission {
	submissions := make([]RecentSubmission, 0, len(rawSubmissions))
	for _, submission := range rawSubmissions {
		timestamp, _ := strconv.ParseInt(submission.Timestamp, 10, 64)
		submissions = append(submissions, RecentSubmission{
			ID:            submission.ID,
			Title:         submission.Title,
			TitleSlug:     submission.TitleSlug,
			StatusDisplay: submission.StatusDisplay,
			Language:      submission.Lang,
			Timestamp:     timestamp,
		})
	}

	return submissions
}

func normalizeRecentAcceptedSubmissions(rawSubmissions []recentAcceptedSubmissionRaw) []RecentSubmission {
	submissions := make([]RecentSubmission, 0, len(rawSubmissions))
	for _, submission := range rawSubmissions {
		timestamp, _ := strconv.ParseInt(submission.Timestamp, 10, 64)
		submissions = append(submissions, RecentSubmission{
			ID:            submission.ID,
			Title:         submission.Title,
			TitleSlug:     submission.TitleSlug,
			StatusDisplay: "Accepted",
			Timestamp:     timestamp,
		})
	}

	return submissions
}

func normalizeTopicTags(rawTags []topicTagRaw) []TopicTag {
	tags := make([]TopicTag, 0, len(rawTags))
	for _, tag := range rawTags {
		tags = append(tags, TopicTag{
			Name: tag.Name,
			Slug: tag.Slug,
		})
	}

	return tags
}
