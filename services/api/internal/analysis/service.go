package analysis

import "context"

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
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

func (s *Service) GetCodeforcesTags(ctx context.Context, userID string, limit int) (*CodeforcesTagsResponse, error) {
	totalSolved, tags, err := s.repository.CodeforcesTagDistribution(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	return &CodeforcesTagsResponse{
		Platform:         "codeforces",
		TotalSolved:      totalSolved,
		DistinctTagCount: len(tags),
		TagDistribution:  tags,
	}, nil
}

func (s *Service) ListCodeforcesSolvedProblems(ctx context.Context, userID string, filters SolvedProblemFilters) (*CodeforcesSolvedProblemsResponse, error) {
	total, items, err := s.repository.CodeforcesSolvedProblems(ctx, userID, filters)
	if err != nil {
		return nil, err
	}

	return &CodeforcesSolvedProblemsResponse{
		Platform: "codeforces",
		Total:    total,
		Items:    items,
	}, nil
}

func (s *Service) GetCodeforcesSummary(ctx context.Context, userID string) (*CodeforcesSummaryResponse, error) {
	return s.repository.CodeforcesSummary(ctx, userID)
}
