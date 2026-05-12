package dashboard

import "testing"

func TestAddLeetCodeCalendarDates(t *testing.T) {
	activeDates := map[string]struct{}{}
	payload := []byte(`{
		"data": {
			"matchedUser": {
				"userCalendar": {
					"totalActiveDays": 512,
					"submissionCalendar": "{\"1700000000\":2,\"1700086400\":1}"
				}
			}
		}
	}`)

	minimum := addProfilePayloadActiveDates(activeDates, "leetcode", payload)

	if minimum != 512 {
		t.Fatalf("minimum = %d, want 512", minimum)
	}
	if len(activeDates) != 2 {
		t.Fatalf("active dates = %d, want 2: %#v", len(activeDates), activeDates)
	}
	if total := totalUniqueActiveDays(activeDates, minimum); total != 512 {
		t.Fatalf("unique total = %d, want 512", total)
	}
}

func TestAddCodeChefHeatmapDatesFromCurrentProfilePage(t *testing.T) {
	activeDates := map[string]struct{}{}
	payload := []byte(`{
		"profilePage": "<script>var userDailySubmissionsStats = [{\"date\":\"2025-6-18\",\"value\":9}, {\"date\":\"2025-11-6\",\"value\":6}];</script>"
	}`)

	addProfilePayloadActiveDates(activeDates, "codechef", payload)

	if len(activeDates) != 2 {
		t.Fatalf("active dates = %d, want 2: %#v", len(activeDates), activeDates)
	}
	if _, ok := activeDates["2025-06-18"]; !ok {
		t.Fatalf("expected normalized 2025-06-18 date: %#v", activeDates)
	}
	if _, ok := activeDates["2025-11-06"]; !ok {
		t.Fatalf("expected normalized 2025-11-06 date: %#v", activeDates)
	}
}

func TestAddCodeChefHeatmapDatesFromCompactPayload(t *testing.T) {
	activeDates := map[string]struct{}{}
	payload := []byte(`{
		"activityHeatmap": [
			{"date":"2025-06-18","count":9},
			{"date":"2025-11-06","count":6}
		]
	}`)

	addProfilePayloadActiveDates(activeDates, "codechef", payload)

	if len(activeDates) != 2 {
		t.Fatalf("active dates = %d, want 2: %#v", len(activeDates), activeDates)
	}
}

func TestTotalUniqueActiveDaysDeduplicatesAcrossPlatforms(t *testing.T) {
	activeDates := map[string]struct{}{}
	addDashboardActiveDate(activeDates, "2026-05-01")
	addDashboardActiveDate(activeDates, "2026-05-01")
	addDashboardActiveDate(activeDates, "2026-05-02")

	total := totalUniqueActiveDays(activeDates, 0)

	if total != 2 {
		t.Fatalf("total = %d, want 2", total)
	}
}
