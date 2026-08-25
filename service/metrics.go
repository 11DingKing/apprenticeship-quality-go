package service

import (
	"context"
	"database/sql"
	"time"
)

type Metrics struct {
	Active, Completed, Terminated int
	Minutes                       int
	OpenSafety                    int
	GeneratedAt                   time.Time
}
type MetricsService struct{ DB *sql.DB }

func (s MetricsService) Snapshot(ctx context.Context) (Metrics, error) {
	m := Metrics{GeneratedAt: time.Now().UTC()}
	for name, target := range map[string]*int{"active": &m.Active, "completed": &m.Completed, "terminated": &m.Terminated} {
		if e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM placements WHERE status=?", name).Scan(target); e != nil {
			return m, e
		}
	}
	if e := s.DB.QueryRowContext(ctx, "SELECT coalesce(sum(minutes),0) FROM attendances WHERE verified=1").Scan(&m.Minutes); e != nil {
		return m, e
	}
	if e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM safety_events WHERE resolved_at IS NULL").Scan(&m.OpenSafety); e != nil {
		return m, e
	}
	return m, nil
}
