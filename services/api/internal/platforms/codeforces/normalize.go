package codeforces

import (
	"fmt"
	"strings"
)

func problemExternalID(contestID int, index string) string {
	return fmt.Sprintf("%d:%s", contestID, strings.TrimSpace(index))
}

func problemURL(contestID int, index string) string {
	if contestID <= 0 || strings.TrimSpace(index) == "" {
		return ""
	}

	return fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", contestID, strings.TrimSpace(index))
}

func composeDisplayName(firstName string, lastName string, handle string) string {
	fullName := strings.TrimSpace(strings.TrimSpace(firstName) + " " + strings.TrimSpace(lastName))
	if fullName != "" {
		return fullName
	}

	return handle
}
