package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type AttendanceRepo struct{ DB *sql.DB }

func (r AttendanceRepo) Add(ctx context.Context, a domain.Attendance) error {
	_, e := r.DB.ExecContext(ctx, "INSERT INTO attendances(placement_id,work_date,location,minutes,verified) VALUES(?,?,?,?,?)", a.PlacementID, a.WorkDate.Format("2006-01-02"), a.Location, a.Minutes, a.Verified)
	return e
}
func (r AttendanceRepo) Verify(ctx context.Context, id int64) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE attendances SET verified=1 WHERE id=?", id)
	return e
}
func (r AttendanceRepo) ForPlacement(ctx context.Context, pid int64) ([]domain.Attendance, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,placement_id,work_date,location,minutes,verified FROM attendances WHERE placement_id=? ORDER BY work_date", pid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Attendance{}
	for rows.Next() {
		var a domain.Attendance
		var day string
		var v int
		if e := rows.Scan(&a.ID, &a.PlacementID, &day, &a.Location, &a.Minutes, &v); e != nil {
			return nil, e
		}
		a.WorkDate, _ = time.Parse("2006-01-02", day)
		a.Verified = v != 0
		out = append(out, a)
	}
	return out, rows.Err()
}
