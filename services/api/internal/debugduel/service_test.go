package debugduel

import (
	"testing"
	"time"
)

func TestEvaluateSubmissionIgnoresFixTokensInComments(t *testing.T) {
	challenge := Challenge{
		VisibleTests:  []VisibleTest{{Name: "sample-1", Expected: "3"}},
		ExpectedFixes: []string{"high = (int)a.size() - 1", "low <= high"},
	}

	result := evaluateSubmission(challenge, `
		// high = (int)a.size() - 1
		// low <= high
		int search(vector<int>& a, int target) { return 0; }
	`)

	if result.solved {
		t.Fatalf("expected comment-only fix tokens to be rejected")
	}
	if result.hiddenPassed != 0 {
		t.Fatalf("expected no hidden fixes, got %d", result.hiddenPassed)
	}
}

func TestEvaluateSubmissionAcceptsCompactFixTokens(t *testing.T) {
	challenge := Challenge{
		VisibleTests:  []VisibleTest{{Name: "sample-1", Expected: "3"}},
		ExpectedFixes: []string{"high = (int)a.size() - 1", "low <= high"},
	}

	result := evaluateSubmission(challenge, `
		int search(vector<int>& a, int target) {
			int low = 0, high = (int)a.size()-1;
			while (low<=high) { return low; }
			return -1;
		}
	`)

	if !result.solved {
		t.Fatalf("expected normalized fix tokens to be accepted")
	}
	if result.hiddenPassed != 2 {
		t.Fatalf("expected two hidden fixes, got %d", result.hiddenPassed)
	}
}

func TestDetermineOutcomeUsesSolveTimeWhenBothPlayersSolve(t *testing.T) {
	first := time.Date(2026, 6, 8, 10, 0, 0, 0, time.UTC)
	second := first.Add(3 * time.Second)
	match := MatchState{
		ID: "match-1",
		Players: []PlayerSummary{
			{UserID: "player-one", Rating: 1500, Solved: true, SolvedAt: &second},
			{UserID: "player-two", Rating: 1500, Solved: true, SolvedAt: &first},
		},
		SecondsRemaining: 120,
	}

	winner, reason, rows := determineOutcome(match)

	if winner == nil || *winner != "player-two" {
		t.Fatalf("expected earlier solver to win, got %v", winner)
	}
	if reason != "race_condition" {
		t.Fatalf("expected race_condition, got %s", reason)
	}
	if len(rows) != 2 {
		t.Fatalf("expected rating rows for both humans, got %d", len(rows))
	}
}

func TestDetermineOutcomeGivesComputerWinOnTimeout(t *testing.T) {
	match := MatchState{
		ID: "match-1",
		Players: []PlayerSummary{
			{UserID: "human", Rating: 1500},
			{UserID: debugDuelComputerUserID, Rating: 1500, IsComputer: true},
		},
		SecondsRemaining: 0,
	}

	winner, reason, rows := determineOutcome(match)

	if winner == nil || *winner != debugDuelComputerUserID {
		t.Fatalf("expected computer to win on timeout, got %v", winner)
	}
	if reason != "bot_survived" {
		t.Fatalf("expected bot_survived, got %s", reason)
	}
	if len(rows) != 1 || rows[0].UserID != "human" || rows[0].Result != "loss" {
		t.Fatalf("expected one human loss rating row, got %+v", rows)
	}
}
