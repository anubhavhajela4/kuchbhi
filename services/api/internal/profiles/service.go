package profiles

import (
	"context"
	"fmt"
	"strings"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]ConnectedProfile, error) {
	return s.repository.ListConnectedProfilesByUser(ctx, userID)
}

func (s *Service) Upsert(ctx context.Context, userID string, platform string, handle string) (*ConnectedProfile, error) {
	platform = strings.TrimSpace(platform)
	handle = strings.TrimSpace(handle)
	if platform == "" || handle == "" {
		return nil, fmt.Errorf("platform and handle are required")
	}

	return s.repository.UpsertConnectedProfile(ctx, userID, platform, handle)
}

func (s *Service) CreateLeetCodeProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("leetcode handle is required")
	}

	return s.repository.CreateLeetCodeProfile(ctx, userID, handle)
}

func (s *Service) UpdateLeetCodeProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("leetcode handle is required")
	}

	return s.repository.UpdateLeetCodeProfile(ctx, userID, handle)
}

func (s *Service) DeleteLeetCodeProfile(ctx context.Context, userID string) error {
	return s.repository.DeleteLeetCodeProfile(ctx, userID)
}
