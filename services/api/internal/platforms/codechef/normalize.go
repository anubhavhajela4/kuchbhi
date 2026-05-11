package codechef

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	scriptStylePattern    = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	tagPattern            = regexp.MustCompile(`(?is)<[^>]+>`)
	spacePattern          = regexp.MustCompile(`\s+`)
	h1Pattern             = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	problemLinkPattern    = regexp.MustCompile(`(?is)<a[^>]+href=["'][^"']*/problems/([A-Za-z0-9_]+)[^"']*["'][^>]*>(.*?)</a>`)
	contestHeadingPattern = regexp.MustCompile(`(?is)<h5[^>]*>(.*?)</h5>`)
	badgeImagePattern     = regexp.MustCompile(`(?is)<img[^>]+alt=["']([^"']+Badge[^"']*)["'][^>]*>`)
	rowPattern            = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	cellPattern           = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
)

func normalizeProfilePage(handle string, payload []byte) (*Profile, error) {
	raw := string(payload)
	text := htmlToText(raw)
	if looksLikeMissingProfile(text) {
		return nil, ErrProfileNotFound
	}

	profile := &Profile{
		Handle:     handle,
		RawPayload: append([]byte(nil), payload...),
	}

	if match := h1Pattern.FindStringSubmatch(raw); len(match) > 1 {
		profile.DisplayName = cleanText(match[1])
	}
	if profile.DisplayName == "" {
		profile.DisplayName = extractLineValue(text, "Name:")
	}

	if parsedHandle := extractUsername(text); parsedHandle != "" {
		profile.Handle = parsedHandle
	}

	profile.Country = extractLineValue(text, "Country:")
	profile.StudentOrProfessional = extractLineValue(text, "Student/Professional:")
	profile.Organization = firstNonEmpty(
		extractLineValue(text, "Institution:"),
		extractLineValue(text, "Organisation:"),
	)
	profile.TotalSolved = extractIntAfter(text, "Total Problems Solved:")
	profile.ContestCount = extractIntAfter(text, "No. of Contests Participated:")
	profile.Rating, profile.HighestRating, profile.Division, profile.Stars = extractPrimaryRating(text)
	profile.DSARating, profile.DSAHighestRating = extractDSARating(text)
	profile.GlobalRank = extractRankAfter(text, "Global Rank")
	profile.CountryRank = extractRankAfter(text, "Country Rank")

	profile.SolvedProblems = extractSolvedProblems(raw)
	if profile.TotalSolved == 0 {
		profile.TotalSolved = len(profile.SolvedProblems)
	}

	profile.RatingHistory = extractRatingHistory(raw, text)
	if profile.ContestCount == 0 {
		profile.ContestCount = len(profile.RatingHistory)
	}

	profile.Badges = extractBadges(raw, text)
	profile.ActivityHeatmap = extractActivityHeatmap(raw)

	return profile, nil
}

func normalizeRecentSubmissions(payload []byte) ([]RecentSubmission, error) {
	raw := strings.TrimSpace(string(payload))
	if raw == "" {
		return []RecentSubmission{}, nil
	}

	var decoded any
	if err := json.Unmarshal(payload, &decoded); err == nil {
		switch value := decoded.(type) {
		case []any:
			return recentFromArray(value), nil
		case map[string]any:
			if submissions, ok := value["submissions"].([]any); ok {
				return recentFromArray(submissions), nil
			}
			for _, key := range []string{"content", "html", "data"} {
				if content, ok := value[key].(string); ok {
					return recentFromHTML(content), nil
				}
			}
		}
	}

	return recentFromHTML(raw), nil
}

