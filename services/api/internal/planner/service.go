package planner

import "context"

type Plan struct {
	FocusTopic string     `json:"focusTopic"`
	Reason     string     `json:"reason"`
	Items      []PlanItem `json:"items"`
}

type PlanItem struct {
	Title      string `json:"title"`
	Platform   string `json:"platform"`
	Difficulty string `json:"difficulty"`
	Reason     string `json:"reason"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Today(ctx context.Context, userID string) (*Plan, error) {
	_ = ctx
	_ = userID

	return &Plan{
		FocusTopic: "pending",
		Reason:     "Connect and sync a profile to generate a plan.",
		Items:      []PlanItem{},
	}, nil
}
