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

func (s *Service) CreateLeetCodeProfile(ctx context.Context, userID string, email string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("leetcode handle is required")
	}

	if err := s.repository.EnsureUser(ctx, userID, email); err != nil {
		return nil, err
	}

	return s.repository.CreateLeetCodeProfile(ctx, userID, handle)
}

func (s *Service) UpdateLeetCodeProfile(ctx context.Context, userID string, email string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("leetcode handle is required")
	}

	if err := s.repository.EnsureUser(ctx, userID, email); err != nil {
		return nil, err
	}

	return s.repository.UpdateLeetCodeProfile(ctx, userID, handle)
}

func (s *Service) DeleteLeetCodeProfile(ctx context.Context, userID string, email string) error {
	if err := s.repository.EnsureUser(ctx, userID, email); err != nil {
		return err
	}

	return s.repository.DeleteLeetCodeProfile(ctx, userID)
}