func extractSolvedProblems(raw string) []Problem {
	problemsByCode := map[string]Problem{}
	headingMatches := contestHeadingPattern.FindAllStringSubmatchIndex(raw, -1)
	for index, match := range headingMatches {
		contestName := cleanText(raw[match[2]:match[3]])
		category := contestCategory(contestName)
		blockStart := match[1]
		blockEnd := len(raw)
		if index+1 < len(headingMatches) {
			blockEnd = headingMatches[index+1][0]
		} else if sectionEnd := strings.Index(strings.ToLower(raw[blockStart:]), "</section>"); sectionEnd >= 0 {
			blockEnd = blockStart + sectionEnd
		}
		block := raw[blockStart:blockEnd]

		for _, problemMatch := range problemLinkPattern.FindAllStringSubmatch(block, -1) {
			code := strings.ToUpper(strings.TrimSpace(problemMatch[1]))
			if code == "" {
				continue
			}
			problemsByCode[code] = Problem{
				Code:        code,
				Name:        cleanText(problemMatch[2]),
				ContestName: contestName,
				Category:    category,
			}
		}
	}

	if len(problemsByCode) == 0 {
		for _, match := range problemLinkPattern.FindAllStringSubmatch(raw, -1) {
			code := strings.ToUpper(strings.TrimSpace(match[1]))
			if code == "" {
				continue
			}
			problemsByCode[code] = Problem{
				Code:     code,
				Name:     cleanText(match[2]),
				Category: "practice",
			}
		}
	}

	problems := make([]Problem, 0, len(problemsByCode))
	for _, problem := range problemsByCode {
		problems = append(problems, problem)
	}
	sort.Slice(problems, func(i, j int) bool {
		return problems[i].Code < problems[j].Code
	})

	return problems
}

func extractRatingHistory(raw string, text string) []RatingChange {
	if payload := extractJSONArrayAssignment(raw, "all_rating"); len(payload) > 0 {
		history := ratingHistoryFromJSON(payload)
		if len(history) > 0 {
			return history
		}
	}

	return ratingHistoryFromText(text)
}

func ratingHistoryFromJSON(payload []byte) []RatingChange {
	var rawEvents []map[string]any
	if err := json.Unmarshal(payload, &rawEvents); err != nil {
		return []RatingChange{}
	}

	events := make([]RatingChange, 0, len(rawEvents))
	for _, raw := range rawEvents {
		newRating := intFromAny(firstPresent(raw, "rating", "new_rating"))
		if newRating == 0 {
			continue
		}
		contestName := stringFromAny(firstPresent(raw, "name", "contest_name"))
		ratedAt := parseCodeChefTime(stringFromAny(firstPresent(raw, "end_date", "date")))
		if ratedAt == 0 {
			continue
		}

		contestID := stringFromAny(firstPresent(raw, "code", "contest_code"))
		if contestID == "" {
			contestID = makeContestID(contestName, ratedAt)
		}

		events = append(events, RatingChange{
			ContestID:   contestID,
			ContestName: contestName,
			Rank:        intFromAny(firstPresent(raw, "rank", "global_rank")),
			NewRating:   newRating,
			RatedAtUnix: ratedAt,
		})
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].RatedAtUnix < events[j].RatedAtUnix
	})
	for index := range events {
		if index > 0 {
			events[index].OldRating = events[index-1].NewRating
		}
	}

	return events
}

func ratingHistoryFromText(text string) []RatingChange {
	pattern := regexp.MustCompile(`(?is)(\d{3,5})\s*\(\s*([+-]?\d+)\s*\)\s*Rating.*?\n\s*([^\n]+?)\s*\((\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\).*?Global Rank:\s*([0-9]+)`)
	matches := pattern.FindAllStringSubmatch(text, -1)
	events := make([]RatingChange, 0, len(matches))
	for _, match := range matches {
		newRating, _ := strconv.Atoi(strings.TrimSpace(match[1]))
		delta, _ := strconv.Atoi(strings.TrimSpace(match[2]))
		ratedAt := parseCodeChefTime(strings.TrimSpace(match[4]))
		if newRating == 0 || ratedAt == 0 {
			continue
		}

		events = append(events, RatingChange{
			ContestID:   makeContestID(match[3], ratedAt),
			ContestName: cleanText(match[3]),
			Rank:        mustAtoi(match[5]),
			OldRating:   newRating - delta,
			NewRating:   newRating,
			RatedAtUnix: ratedAt,
		})
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].RatedAtUnix < events[j].RatedAtUnix
	})

	return events
}

