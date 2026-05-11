package sync

import (
	"context"
	"errors"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type LeetCodeClient interface {
	FetchProfile(ctx context.Context, handle string) (*leetcode.Profile, error)
}

type CodeforcesClient interface {
	FetchProfile(ctx context.Context, handle string) (*codeforces.Profile, error)
}

type Service struct {
	profiles       *profiles.Repository
	repository     *Repository
	leetcodeClient LeetCodeClient
	codeforces     CodeforcesClient
}

func NewService(profileRepository *profiles.Repository, repository *Repository, leetcodeClient LeetCodeClient, codeforcesClient CodeforcesClient) *Service {
	return &Service{
		profiles:       profileRepository,
		repository:     repository,
		leetcodeClient: leetcodeClient,
		codeforces:     codeforcesClient,
	}
}

func (s *Service) SyncLeetCodeProfile(ctx context.Context, userID string) (*LeetCodeSyncResult, error) {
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

func (s *Service) SyncCodeforcesProfile(ctx context.Context, userID string) (*CodeforcesSyncResult, error) {
	profile, err := s.profiles.GetCodeforcesProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.profiles.MarkProfileSyncing(ctx, profile.ID); err != nil {
		return nil, err
	}

	data, err := s.codeforces.FetchProfile(ctx, profile.Handle)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	return s.repository.StoreCodeforcesSync(ctx, *profile, data)
}
