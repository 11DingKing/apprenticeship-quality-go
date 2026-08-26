package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type SafetyService struct{ DB *sql.DB }

func (s SafetyService) Report(ctx context.Context, pid int64, severity, description string, confidential bool) (int64, error) {
	res, e := s.DB.ExecContext(ctx, "INSERT INTO safety_events(placement_id,severity,description,reported_at,confidential) VALUES(?,?,?,?,?)", pid, severity, description, time.Now().UTC().Format(time.RFC3339), confidential)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (s SafetyService) Resolve(ctx context.Context, id int64) error {
	_, e := s.DB.ExecContext(ctx, "UPDATE safety_events SET resolved_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
func (s SafetyService) Open(ctx context.Context, pid int64) (int, error) {
	var n int
	e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM safety_events WHERE placement_id=? AND resolved_at IS NULL", pid).Scan(&n)
	return n, e
}

var _ = domain.SafetyEvent{}