func extractBadges(raw string, text string) []Badge {
	seen := map[string]struct{}{}
	badges := []Badge{}
	for _, match := range badgeImagePattern.FindAllStringSubmatch(raw, -1) {
		name := cleanText(match[1])
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		badges = append(badges, Badge{Name: name})
	}

	lines := strings.Split(text, "\n")
	for index, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.Contains(strings.ToLower(line), "badge") || strings.HasPrefix(line, "Image:") {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		description := ""
		if index+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[index+1]), "Received for") {
			description = strings.TrimSpace(lines[index+1])
		}
		seen[line] = struct{}{}
		badges = append(badges, Badge{Name: line, Description: description})
	}

	return badges
}

func extractActivityHeatmap(raw string) []ActivityDay {
	for _, variable := range []string{"userDailySubmissionsStats", "user_daily_submissions", "dailySubmissions", "heatmapData"} {
		payload := extractJSONArrayAssignment(raw, variable)
		if len(payload) == 0 {
			continue
		}

		var items []map[string]any
		if err := json.Unmarshal(payload, &items); err != nil {
			continue
		}

		days := make([]ActivityDay, 0, len(items))
		for _, item := range items {
			date := stringFromAny(firstPresent(item, "date", "day"))
			count := intFromAny(firstPresent(item, "count", "value", "submissions"))
			date = normalizeActivityDate(date)
			if date == "" || count <= 0 {
				continue
			}
			days = append(days, ActivityDay{Date: date, Count: count})
		}
		if len(days) > 0 {
			sort.Slice(days, func(i, j int) bool {
				return days[i].Date < days[j].Date
			})
			return days
		}
	}

	return []ActivityDay{}
}

func normalizeActivityDate(value string) string {
	value = cleanSpaces(value)
	if value == "" {
		return ""
	}

	for _, layout := range []string{"2006-01-02", "2006-1-2"} {
		parsed, err := time.ParseInLocation(layout, value, time.UTC)
		if err == nil {
			return parsed.Format("2006-01-02")
		}
	}

	return ""
}

func recentFromArray(items []any) []RecentSubmission {
	submissions := make([]RecentSubmission, 0, len(items))
	for _, item := range items {
		raw, ok := item.(map[string]any)
		if !ok {
			continue
		}
		submittedAt := int64(intFromAny(firstPresent(raw, "submittedAtUnix", "time", "timestamp")))
		if submittedAt == 0 {
			submittedAt = parseCodeChefTime(stringFromAny(firstPresent(raw, "submittedAt", "date")))
		}

		submission := RecentSubmission{
			ID:              stringFromAny(firstPresent(raw, "id", "solutionId", "solution_id")),
			ProblemCode:     strings.ToUpper(stringFromAny(firstPresent(raw, "problemCode", "problem_code", "code"))),
			ProblemName:     stringFromAny(firstPresent(raw, "problemName", "problem_name", "name")),
			ContestCode:     strings.ToUpper(stringFromAny(firstPresent(raw, "contestCode", "contest_code"))),
			Verdict:         stringFromAny(firstPresent(raw, "verdict", "result", "status")),
			Language:        stringFromAny(firstPresent(raw, "language", "lang")),
			Score:           stringFromAny(firstPresent(raw, "score", "points")),
			SubmittedAtUnix: submittedAt,
		}
		if submission.ID == "" && submission.ProblemCode == "" && submission.ProblemName == "" {
			continue
		}
		submissions = append(submissions, submission)
	}

	return submissions
}

func recentFromHTML(raw string) []RecentSubmission {
	rows := rowPattern.FindAllStringSubmatch(raw, -1)
	submissions := make([]RecentSubmission, 0, len(rows))
	for _, row := range rows {
		cells := extractCells(row[1])
		if len(cells) == 0 {
			continue
		}

		problemCode, problemName := firstProblemLink(row[1])
		submissionID := firstRegexpGroup(row[1], `(?i)/viewsolution/([0-9]+)`)
		contestCode := strings.ToUpper(firstRegexpGroup(row[1], `(?i)/(?:submit|status)/([A-Za-z0-9_]+)`))
		submittedAt := int64(0)
		verdict := ""
		language := ""
		score := ""

		for _, cell := range cells {
			if submittedAt == 0 {
				submittedAt = parseCodeChefTime(cell)
			}
			if verdict == "" {
				verdict = verdictFromText(cell)
			}
			if language == "" && looksLikeLanguage(cell) {
				language = cell
			}
			if score == "" && looksLikeScore(cell) {
				score = cell
			}
		}

		if verdict == "" {
			verdict = verdictFromText(cleanText(row[1]))
		}
		if problemName == "" && len(cells) > 0 {
			problemName = cells[0]
		}
		if problemCode == "" && problemName == "" {
			continue
		}

		submissions = append(submissions, RecentSubmission{
			ID:              submissionID,
			ProblemCode:     strings.ToUpper(problemCode),
			ProblemName:     problemName,
			ContestCode:     contestCode,
			Verdict:         verdict,
			Language:        language,
			Score:           score,
			SubmittedAtUnix: submittedAt,
		})
	}

	return submissions
}

