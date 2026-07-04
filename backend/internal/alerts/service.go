package alerts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var allowedStatuses = map[string]struct{}{
	"open":           {},
	"investigating":  {},
	"closed":         {},
	"false_positive": {},
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter Filter) ([]Alert, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Alert, error) {
	alert, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("get alert: %w", err)
	}
	return alert, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id int64, status string) (*Alert, error) {
	if _, ok := allowedStatuses[status]; !ok {
		return nil, fmt.Errorf("unsupported status %q", status)
	}
	alert, err := s.repo.UpdateStatus(ctx, id, status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("update alert status: %w", err)
	}
	return alert, nil
}
