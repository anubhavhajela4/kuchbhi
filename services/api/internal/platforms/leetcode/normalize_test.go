package leetcode

import "testing"

func TestNormalizeProfile(t *testing.T) {
	payload := []byte(`{
		"data": {
			"matchedUser": {
				"username": "alice",
				"profile": {
					"realName": "Alice Doe",
					"userAvatar": "https://example.com/avatar.png",
					"ranking": 12345,
					"reputation": 17
				},
				"submitStatsGlobal": {
					"acSubmissionNum": [
						{"difficulty": "All", "count": 42, "submissions": 60},
						{"difficulty": "Easy", "count": 20, "submissions": 24},
						{"difficulty": "Medium", "count": 18, "submissions": 28},
						{"difficulty": "Hard", "count": 4, "submissions": 8}
					]
				},
				"languageProblemCount": [
					{"languageName": "Go", "problemsSolved": 10}
				],
				"tagProblemCounts": {
					"fundamental": [
						{"tagName": "Array", "tagSlug": "array", "problemsSolved": 12}
					],
					"intermediate": [],
					"advanced": []
				},
				"badges": [
					{"displayName": "Annual Badge", "icon": "/badge.png"}
				],
				"userCalendar": {
					"streak": 4,
					"totalActiveDays": 512,
					"activeYears": [2024, 2025, 2026],
					"submissionCalendar": "{\"1700000000\": 2, \"1700086400\": 1}"
				}
			},
			"userContestRanking": {
				"attendedContestsCount": 3,
				"rating": 1512.5,
				"globalRanking": 10000,
				"topPercentage": 12.3
			},
			"recentSubmissionList": [
				{
					"id": "100",
					"title": "Two Sum",
					"titleSlug": "two-sum",
					"timestamp": "1700000000",
					"statusDisplay": "Accepted",
					"lang": "golang"
				}
			]
		}
	}`)

	profile, err := normalizeProfile(payload)
	if err != nil {
		t.Fatalf("normalizeProfile returned error: %v", err)
	}

	if profile.Username != "alice" {
		t.Fatalf("Username = %q, want alice", profile.Username)
	}

	if profile.TotalSolved != 42 || profile.EasySolved != 20 || profile.MediumSolved != 18 || profile.HardSolved != 4 {
		t.Fatalf("unexpected solved counts: total=%d easy=%d medium=%d hard=%d", profile.TotalSolved, profile.EasySolved, profile.MediumSolved, profile.HardSolved)
	}

	if len(profile.TopicStats) != 1 || profile.TopicStats[0].Slug != "array" {
		t.Fatalf("unexpected topic stats: %#v", profile.TopicStats)
	}

	if len(profile.LanguageStats) != 1 || profile.LanguageStats[0].Language != "Go" {
		t.Fatalf("unexpected language stats: %#v", profile.LanguageStats)
	}

	if profile.ContestRanking == nil || profile.ContestRanking.AttendedContests != 3 {
		t.Fatalf("unexpected contest ranking: %#v", profile.ContestRanking)
	}

	if profile.UserCalendar == nil || profile.UserCalendar.TotalActiveDays != 512 || profile.UserCalendar.Streak != 4 {
		t.Fatalf("unexpected user calendar: %#v", profile.UserCalendar)
	}

	if len(profile.RecentSubmissions) != 1 || profile.RecentSubmissions[0].TitleSlug != "two-sum" {
		t.Fatalf("unexpected recent submissions: %#v", profile.RecentSubmissions)
	}
}

func TestNormalizeProfileNotFound(t *testing.T) {
	_, err := normalizeProfile([]byte(`{"data":{"matchedUser":null}}`))
	if err != ErrProfileNotFound {
		t.Fatalf("err = %v, want %v", err, ErrProfileNotFound)
	}
}
