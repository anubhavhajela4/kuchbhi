package sync

import "context"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) EnqueueProfileSync(ctx context.Context, connectedProfileID string) error {
	_ = ctx
	_ = connectedProfileID

	return nil
}
