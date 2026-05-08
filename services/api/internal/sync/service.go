package sync

import (
	"context"
	"errors"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type LeetCodeClient interface {
	FetchProfile(ctx context.Context, handle string) (*leetcode.Profile, error)
}

type Service struct {
	profiles       *profiles.Repository
	repository     *Repository
	leetcodeClient LeetCodeClient
}

func NewService(profileRepository *profiles.Repository, repository *Repository, leetcodeClient LeetCodeClient) *Service {
	return &Service{
		profiles:       profileRepository,
		repository:     repository,
		leetcodeClient: leetcodeClient,
	}
}

func (s *Service) SyncLeetCodeProfile(ctx context.Context, userID string, email string) (*LeetCodeSyncResult, error) {
	if err := s.profiles.EnsureUser(ctx, userID, email); err != nil {
		return nil, err
	}

	profile, err := s.profiles.GetLeetCodeProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.profiles.MarkProfileSyncing(ctx, profile.ID); err != nil {
		return nil, err
	}

	data, err := s.leetcodeClient.FetchProfile(ctx, profile.Handle)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	return s.repository.StoreLeetCodeSync(ctx, *profile, data)
}
