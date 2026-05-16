package analysis

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func decodeCoachJSON(content string) (AICoachResponse, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			content = content[start : end+1]
		}
	}

	var coach AICoachResponse
	if err := json.Unmarshal([]byte(content), &coach); err != nil {
		if flexibleCoach, flexibleErr := decodeFlexibleCoachJSON(content); flexibleErr == nil && hasDecodedCoachContent(flexibleCoach) {
			return flexibleCoach, nil
		}
		repaired := escapeJSONControlCharsInStrings(content)
		if repairErr := json.Unmarshal([]byte(repaired), &coach); repairErr == nil {
			return coach, nil
		}
		if flexibleCoach, flexibleErr := decodeFlexibleCoachJSON(repaired); flexibleErr == nil && hasDecodedCoachContent(flexibleCoach) {
			return flexibleCoach, nil
		}
		return AICoachResponse{}, fmt.Errorf("decode ai coach json: %w", err)
	}

	return coach, nil
}

func decodeFlexibleCoachJSON(content string) (AICoachResponse, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		return AICoachResponse{}, err
	}

	var coach AICoachResponse
	coach.Insights = decodeFlexibleInsights(fields["insights"])
	coach.ProfileNarrative = decodeFlexibleProfileNarrative(fields["profileNarrative"])
	coach.FlexCard = decodeFlexibleFlexCard(fields["flexCard"])
	coach.Recommendations = decodeFlexibleRecommendations(fields["recommendations"])
	return coach, nil
}

func decodeFlexibleInsights(raw json.RawMessage) []AIInsight {
	if len(raw) == 0 {
		return []AIInsight{}
	}

	var objectItems []map[string]interface{}
	if err := json.Unmarshal(raw, &objectItems); err == nil {
		insights := make([]AIInsight, 0, len(objectItems))
		for _, item := range objectItems {
			if insight, ok := flexibleInsightFromMap(item); ok {
				insights = append(insights, insight)
			}
		}
		return insights
	}

	var stringItems []string
	if err := json.Unmarshal(raw, &stringItems); err == nil {
		insights := make([]AIInsight, 0, len(stringItems))
		for _, item := range stringItems {
			if insight, ok := flexibleInsightFromText(item); ok {
				insights = append(insights, insight)
			}
		}
		return insights
	}

	var objectItem map[string]interface{}
	if err := json.Unmarshal(raw, &objectItem); err == nil {
		if insight, ok := flexibleInsightFromMap(objectItem); ok {
			return []AIInsight{insight}
		}
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if insight, ok := flexibleInsightFromText(text); ok {
			return []AIInsight{insight}
		}
	}

	return []AIInsight{}
}

func flexibleInsightFromMap(item map[string]interface{}) (AIInsight, bool) {
	title := firstFlexibleString(item, "title", "label", "name", "topic")
	insight := firstFlexibleString(item, "insight", "detail", "summary", "diagnosis", "message", "text", "reason")
	evidence := firstFlexibleString(item, "evidence", "basis", "grounding", "metric", "metrics")

	if insight == "" {
		key, value := firstFlexibleStringEntry(item)
		insight = value
		if title == "" {
			title = humanizeJSONKey(key)
		}
	}
	if title == "" {
		title = titleFromText(insight, "AI insight")
	}
	if evidence == "" {
		evidence = evidenceFromText(insight)
	}
	if insight == "" {
		return AIInsight{}, false
	}

	return AIInsight{
		Title:      title,
		Insight:    insight,
		Evidence:   evidence,
		Confidence: firstFlexibleInt(item, 70, "confidence", "score"),
	}, true
}

func flexibleInsightFromText(text string) (AIInsight, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return AIInsight{}, false
	}

	return AIInsight{
		Title:      titleFromText(text, "AI insight"),
		Insight:    text,
		Evidence:   evidenceFromText(text),
		Confidence: 70,
	}, true
}

func decodeFlexibleProfileNarrative(raw json.RawMessage) ProfileNarrative {
	narrative := ProfileNarrative{
		Strengths:        []ProfileNarrativeItem{},
		Weaknesses:       []ProfileNarrativeItem{},
		BehaviorPatterns: []ProfileNarrativeItem{},
	}
	if len(raw) == 0 {
		return narrative
	}

	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return narrative
	}

	narrative.Strengths = decodeFlexibleNarrativeItems(fields["strengths"], "Strength signal")
	narrative.Weaknesses = decodeFlexibleNarrativeItems(fields["weaknesses"], "Risk signal")
	narrative.BehaviorPatterns = decodeFlexibleNarrativeItems(firstRawMessage(fields, "behaviorPatterns", "behaviourPatterns", "behaviors", "patterns"), "Behavior signal")
	return narrative
}

