package dashboard

import "testing"

func TestAddLeetCodeCalendarDates(t *testing.T) {
	activeDates := map[string]map[string]struct{}{}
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
	if len(activeDates["leetcode"]) != 2 {
		t.Fatalf("active dates = %d, want 2: %#v", len(activeDates), activeDates)
	}
	if total := cumulativePlatformActiveDays(activeDates, map[string]int{"leetcode": minimum}); total != 512 {
		t.Fatalf("cumulative total = %d, want 512", total)
	}
}

func TestAddCodeChefHeatmapDatesFromCurrentProfilePage(t *testing.T) {
	activeDates := map[string]map[string]struct{}{}
	payload := []byte(`{
		"profilePage": "<script>var userDailySubmissionsStats = [{\"date\":\"2025-6-18\",\"value\":9}, {\"date\":\"2025-11-6\",\"value\":6}];</script>"
	}`)

	addProfilePayloadActiveDates(activeDates, "codechef", payload)

	if len(activeDates["codechef"]) != 2 {
		t.Fatalf("active dates = %d, want 2: %#v", len(activeDates), activeDates)
	}
	if _, ok := activeDates["codechef"]["2025-06-18"]; !ok {
		t.Fatalf("expected normalized 2025-06-18 date: %#v", activeDates)
	}
	if _, ok := activeDates["codechef"]["2025-11-06"]; !ok {
		t.Fatalf("expected normalized 2025-11-06 date: %#v", activeDates)
	}
}

func TestCumulativePlatformActiveDaysCountsPlatformsSeparately(t *testing.T) {
	activeDates := map[string]map[string]struct{}{}
	addDashboardActiveDate(activeDates, "codeforces", "2026-05-01")
	addDashboardActiveDate(activeDates, "leetcode", "2026-05-01")
	addDashboardActiveDate(activeDates, "codechef", "2026-05-02")

	total := cumulativePlatformActiveDays(activeDates, map[string]int{})

	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
}
