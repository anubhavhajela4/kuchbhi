package admin

import (
	"context"
	"errors"
)

var ErrTableNotFound = errors.New("admin table not found")

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListTables(ctx context.Context) ([]Table, error) {
	return s.repository.ListTables(ctx)
}

func (s *Service) ReadTable(ctx context.Context, table string, limit int, offset int) (*TableRows, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	if offset < 0 {
		offset = 0
	}

	return s.repository.ReadTable(ctx, table, limit, offset)
}