func decodeFlexibleNarrativeItems(raw json.RawMessage, fallbackTitle string) []ProfileNarrativeItem {
	if len(raw) == 0 {
		return []ProfileNarrativeItem{}
	}

	var objectItems []map[string]interface{}
	if err := json.Unmarshal(raw, &objectItems); err == nil {
		items := make([]ProfileNarrativeItem, 0, len(objectItems))
		for _, item := range objectItems {
			if narrativeItem, ok := flexibleNarrativeItemFromMap(item, fallbackTitle); ok {
				items = append(items, narrativeItem)
			}
		}
		return items
	}

	var stringItems []string
	if err := json.Unmarshal(raw, &stringItems); err == nil {
		items := make([]ProfileNarrativeItem, 0, len(stringItems))
		for _, item := range stringItems {
			if narrativeItem, ok := flexibleNarrativeItemFromText(item, fallbackTitle); ok {
				items = append(items, narrativeItem)
			}
		}
		return items
	}

	var objectItem map[string]interface{}
	if err := json.Unmarshal(raw, &objectItem); err == nil {
		items := []ProfileNarrativeItem{}
		for _, key := range sortedMapKeys(objectItem) {
			value, ok := flexibleStringValue(objectItem[key])
			if !ok || value == "" {
				continue
			}
			items = append(items, ProfileNarrativeItem{
				Title:      humanizeJSONKey(key),
				Detail:     value,
				Evidence:   evidenceFromText(value),
				Confidence: 70,
			})
		}
		return items
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if item, ok := flexibleNarrativeItemFromText(text, fallbackTitle); ok {
			return []ProfileNarrativeItem{item}
		}
	}

	return []ProfileNarrativeItem{}
}

func flexibleNarrativeItemFromMap(item map[string]interface{}, fallbackTitle string) (ProfileNarrativeItem, bool) {
	title := firstFlexibleString(item, "title", "label", "name", "topic")
	detail := firstFlexibleString(item, "detail", "insight", "summary", "text", "reason", "message")
	evidence := firstFlexibleString(item, "evidence", "basis", "grounding", "metric", "metrics")

	if detail == "" {
		key, value := firstFlexibleStringEntry(item)
		detail = value
		if title == "" {
			title = humanizeJSONKey(key)
		}
	}
	if title == "" {
		title = titleFromText(detail, fallbackTitle)
	}
	if evidence == "" {
		evidence = evidenceFromText(detail)
	}
	if detail == "" {
		return ProfileNarrativeItem{}, false
	}

	return ProfileNarrativeItem{
		Title:      title,
		Detail:     detail,
		Evidence:   evidence,
		Confidence: firstFlexibleInt(item, 70, "confidence", "score"),
	}, true
}

func flexibleNarrativeItemFromText(text string, fallbackTitle string) (ProfileNarrativeItem, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return ProfileNarrativeItem{}, false
	}

	return ProfileNarrativeItem{
		Title:      titleFromText(text, fallbackTitle),
		Detail:     text,
		Evidence:   evidenceFromText(text),
		Confidence: 70,
	}, true
}

func decodeFlexibleFlexCard(raw json.RawMessage) FlexCard {
	if len(raw) == 0 {
		return FlexCard{}
	}

	var card FlexCard
	if err := json.Unmarshal(raw, &card); err == nil && hasFlexCardCopy(card) {
		return card
	}

	fields := map[string]interface{}{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return FlexCard{}
	}

	return FlexCard{
		Title:   firstFlexibleString(fields, "title", "persona", "nickname", "archetype"),
		Trait:   firstFlexibleString(fields, "trait", "characteristic", "style", "identity"),
		Tagline: firstFlexibleString(fields, "tagline", "line", "summary", "description"),
	}
}

func decodeFlexibleRecommendations(raw json.RawMessage) []AnalysisRecommendation {
	if len(raw) == 0 {
		return []AnalysisRecommendation{}
	}

	var objectItems []map[string]interface{}
	if err := json.Unmarshal(raw, &objectItems); err == nil {
		recommendations := make([]AnalysisRecommendation, 0, len(objectItems))
		for index, item := range objectItems {
			if recommendation, ok := flexibleRecommendationFromMap(item, index); ok {
				recommendations = append(recommendations, recommendation)
			}
		}
		return recommendations
	}

	var stringItems []string
	if err := json.Unmarshal(raw, &stringItems); err == nil {
		recommendations := make([]AnalysisRecommendation, 0, len(stringItems))
		for index, item := range stringItems {
			if recommendation, ok := flexibleRecommendationFromText(item, index); ok {
				recommendations = append(recommendations, recommendation)
			}
		}
		return recommendations
	}

	var objectItem map[string]interface{}
	if err := json.Unmarshal(raw, &objectItem); err == nil {
		if recommendation, ok := flexibleRecommendationFromMap(objectItem, 0); ok {
			return []AnalysisRecommendation{recommendation}
		}
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if recommendation, ok := flexibleRecommendationFromText(text, 0); ok {
			return []AnalysisRecommendation{recommendation}
		}
	}

	return []AnalysisRecommendation{}
}

