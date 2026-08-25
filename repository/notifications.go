package repository

import (
	"context"
	"database/sql"
	"time"
)

type Notifications struct{ DB *sql.DB }

func (r Notifications) Queue(ctx context.Context, kind, payload string) error {
	_, e := r.DB.ExecContext(ctx, "INSERT INTO jobs(kind,payload,available_at) VALUES(?,?,?)", kind, payload, time.Now().UTC().Format(time.RFC3339))
	return e
}
func (r Notifications) Pending(ctx context.Context) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE completed_at IS NULL").Scan(&n)
	return n, e
}
func (r Notifications) Drain(ctx context.Context) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE jobs SET completed_at=? WHERE completed_at IS NULL", time.Now().UTC().Format(time.RFC3339))
	return e
}
