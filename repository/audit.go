package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Audit struct{ DB *sql.DB }

func (r Audit) Record(ctx context.Context, a domain.AuditEvent) error {
	_, e := r.DB.ExecContext(ctx, "INSERT INTO audit_events(actor_id,action,entity,entity_id,result,request_id,created_at) VALUES(?,?,?,?,?,?,?)", a.ActorID, a.Action, a.Entity, a.EntityID, a.Result, a.RequestID, a.CreatedAt.Format(time.RFC3339))
	return e
}
func (r Audit) RecordTx(ctx context.Context, tx *sql.Tx, a domain.AuditEvent) error {
	_, e := tx.ExecContext(ctx, "INSERT INTO audit_events(actor_id,action,entity,entity_id,result,request_id,created_at) VALUES(?,?,?,?,?,?,?)", a.ActorID, a.Action, a.Entity, a.EntityID, a.Result, a.RequestID, a.CreatedAt.Format(time.RFC3339))
	return e
}
func (r Audit) Recent(ctx context.Context, limit int) ([]domain.AuditEvent, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,actor_id,action,entity,entity_id,result,request_id,created_at FROM audit_events ORDER BY id DESC LIMIT ?", limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.AuditEvent{}
	for rows.Next() {
		var a domain.AuditEvent
		var actor sql.NullInt64
		var t string
		if e := rows.Scan(&a.ID, &actor, &a.Action, &a.Entity, &a.EntityID, &a.Result, &a.RequestID, &t); e != nil {
			return nil, e
		}
		if actor.Valid {
			a.ActorID = &actor.Int64
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, a)
	}
	return out, rows.Err()
}
