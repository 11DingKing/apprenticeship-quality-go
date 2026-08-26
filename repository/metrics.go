package repository

import (
	"context"
	"database/sql"
)

type MetricsRecord struct{ Active, Completed, Terminated, Minutes, OpenSafety int }

func Snapshot(ctx context.Context, db *sql.DB) (MetricsRecord, error) {
	var m MetricsRecord
	queries := []struct {
		s string
		p *int
	}{{"SELECT count(*) FROM placements WHERE status='active'", &m.Active}, {"SELECT count(*) FROM placements WHERE status='completed'", &m.Completed}, {"SELECT count(*) FROM placements WHERE status='terminated'", &m.Terminated}, {"SELECT coalesce(sum(minutes),0) FROM attendances WHERE verified=1", &m.Minutes}, {"SELECT count(*) FROM safety_events WHERE resolved_at IS NULL", &m.OpenSafety}}
	for _, q := range queries {
		if e := db.QueryRowContext(ctx, q.s).Scan(q.p); e != nil {
			return m, e
		}
	}
	return m, nil
}
