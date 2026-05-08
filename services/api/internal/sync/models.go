package sync

import "github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"

type LeetCodeSyncResult struct {
	Profile                 profiles.ConnectedProfile `json:"profile"`
	TotalSolved             int                       `json:"totalSolved"`
	EasySolved              int                       `json:"easySolved"`
	MediumSolved            int                       `json:"mediumSolved"`
	HardSolved              int                       `json:"hardSolved"`
	TopicCount              int                       `json:"topicCount"`
	LanguageCount           int                       `json:"languageCount"`
	RecentSubmissionsStored int                       `json:"recentSubmissionsStored"`
}
