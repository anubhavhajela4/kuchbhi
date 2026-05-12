package auth

import "strings"

func normalizeUsername(username, email string) string {
	username = strings.TrimSpace(username)
	if username != "" {
		return username
	}

	return usernameFromEmail(email)
}

func usernameFromEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return "user"
	}

	parts := strings.SplitN(email, "@", 2)
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		return "user"
	}

	return strings.TrimSpace(parts[0])
}