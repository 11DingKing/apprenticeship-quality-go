package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
)

type Students struct{ DB *sql.DB }

func (r Students) Create(ctx context.Context, s domain.Student) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO students(user_id,name,major,credits,eligible) VALUES(?,?,?,?,?)", s.UserID, s.Name, s.Major, s.Credits, s.Eligible)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Students) Eligible(ctx context.Context, id int64) (bool, error) {
	var v int
	e := r.DB.QueryRowContext(ctx, "SELECT eligible FROM students WHERE id=?", id).Scan(&v)
	return v != 0, e
}
func (r Students) AddCredits(ctx context.Context, id int64, n int) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE students SET credits=credits+? WHERE id=?", n, id)
	return e
}
