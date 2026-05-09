package profiles

import (
	"context"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db/generated"
)

type Service struct {
	db *generated.Queries
}

func NewService(db *generated.Queries) *Service {
	return &Service{db: db}
}

func (s *Service) List(ctx context.Context, userID string) ([]generated.ConnectedProfile, error) {
	return s.db.ListConnectedProfilesByUser(ctx, userID)
}

func (s *Service) Upsert(ctx context.Context, userID, platform, handle string) (generated.ConnectedProfile, error) {
	return s.db.UpsertConnectedProfile(ctx, generated.UpsertConnectedProfileParams{
		UserID:   userID,
		Platform: platform,
		Handle:   handle,
	})
}
