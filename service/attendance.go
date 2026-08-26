package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type AttendanceService struct{ DB *sql.DB }

func (s AttendanceService) Record(ctx context.Context, pid int64, d time.Time, location string, minutes int) error {
	_, e := s.DB.ExecContext(ctx, "INSERT INTO attendances(placement_id,work_date,location,minutes) VALUES(?,?,?,?)", pid, d.Format("2006-01-02"), location, minutes)
	return e
}
func (s AttendanceService) Verify(ctx context.Context, id int64) error {
	_, e := s.DB.ExecContext(ctx, "UPDATE attendances SET verified=1 WHERE id=?", id)
	return e
}
func (s AttendanceService) Summary(ctx context.Context, pid int64) (int, error) {
	var n int
	e := s.DB.QueryRowContext(ctx, "SELECT coalesce(sum(minutes),0) FROM attendances WHERE placement_id=? AND verified=1", pid).Scan(&n)
	return n, e
}

var _ = domain.Attendance{}
