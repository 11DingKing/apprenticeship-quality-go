package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
)

type QueryService struct {
	DB         *sql.DB
	Placements repository.Placements
}

func (q QueryService) ByStatus(ctx context.Context, status string, limit int) ([]domain.Placement, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if status == "" {
		return nil, fmt.Errorf("status required")
	}
	return q.Placements.List(ctx, status, limit)
}
func (q QueryService) Count(ctx context.Context, status string) (int, error) {
	return repository.CountByStatus(ctx, q.DB, status)
}
func (q QueryService) Exists(ctx context.Context, id int64) bool {
	_, e := q.Placements.Get(ctx, id)
	return e == nil
}
