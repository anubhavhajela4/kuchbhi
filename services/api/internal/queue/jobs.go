package queue

import "time"

const (
	JobProfileSyncCodeforces = "profile.sync.codeforces"
	JobProfileSyncLeetCode   = "profile.sync.leetcode"
	JobProfileSyncCodeChef   = "profile.sync.codechef"
	JobAnalysisRecompute     = "analysis.recompute"
	JobPlanGenerateDaily     = "plan.generate_daily"
	JobProblemBankRefresh    = "problem_bank.refresh"
)

type ProfileSyncPayload struct {
	UserID             string `json:"userId"`
	ConnectedProfileID string `json:"connectedProfileId"`
	Platform           string `json:"platform"`
	Handle             string `json:"handle"`
}

type SyncJob struct {
	ID                 string     `json:"id"`
	ConnectedProfileID string     `json:"connectedProfileId"`
	UserID             string     `json:"userId"`
	Platform           string     `json:"platform"`
	Handle             string     `json:"handle"`
	Status             string     `json:"status"`
	StartedAt          *time.Time `json:"startedAt,omitempty"`
	FinishedAt         *time.Time `json:"finishedAt,omitempty"`
	Error              *string    `json:"error,omitempty"`
	CreatedAt          time.Time  `json:"createdAt"`
}

type EnqueueSyncResponse struct {
	JobID              string `json:"jobId"`
	ConnectedProfileID string `json:"connectedProfileId"`
	Platform           string `json:"platform"`
	Status             string `json:"status"`
	Message            string `json:"message"`
}
