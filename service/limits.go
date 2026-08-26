package service

import (
	"context"
	"database/sql"
	"fmt"
)

type LimitService struct{ DB *sql.DB }

func (s LimitService) Check(ctx context.Context, pid int64, max int) error {
	var n int
	if e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM evidence WHERE placement_id=?", pid).Scan(&n); e != nil {
		return e
	}
	if n >= max {
		return fmt.Errorf("evidence limit reached")
	}
	return nil
}
func (s LimitService) Count(ctx context.Context, pid int64) (int, error) {
	var n int
	e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM evidence WHERE placement_id=?", pid).Scan(&n)
	return n, e
}
