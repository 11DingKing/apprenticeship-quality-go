package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type TerminationService struct{ DB *sql.DB }

func (s TerminationService) Request(ctx context.Context, id int64, reason string) error {
	if reason == "" {
		return fmt.Errorf("reason required")
	}
	res, e := s.DB.ExecContext(ctx, "UPDATE placements SET status=?,end_date=?,version=version+1 WHERE id=? AND status IN (?,?)", domain.PlacementTerminated, time.Now().UTC().Format(time.RFC3339), id, domain.PlacementSigned, domain.PlacementTraining)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrInvalidState
	}
	return nil
}
func (s TerminationService) CanRestart(ctx context.Context, id int64) bool {
	var st string
	e := s.DB.QueryRowContext(ctx, "SELECT status FROM placements WHERE id=?", id).Scan(&st)
	return e == nil && st == string(domain.PlacementTerminated)
}
func (s TerminationService) Restart(ctx context.Context, id int64) error {
	if !s.CanRestart(ctx, id) {
		return domain.ErrInvalidState
	}
	_, e := s.DB.ExecContext(ctx, "UPDATE placements SET status=?,end_date=NULL,version=version+1 WHERE id=?", domain.PlacementTraining, id)
	return e
}
