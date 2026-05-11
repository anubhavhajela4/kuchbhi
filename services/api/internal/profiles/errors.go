package profiles

import "errors"

var (
	ErrLeetCodeProfileExists    = errors.New("leetcode profile already connected")
	ErrLeetCodeProfileMissing   = errors.New("leetcode profile is not connected")
	ErrCodeforcesProfileExists  = errors.New("codeforces profile already connected")
	ErrCodeforcesProfileMissing = errors.New("codeforces profile is not connected")
	ErrCodeChefProfileExists    = errors.New("codechef profile already connected")
	ErrCodeChefProfileMissing   = errors.New("codechef profile is not connected")
)
