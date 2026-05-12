package dashboard

import (
	"testing"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
)

func TestBuildTopicRadarUsesSolvedCounts(t *testing.T) {
	stats := &platformStats{
		TopicStats: []leetcode.TopicStat{
			{Name: "Dynamic Programming", Solved: 150},
			{Name: "Graphs", Solved: 75},
		},
	}

	radar := buildTopicRadar(stats)

	if len(radar) != 2 {
		t.Fatalf("radar length = %d, want 2", len(radar))
	}
	if radar[0].Topic != "Dynamic Programming" || radar[0].Score != 150 {
		t.Fatalf("unexpected first radar point: %#v", radar[0])
	}
	if radar[1].Topic != "Graphs" || radar[1].Score != 75 {
		t.Fatalf("unexpected second radar point: %#v", radar[1])
	}
}
