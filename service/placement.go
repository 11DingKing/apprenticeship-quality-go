package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

type PlacementService struct {
	DB         *sql.DB
	Positions  repository.Positions
	Placements repository.Placements
	Audit      repository.Audit
}

func (s PlacementService) Create(ctx context.Context, actor int64, student, position int64, agreement, request string) (int64, error) {
	var id int64
	e := func() error {
		tx, e := s.DB.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		if e = s.Positions.ReserveTx(ctx, tx, position); e != nil {
			_ = tx.Rollback()
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
		tx, e = s.DB.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		id, e = s.Placements.CreateTx(ctx, tx, domain.Placement{StudentID: student, PositionID: position, Status: domain.PlacementDraft, StartDate: time.Now().UTC(), AgreementRef: agreement})
		if e != nil {
			return e
		}
		if e = s.Audit.RecordTx(ctx, tx, domain.AuditEvent{ActorID: &actor, Action: "placement.create", Entity: "placement", EntityID: id, Result: "ok", RequestID: request, CreatedAt: time.Now().UTC()}); e != nil {
			return fmt.Errorf("audit: %w", e)
		}
		return tx.Commit()
	}
	return id, e()
}
func (s PlacementService) Transition(ctx context.Context, actor, id int64, to domain.PlacementStatus, request string) error {
	p, e := s.Placements.Get(ctx, id)
	if e != nil {
		return e
	}
	if !domain.CanPlacementTransition(p.Status, to) {
		return domain.ErrInvalidState
	}
	return TransitionTx(ctx, s.DB, s.Placements, s.Audit, actor, id, p.Status, to, p.Version, request)
}
