package codechef

import "testing"

func TestNormalizeProfilePage(t *testing.T) {
	payload := []byte(`
		<html>
			<body>
				<h1>Alice Chef</h1>
				<ul>
					<li>Username: 4★alice</li>
					<li>Country: India</li>
					<li>Student/Professional:Student</li>
					<li>Institution:Example Institute</li>
				</ul>
				<section>
					<h3>Rating Graph</h3>
					No. of Contests Participated: 2
					<script>
						var all_rating = [
							{"code":"START1","name":"Starters 1 Division 2","rating":"1400","rank":"52","end_date":"2026-04-01 22:30:00"},
							{"code":"START2","name":"Starters 2 Division 2","rating":"1520","rank":"18","end_date":"2026-05-01 22:30:00"}
						];
						var user_daily_submissions = [
							{"date":"2026-05-01","count":3}
						];
					</script>
				</section>
				<section>
					<h3>Contests</h3>
					<h5>Starters 2 Division 2</h5>
					<p>
						<a href="/problems/ARRCHEF">Array Chef</a>,
						<a href="/problems/GRPCHEF">Graph Chef</a>
					</p>
					<h5>July Cook-Off</h5>
					<p><a href="/problems/DPFOOD">DP Food</a></p>
				</section>
				<p>Total Problems Solved: 3</p>
				<div>1520</div>
				<div>(Div 2)</div>
				<div>★★★★</div>
				<div>CodeChef Rating (Highest Rating 1520)</div>
				<ul>
					<li>Global Rank: 42</li>
					<li>Country Rank: 7</li>
				</ul>
				<div>0?i Provisional Rating</div>
				<div>DSA Rating (Highest Rating 0)</div>
				<img alt="Problem Solver - Bronze Badge" />
				<div>Problem Solver - Bronze Badge</div>
				<div>Received for solving 50 Problems</div>
			</body>
		</html>
	`)

	profile, err := normalizeProfilePage("alice", payload)
	if err != nil {
		t.Fatalf("normalizeProfilePage returned error: %v", err)
	}

	if profile.Handle != "alice" || profile.DisplayName != "Alice Chef" {
		t.Fatalf("unexpected identity: handle=%q display=%q", profile.Handle, profile.DisplayName)
	}
	if profile.TotalSolved != 3 || profile.ContestCount != 2 {
		t.Fatalf("unexpected totals: solved=%d contests=%d", profile.TotalSolved, profile.ContestCount)
	}
	if profile.Rating == nil || *profile.Rating != 1520 || profile.HighestRating == nil || *profile.HighestRating != 1520 {
		t.Fatalf("unexpected rating: current=%v highest=%v", profile.Rating, profile.HighestRating)
	}
	if profile.DSARating == nil || *profile.DSARating != 0 || profile.DSAHighestRating == nil || *profile.DSAHighestRating != 0 {
		t.Fatalf("unexpected dsa rating: current=%v highest=%v", profile.DSARating, profile.DSAHighestRating)
	}
	if len(profile.SolvedProblems) != 3 {
		t.Fatalf("SolvedProblems length = %d, want 3", len(profile.SolvedProblems))
	}
	if len(profile.RatingHistory) != 2 || profile.RatingHistory[1].OldRating != 1400 {
		t.Fatalf("unexpected rating history: %#v", profile.RatingHistory)
	}
	if len(profile.ActivityHeatmap) != 1 || profile.ActivityHeatmap[0].Count != 3 {
		t.Fatalf("unexpected activity heatmap: %#v", profile.ActivityHeatmap)
	}
	if len(profile.Badges) == 0 {
		t.Fatalf("expected badges, got none")
	}
}

func TestNormalizeProfilePageCurrentHeatmapVariable(t *testing.T) {
	payload := []byte(`
		<html>
			<body>
				<h1>Alice Chef</h1>
				<script>
					var userDailySubmissionsStats = [
						{"date":"2025-6-18","value":9},
						{"date":"2025-11-6","value":6}
					];
				</script>
				<h3>Total Problems Solved: 2</h3>
			</body>
		</html>
	`)

	profile, err := normalizeProfilePage("alice", payload)
	if err != nil {
		t.Fatalf("normalizeProfilePage returned error: %v", err)
	}

	if len(profile.ActivityHeatmap) != 2 {
		t.Fatalf("ActivityHeatmap length = %d, want 2", len(profile.ActivityHeatmap))
	}
	if profile.ActivityHeatmap[0].Date != "2025-06-18" || profile.ActivityHeatmap[0].Count != 9 {
		t.Fatalf("unexpected first heatmap day: %#v", profile.ActivityHeatmap[0])
	}
}

func TestNormalizeRecentSubmissionsFromHTMLPayload(t *testing.T) {
	payload := []byte(`{
		"content": "<table><tr><td>2026-05-01 20:15:00</td><td><a href=\"/problems/ARRCHEF\">Array Chef</a></td><td>C++17</td><td>Accepted</td><td><a href=\"/viewsolution/12345\">view</a></td></tr></table>"
	}`)

	submissions, err := normalizeRecentSubmissions(payload)
	if err != nil {
		t.Fatalf("normalizeRecentSubmissions returned error: %v", err)
	}

	if len(submissions) != 1 {
		t.Fatalf("submissions length = %d, want 1", len(submissions))
	}
	submission := submissions[0]
	if submission.ID != "12345" || submission.ProblemCode != "ARRCHEF" || submission.Verdict != "AC" || submission.Language != "C++17" {
		t.Fatalf("unexpected submission: %#v", submission)
	}
	if submission.SubmittedAtUnix == 0 {
		t.Fatalf("expected parsed submission timestamp")
	}
}

func TestNormalizeRecentSubmissionsFromCodeChefCurrentHTML(t *testing.T) {
	payload := []byte(`{
		"content": "<table><tr><td title='09:21 PM 29/04/26'><span class='tooltiptext'>09:21 PM 29/04/26</span></td><td title='MINDSTC'><a href='/START236B/problems/MINDSTC' target='_blank'>MINDSTC</a></td><td><span title='accepted'>accepted</span></td><td>C++17</td><td><a href='/viewsolution/98765'>view</a></td></tr></table>"
	}`)

	submissions, err := normalizeRecentSubmissions(payload)
	if err != nil {
		t.Fatalf("normalizeRecentSubmissions returned error: %v", err)
	}

	if len(submissions) != 1 {
		t.Fatalf("submissions length = %d, want 1", len(submissions))
	}
	submission := submissions[0]
	if submission.ID != "98765" || submission.ProblemCode != "MINDSTC" || submission.Verdict != "AC" {
		t.Fatalf("unexpected submission: %#v", submission)
	}
	if submission.SubmittedAtUnix == 0 {
		t.Fatalf("expected parsed current CodeChef timestamp")
	}
}

func TestNormalizeProfilePageNotFound(t *testing.T) {
	_, err := normalizeProfilePage("missing", []byte(`<html><body>User not found</body></html>`))
	if err != ErrProfileNotFound {
		t.Fatalf("err = %v, want %v", err, ErrProfileNotFound)
	}
}
