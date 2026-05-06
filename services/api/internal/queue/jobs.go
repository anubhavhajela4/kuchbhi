package queue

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
