package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Appeal struct {
	ID          int64
	PlacementID int64
	FiledBy     int64
	Reason      string
	Status      string
	CreatedAt   time.Time
}
type AppealService struct{ DB *sql.DB }

func (s AppealService) File(ctx context.Context, pid, by int64, reason string) (int64, error) {
	if pid <= 0 || by <= 0 || reason == "" {
		return 0, fmt.Errorf("appeal fields required")
	}
	res, e := s.DB.ExecContext(ctx, "INSERT INTO audit_events(actor_id,action,entity,entity_id,result,request_id,created_at) VALUES(?,?,?,?,?,?,?)", by, "appeal.file", "placement", pid, reason, "", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (s AppealService) Resolve(ctx context.Context, id int64, accepted bool) error {
	result := "rejected"
	if accepted {
		result = "accepted"
	}
	_, e := s.DB.ExecContext(ctx, "UPDATE audit_events SET result=? WHERE id=? AND action='appeal.file'", result, id)
	return e
}
func (s AppealService) List(ctx context.Context, pid int64) ([]Appeal, error) {
	rows, e := s.DB.QueryContext(ctx, "SELECT id,entity_id,actor_id,result,created_at FROM audit_events WHERE action='appeal.file' AND entity_id=? ORDER BY id DESC", pid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Appeal{}
	for rows.Next() {
		var a Appeal
		var t string
		if e := rows.Scan(&a.ID, &a.PlacementID, &a.FiledBy, &a.Status, &t); e != nil {
			return nil, e
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, a)
	}
	return out, rows.Err()
}