func flexibleRecommendationFromMap(item map[string]interface{}, index int) (AnalysisRecommendation, bool) {
	title := firstFlexibleString(item, "title", "label", "name")
	reason := firstFlexibleString(item, "reason", "detail", "summary", "text", "recommendation", "action")
	actions := decodeFlexibleActions(item["actions"])
	if len(actions) == 0 {
		action := firstFlexibleString(item, "action", "nextStep", "next_step")
		if action != "" {
			actions = []string{action}
		}
	}
	if reason == "" {
		key, value := firstFlexibleStringEntry(item)
		reason = value
		if title == "" {
			title = humanizeJSONKey(key)
		}
	}
	if title == "" {
		title = titleFromText(reason, "AI recommendation")
	}
	if len(actions) == 0 && reason != "" {
		actions = []string{reason}
	}
	if reason == "" {
		return AnalysisRecommendation{}, false
	}

	return AnalysisRecommendation{
		ID:         firstFlexibleString(item, "id"),
		Priority:   firstFlexibleString(item, "priority"),
		Title:      title,
		Reason:     reason,
		Actions:    actions,
		Confidence: firstFlexibleInt(item, 70, "confidence", "score"),
	}, true
}

func flexibleRecommendationFromText(text string, index int) (AnalysisRecommendation, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return AnalysisRecommendation{}, false
	}

	return AnalysisRecommendation{
		ID:         fmt.Sprintf("ai-coach-%d", index+1),
		Priority:   "medium",
		Title:      titleFromText(text, "AI recommendation"),
		Reason:     text,
		Actions:    []string{text},
		Confidence: 70,
	}, true
}

func decodeFlexibleActions(raw interface{}) []string {
	switch value := raw.(type) {
	case []interface{}:
		actions := make([]string, 0, len(value))
		for _, item := range value {
			if text, ok := flexibleStringValue(item); ok && text != "" {
				actions = append(actions, text)
			}
		}
		return actions
	case []string:
		return value
	case string:
		if strings.TrimSpace(value) == "" {
			return []string{}
		}
		return []string{value}
	default:
		return []string{}
	}
}

func firstRawMessage(fields map[string]json.RawMessage, keys ...string) json.RawMessage {
	for _, key := range keys {
		if raw, ok := fields[key]; ok {
			return raw
		}
	}
	return nil
}

func firstFlexibleString(values map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if text, ok := flexibleStringValue(values[key]); ok && text != "" {
			return text
		}
	}
	return ""
}

func firstFlexibleStringEntry(values map[string]interface{}) (string, string) {
	for _, key := range sortedMapKeys(values) {
		if text, ok := flexibleStringValue(values[key]); ok && text != "" {
			return key, text
		}
	}
	return "", ""
}

func flexibleStringValue(value interface{}) (string, bool) {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed), true
	case float64:
		return strings.TrimSpace(fmt.Sprintf("%.0f", typed)), true
	case bool:
		return fmt.Sprintf("%t", typed), true
	default:
		return "", false
	}
}

func firstFlexibleInt(values map[string]interface{}, fallback int, keys ...string) int {
	for _, key := range keys {
		switch value := values[key].(type) {
		case float64:
			return int(value)
		case int:
			return value
		case string:
			var parsed int
			if _, err := fmt.Sscanf(strings.TrimSpace(value), "%d", &parsed); err == nil {
				return parsed
			}
		}
	}
	return fallback
}

func sortedMapKeys(values map[string]interface{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func humanizeJSONKey(value string) string {
	value = strings.ReplaceAll(value, "_", " ")
	value = strings.ReplaceAll(value, "-", " ")
	var builder strings.Builder
	for index, char := range value {
		if index > 0 && char >= 'A' && char <= 'Z' {
			builder.WriteRune(' ')
		}
		builder.WriteRune(char)
	}
	words := strings.Fields(strings.ToLower(builder.String()))
	if len(words) == 0 {
		return "AI signal"
	}
	return strings.Join(titleWords(words), " ")
}

func titleFromText(text string, fallback string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	for _, separator := range []string{".", ":", ";", ","} {
		if index := strings.Index(text, separator); index > 0 {
			text = text[:index]
			break
		}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return fallback
	}
	if len(words) > 5 {
		words = words[:5]
	}
	return strings.Join(words, " ")
}

func evidenceFromText(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return "AI output did not include a separate evidence sentence."
	}
	return text
}

func hasDecodedCoachContent(coach AICoachResponse) bool {
	return len(coach.Insights) > 0 || hasProfileNarrative(coach.ProfileNarrative) || hasFlexCardCopy(coach.FlexCard) || len(coach.Recommendations) > 0
}

func escapeJSONControlCharsInStrings(content string) string {
	var builder strings.Builder
	builder.Grow(len(content))

	inString := false
	escaped := false
	for _, char := range content {
		if !inString {
			builder.WriteRune(char)
			if char == '"' {
				inString = true
			}
			continue
		}

		if escaped {
			builder.WriteRune(char)
			escaped = false
			continue
		}

		switch char {
		case '\\':
			builder.WriteRune(char)
			escaped = true
		case '"':
			builder.WriteRune(char)
			inString = false
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if char < 0x20 {
				builder.WriteString(fmt.Sprintf(`\u%04x`, char))
			} else {
				builder.WriteRune(char)
			}
		}
	}

	return builder.String()
}
