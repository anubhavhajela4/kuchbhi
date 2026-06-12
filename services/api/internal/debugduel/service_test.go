package debugduel

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSnapshotMatchEncodesEmptyCollectionsAsArrays(t *testing.T) {
	snapshot := snapshotMatch(&MatchState{})

	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}

	for _, field := range []string{"players", "rounds", "answers"} {
		value, ok := payload[field].([]any)
		if !ok {
			t.Fatalf("expected %s to encode as an array, got %#v", field, payload[field])
		}
		if len(value) != 0 {
			t.Fatalf("expected empty %s array, got %#v", field, value)
		}
	}
}

func TestCurrentRoundUsesFirstOpenedUnclosedRound(t *testing.T) {
	now := time.Date(2026, 6, 8, 10, 0, 0, 0, time.UTC)
	match := MatchState{
		Rounds: []MatchRound{
			{RoundNo: 1, OpenedAt: &now, ClosedAt: &now},
			{RoundNo: 2, OpenedAt: &now},
			{RoundNo: 3},
		},
	}

	current := match.currentRound()
	if current == nil || current.RoundNo != 2 {
		t.Fatalf("expected round 2 to be active, got %+v", current)
	}
}

func TestDetermineOutcomeUsesPointLeader(t *testing.T) {
	match := MatchState{
		ID: "match-1",
		Players: []PlayerSummary{
			{UserID: "player-one", Rating: 1500},
			{UserID: "player-two", Rating: 1500},
		},
		Answers: []Answer{
			{UserID: "player-one", PointsAwarded: 1},
			{UserID: "player-one", PointsAwarded: 1},
			{UserID: "player-two", PointsAwarded: 1},
		},
		SecondsRemaining: 120,
	}

	winner, reason, rows := determineOutcome(match)

	if winner == nil || *winner != "player-one" {
		t.Fatalf("expected player-one to win, got %v", winner)
	}
	if reason != "points_lead" {
		t.Fatalf("expected points_lead, got %s", reason)
	}
	if len(rows) != 2 {
		t.Fatalf("expected rating rows for both humans, got %d", len(rows))
	}
	if rows[0].Result != "win" || rows[1].Result != "loss" {
		t.Fatalf("unexpected rating results: %+v", rows)
	}
}

func TestDetermineOutcomeDrawKeepsWinnerNil(t *testing.T) {
	match := MatchState{
		ID: "match-1",
		Players: []PlayerSummary{
			{UserID: "player-one", Rating: 1500},
			{UserID: "player-two", Rating: 1500},
		},
		Answers: []Answer{
			{UserID: "player-one", PointsAwarded: 1},
			{UserID: "player-two", PointsAwarded: 1},
		},
		SecondsRemaining: 0,
	}

	winner, reason, rows := determineOutcome(match)

	if winner != nil {
		t.Fatalf("expected draw with nil winner, got %v", winner)
	}
	if reason != "timer_expired" {
		t.Fatalf("expected timer_expired draw reason, got %s", reason)
	}
	if len(rows) != 2 || rows[0].Result != "draw" || rows[1].Result != "draw" {
		t.Fatalf("expected draw rating rows, got %+v", rows)
	}
}

func TestComputerIsExcludedFromRatingRows(t *testing.T) {
	match := MatchState{
		ID: "match-1",
		Players: []PlayerSummary{
			{UserID: "human", Rating: 1500},
			{UserID: debugDuelComputerUserID, Rating: 1500, IsComputer: true},
		},
		Answers: []Answer{
			{UserID: debugDuelComputerUserID, PointsAwarded: 3},
			{UserID: "human", PointsAwarded: 1},
		},
		SecondsRemaining: 0,
	}

	winner, reason, rows := determineOutcome(match)

	if winner == nil || *winner != debugDuelComputerUserID {
		t.Fatalf("expected computer to win, got %v", winner)
	}
	if reason != "points_lead" {
		t.Fatalf("expected points_lead, got %s", reason)
	}
	if len(rows) != 1 || rows[0].UserID != "human" || rows[0].Result != "loss" {
		t.Fatalf("expected one human loss rating row, got %+v", rows)
	}
}
