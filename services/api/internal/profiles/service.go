package profiles

import "context"

type ConnectedProfile struct {
	ID             string `json:"id"`
	UserID         string `json:"userId"`
	Platform       string `json:"platform"`
	Handle         string `json:"handle"`
	Status         string `json:"status"`
	DataConfidence string `json:"dataConfidence"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List(ctx context.Context, userID string) ([]ConnectedProfile, error) {
	_ = ctx
	_ = userID

	return []ConnectedProfile{}, nil
}