func htmlToText(raw string) string {
	withoutScripts := scriptStylePattern.ReplaceAllString(raw, "\n")
	withoutTags := tagPattern.ReplaceAllString(withoutScripts, "\n")
	lines := strings.Split(html.UnescapeString(withoutTags), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = cleanSpaces(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}

	return strings.Join(cleaned, "\n")
}

func cleanText(value string) string {
	return cleanSpaces(html.UnescapeString(tagPattern.ReplaceAllString(value, " ")))
}

func cleanSpaces(value string) string {
	return strings.TrimSpace(spacePattern.ReplaceAllString(value, " "))
}

func looksLikeMissingProfile(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "user not found") ||
		strings.Contains(lower, "no such user") ||
		strings.Contains(lower, "page not found")
}

func extractLineValue(text string, label string) string {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, label) {
			return strings.TrimSpace(strings.TrimPrefix(line, label))
		}
	}

	return ""
}

func extractUsername(text string) string {
	value := extractLineValue(text, "Username:")
	value = strings.TrimSpace(value)
	value = strings.TrimLeft(value, "0123456789★ ")
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}

func extractIntAfter(text string, label string) int {
	index := strings.Index(text, label)
	if index < 0 {
		return 0
	}
	rest := text[index+len(label):]
	match := regexp.MustCompile(`\d+`).FindString(rest)
	return mustAtoi(match)
}

func extractPrimaryRating(text string) (*int, *int, string, int) {
	pattern := regexp.MustCompile(`(?is)(\d{3,5})\s*\(Div\s*([^)]+)\)\s*([★*]+)?\s*CodeChef Rating\s*\(Highest Rating\s*(\d{3,5})\)`)
	match := pattern.FindStringSubmatch(text)
	if len(match) == 0 {
		return nil, nil, "", 0
	}

	rating := mustAtoi(match[1])
	highest := mustAtoi(match[4])
	stars := strings.Count(match[3], "★")
	return &rating, &highest, cleanText(match[2]), stars
}

func extractDSARating(text string) (*int, *int) {
	index := strings.Index(text, "DSA Rating")
	if index < 0 {
		return nil, nil
	}

	before := strings.Split(text[:index], "\n")
	rating := 0
	for lineIndex := len(before) - 1; lineIndex >= 0; lineIndex-- {
		match := regexp.MustCompile(`\d+`).FindString(before[lineIndex])
		if match == "" {
			continue
		}
		rating = mustAtoi(match)
		break
	}

	after := text[index:]
	highest := 0
	if match := regexp.MustCompile(`DSA Rating\s*\(Highest Rating\s*(\d{1,5})\)`).FindStringSubmatch(after); len(match) > 1 {
		highest = mustAtoi(match[1])
	}

	return &rating, &highest
}

func extractRankAfter(text string, label string) *int {
	pattern := regexp.MustCompile(label + `:\s*(?:Inactive\s+)?([0-9]+)`)
	match := pattern.FindStringSubmatch(text)
	if len(match) == 0 {
		return nil
	}

	value := mustAtoi(match[1])
	if value == 0 {
		return nil
	}

	return &value
}

func extractCells(row string) []string {
	matches := cellPattern.FindAllStringSubmatch(row, -1)
	cells := make([]string, 0, len(matches))
	for _, match := range matches {
		cell := cleanText(match[1])
		if cell != "" {
			cells = append(cells, cell)
		}
	}

	return cells
}

