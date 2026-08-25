package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

type transitionSnapshot struct {
	status  domain.PlacementStatus
	version int
}

func captureSnapshot(p domain.Placement) transitionSnapshot {
	return transitionSnapshot{status: p.Status, version: p.Version}
}

func TransitionTx(ctx context.Context, db *sql.DB, p repository.Placements, a repository.Audit, actor, id int64, from, to domain.PlacementStatus, version int, request string) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = p.TransitionTx(ctx, tx, id, from, to, version); e != nil {
		return e
	}
	if e = a.RecordTx(ctx, tx, domain.AuditEvent{ActorID: &actor, Action: "placement.transition", Entity: "placement", EntityID: id, Result: string(to), RequestID: request, CreatedAt: time.Now().UTC()}); e != nil {
		return e
	}
	return tx.Commit()
}
