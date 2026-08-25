package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Trainings struct{ DB *sql.DB }

func (r Trainings) Add(ctx context.Context, t domain.Training) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO trainings(placement_id,title,passed) VALUES(?,?,?)", t.PlacementID, t.Title, t.Passed)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Trainings) Pass(ctx context.Context, id int64) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE trainings SET passed=1,completed_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
func (r Trainings) Pending(ctx context.Context, pid int64) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM trainings WHERE placement_id=? AND passed=0", pid).Scan(&n)
	return n, e
}
