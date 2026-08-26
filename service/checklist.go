package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type ChecklistItem struct {
	ID          int64
	PlacementID int64
	Name        string
	Required    bool
	Done        bool
	CompletedAt *time.Time
}
type ChecklistService struct{ DB *sql.DB }

func (s ChecklistService) Add(ctx context.Context, pid int64, name string, required bool) (int64, error) {
	if pid <= 0 || name == "" {
		return 0, fmt.Errorf("checklist fields required")
	}
	res, e := s.DB.ExecContext(ctx, "INSERT INTO trainings(placement_id,title,passed) VALUES(?,?,?)", pid, name, false)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (s ChecklistService) Complete(ctx context.Context, id int64) error {
	_, e := s.DB.ExecContext(ctx, "UPDATE trainings SET passed=1,completed_at=? WHERE id=? AND passed=0", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
func (s ChecklistService) Ready(ctx context.Context, pid int64) (bool, error) {
	var n int
	e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM trainings WHERE placement_id=? AND passed=0", pid).Scan(&n)
	return n == 0, e
}
func (s ChecklistService) Names(ctx context.Context, pid int64) ([]string, error) {
	rows, e := s.DB.QueryContext(ctx, "SELECT title FROM trainings WHERE placement_id=? ORDER BY id", pid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var n string
		if e := rows.Scan(&n); e != nil {
			return nil, e
		}
		names = append(names, n)
	}
	return names, rows.Err()
}
