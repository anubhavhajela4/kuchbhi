package profiles

import "errors"

var (
	ErrLeetCodeProfileExists  = errors.New("leetcode profile already connected")
	ErrLeetCodeProfileMissing = errors.New("leetcode profile is not connected")
)
