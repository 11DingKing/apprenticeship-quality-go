package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
)

type CreditService struct{ DB *sql.DB }

func (s CreditService) Award(ctx context.Context, student, pid int64, credits int) error {
	var status string
	var pending, open int
	if e := s.DB.QueryRowContext(ctx, "SELECT status FROM placements WHERE id=?", pid).Scan(&status); e != nil {
		return e
	}
	_ = s.DB.QueryRowContext(ctx, "SELECT count(*) FROM evidence WHERE placement_id=? AND status=?", pid, domain.EvidenceSubmitted).Scan(&pending)
	_ = s.DB.QueryRowContext(ctx, "SELECT count(*) FROM safety_events WHERE placement_id=? AND resolved_at IS NULL", pid).Scan(&open)
	if status != string(domain.PlacementCompleted) || pending > 0 || open > 0 {
		return domain.ErrInvalidState
	}
	_, e := s.DB.ExecContext(ctx, "UPDATE students SET credits=credits+? WHERE id=?", credits, student)
	return e
}
