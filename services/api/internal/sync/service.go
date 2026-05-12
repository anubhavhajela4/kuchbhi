package sync

import (
	"context"
	"errors"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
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

type CodeChefClient interface {
	FetchProfile(ctx context.Context, handle string) (*codechef.Profile, error)
}

type Service struct {
	profiles       *profiles.Repository
	repository     *Repository
	leetcodeClient LeetCodeClient
	codeforces     CodeforcesClient
	codechef       CodeChefClient
}

func NewService(profileRepository *profiles.Repository, repository *Repository, leetcodeClient LeetCodeClient, codeforcesClient CodeforcesClient, codechefClient CodeChefClient) *Service {
	return &Service{
		profiles:       profileRepository,
		repository:     repository,
		leetcodeClient: leetcodeClient,
		codeforces:     codeforcesClient,
		codechef:       codechefClient,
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

	result, err := s.repository.StoreLeetCodeSync(ctx, *profile, data)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	return result, nil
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

	result, err := s.repository.StoreCodeforcesSync(ctx, *profile, data)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	return result, nil
}

func (s *Service) SyncCodeChefProfile(ctx context.Context, userID string) (*CodeChefSyncResult, error) {
	profile, err := s.profiles.GetCodeChefProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.profiles.MarkProfileSyncing(ctx, profile.ID); err != nil {
		return nil, err
	}

	data, err := s.codechef.FetchProfile(ctx, profile.Handle)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	result, err := s.repository.StoreCodeChefSync(ctx, *profile, data)
	if err != nil {
		markErr := s.profiles.MarkProfileFailed(ctx, profile.ID, err.Error())
		if markErr != nil {
			return nil, errors.Join(err, markErr)
		}

		return nil, err
	}

	return result, nil
}
