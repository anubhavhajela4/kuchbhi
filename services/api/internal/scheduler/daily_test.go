package scheduler

import (
	"testing"
	"time"
)

func TestParseTimeOfDay(t *testing.T) {
	hour, minute, err := ParseTimeOfDay("03:30")
	if err != nil {
		t.Fatalf("ParseTimeOfDay returned error: %v", err)
	}
	if hour != 3 || minute != 30 {
		t.Fatalf("ParseTimeOfDay = %02d:%02d, want 03:30", hour, minute)
	}
}

func TestNextRunUsesTomorrowWhenTimeAlreadyPassed(t *testing.T) {
	location := time.FixedZone("test", 19800)
	now := time.Date(2026, 5, 19, 4, 0, 0, 0, location)
	next := NextRun(now, 3, 0)
	want := time.Date(2026, 5, 20, 3, 0, 0, 0, location)

	if !next.Equal(want) {
		t.Fatalf("NextRun = %s, want %s", next, want)
	}
}
