package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type SafetyRepo struct{ DB *sql.DB }

func (r SafetyRepo) Add(ctx context.Context, e domain.SafetyEvent) (int64, error) {
	res, x := r.DB.ExecContext(ctx, "INSERT INTO safety_events(placement_id,severity,description,reported_at,confidential) VALUES(?,?,?,?,?)", e.PlacementID, e.Severity, e.Description, e.ReportedAt.Format(time.RFC3339), e.Confidential)
	if x != nil {
		return 0, x
	}
	return res.LastInsertId()
}
func (r SafetyRepo) Resolve(ctx context.Context, id int64) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE safety_events SET resolved_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
func (r SafetyRepo) CountOpen(ctx context.Context, pid int64) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM safety_events WHERE placement_id=? AND resolved_at IS NULL", pid).Scan(&n)
	return n, e
}
