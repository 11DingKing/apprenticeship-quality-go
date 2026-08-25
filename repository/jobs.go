package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Jobs struct{ DB *sql.DB }

func (r Jobs) Enqueue(ctx context.Context, kind, payload string) error {
	_, e := r.DB.ExecContext(ctx, "INSERT INTO jobs(kind,payload,available_at) VALUES(?,?,?)", kind, payload, time.Now().UTC().Format(time.RFC3339))
	return e
}
func (r Jobs) Claim(ctx context.Context) (domain.Job, error) {
	var j domain.Job
	var at string
	var done sql.NullString
	e := r.DB.QueryRowContext(ctx, "SELECT id,kind,payload,attempts,available_at,completed_at,last_error FROM jobs WHERE completed_at IS NULL AND available_at<=? ORDER BY id LIMIT 1", time.Now().UTC().Format(time.RFC3339)).Scan(&j.ID, &j.Kind, &j.Payload, &j.Attempts, &at, &done, &j.LastError)
	if e != nil {
		return j, e
	}
	j.AvailableAt, _ = time.Parse(time.RFC3339, at)
	if done.Valid {
		t, _ := time.Parse(time.RFC3339, done.String)
		j.CompletedAt = &t
	}
	return j, nil
}
func (r Jobs) Finish(ctx context.Context, id int64) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE jobs SET completed_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
func (r Jobs) Fail(ctx context.Context, id int64, msg string) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE jobs SET attempts=attempts+1,last_error=?,available_at=datetime('now','+1 minute') WHERE id=?", msg, id)
	return e
}
