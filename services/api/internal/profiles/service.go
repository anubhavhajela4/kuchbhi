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

func (s *Service) GetLeetCodeProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
	return s.repository.GetLeetCodeProfile(ctx, userID)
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

func (s *Service) GetCodeforcesProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
	return s.repository.GetCodeforcesProfile(ctx, userID)
}

func (s *Service) CreateCodeforcesProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codeforces handle is required")
	}

	return s.repository.CreateCodeforcesProfile(ctx, userID, handle)
}

func (s *Service) UpdateCodeforcesProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codeforces handle is required")
	}

	return s.repository.UpdateCodeforcesProfile(ctx, userID, handle)
}

func (s *Service) DeleteCodeforcesProfile(ctx context.Context, userID string) error {
	return s.repository.DeleteCodeforcesProfile(ctx, userID)
}

func (s *Service) GetCodeChefProfile(ctx context.Context, userID string) (*ConnectedProfile, error) {
	return s.repository.GetCodeChefProfile(ctx, userID)
}

func (s *Service) CreateCodeChefProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codechef handle is required")
	}

	return s.repository.CreateCodeChefProfile(ctx, userID, handle)
}

func (s *Service) UpdateCodeChefProfile(ctx context.Context, userID string, handle string) (*ConnectedProfile, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("codechef handle is required")
	}

	return s.repository.UpdateCodeChefProfile(ctx, userID, handle)
}

func (s *Service) DeleteCodeChefProfile(ctx context.Context, userID string) error {
	return s.repository.DeleteCodeChefProfile(ctx, userID)
}