func firstProblemLink(raw string) (string, string) {
	match := problemLinkPattern.FindStringSubmatch(raw)
	if len(match) == 0 {
		return "", ""
	}

	return strings.ToUpper(strings.TrimSpace(match[1])), cleanText(match[2])
}

func firstRegexpGroup(value string, pattern string) string {
	match := regexp.MustCompile(pattern).FindStringSubmatch(value)
	if len(match) < 2 {
		return ""
	}

	return cleanText(match[1])
}

func verdictFromText(value string) string {
	lower := strings.ToLower(value)
	switch {
	case strings.Contains(lower, "accepted") || strings.Contains(lower, "correct answer") || lower == "ac":
		return "AC"
	case strings.Contains(lower, "wrong"):
		return "WA"
	case strings.Contains(lower, "time limit"):
		return "TLE"
	case strings.Contains(lower, "runtime"):
		return "RTE"
	case strings.Contains(lower, "compilation"):
		return "CE"
	default:
		return ""
	}
}

func looksLikeLanguage(value string) bool {
	lower := strings.ToLower(value)
	languages := []string{"c++", "cpp", "python", "py", "java", "go", "golang", "c#", "c ", "rust", "kotlin", "javascript", "pypy"}
	for _, language := range languages {
		if strings.Contains(lower, language) {
			return true
		}
	}

	return false
}

func looksLikeScore(value string) bool {
	lower := strings.ToLower(value)
	if strings.Contains(lower, "pts") || strings.Contains(lower, "points") {
		return true
	}
	_, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return err == nil
}

func parseCodeChefTime(value string) int64 {
	value = cleanSpaces(value)
	if value == "" {
		return 0
	}

	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"03:04 PM 02/01/06",
		"3:04 PM 02/01/06",
		"03:04 PM 02/01/2006",
		"3:04 PM 02/01/2006",
		"02 Jan 2006 15:04:05",
		"02 Jan 2006 15:04",
		"Jan 02, 2006 15:04",
		"02/01/2006 15:04:05",
		"02/01/2006 15:04",
	}
	for _, layout := range layouts {
		parsed, err := time.ParseInLocation(layout, value, time.UTC)
		if err == nil {
			return parsed.UTC().Unix()
		}
	}

	return 0
}

func extractJSONArrayAssignment(raw string, name string) []byte {
	index := strings.Index(raw, name)
	if index < 0 {
		return nil
	}
	start := strings.Index(raw[index:], "[")
	if start < 0 {
		return nil
	}
	start += index

	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(raw); i++ {
		character := raw[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if character == '\\' {
				escaped = true
				continue
			}
			if character == '"' {
				inString = false
			}
			continue
		}

		switch character {
		case '"':
			inString = true
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return []byte(raw[start : i+1])
			}
		}
	}

	return nil
}

func firstPresent(values map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := values[key]; ok {
			return value
		}
	}

	return nil
}

func intFromAny(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case json.Number:
		parsed, _ := typed.Int64()
		return int(parsed)
	case string:
		return mustAtoi(typed)
	default:
		return 0
	}
}

func stringFromAny(value any) string {
	switch typed := value.(type) {
	case string:
		return cleanSpaces(typed)
	case float64:
		return strconv.FormatInt(int64(typed), 10)
	case json.Number:
		return typed.String()
	case nil:
		return ""
	default:
		return cleanSpaces(fmt.Sprint(typed))
	}
}

func mustAtoi(value string) int {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		return 0
	}
	parsed, _ := strconv.Atoi(value)
	return parsed
}

func makeContestID(name string, ratedAt int64) string {
	slug := strings.ToLower(cleanText(name))
	slug = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "contest"
	}

	return fmt.Sprintf("%s-%d", slug, ratedAt)
}

func contestCategory(contestName string) string {
	lower := strings.ToLower(contestName)
	switch {
	case strings.Contains(lower, "starter"):
		return "starters"
	case strings.Contains(lower, "cook"):
		return "cook-off"
	case strings.Contains(lower, "lunchtime"):
		return "lunchtime"
	case strings.Contains(lower, "long"):
		return "long-challenge"
	case strings.Contains(lower, "snackdown"):
		return "snackdown"
	case strings.Contains(lower, "challenge"):
		return "challenge"
	default:
		return "other"
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}
