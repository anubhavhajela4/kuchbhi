package analysis

import "context"

type Summary struct {
	ConsistencyScore      int      `json:"consistencyScore"`
	StrongTopics          []string `json:"strongTopics"`
	WeakTopics            []string `json:"weakTopics"`
	RecommendedDifficulty string   `json:"recommendedDifficulty"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Recompute(ctx context.Context, userID string) (*Summary, error) {
	_ = ctx
	_ = userID

	return &Summary{
		ConsistencyScore:      0,
		StrongTopics:          []string{},
		WeakTopics:            []string{},
		RecommendedDifficulty: "pending",
	}, nil
}
