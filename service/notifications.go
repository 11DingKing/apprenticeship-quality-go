package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type Notification struct {
	ID        int64
	UserID    int64
	Kind      string
	Payload   map[string]string
	Read      bool
	CreatedAt time.Time
}
type NotificationService struct{ DB *sql.DB }

func (s NotificationService) Queue(ctx context.Context, user int64, kind string, payload map[string]string) error {
	b, e := json.Marshal(payload)
	if e != nil {
		return e
	}
	_, e = s.DB.ExecContext(ctx, "INSERT INTO jobs(kind,payload,available_at) VALUES(?,?,?)", kind, string(b), time.Now().UTC().Format(time.RFC3339))
	return e
}
func (s NotificationService) Pending(ctx context.Context) (int, error) {
	var n int
	e := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE completed_at IS NULL").Scan(&n)
	return n, e
}
func (s NotificationService) Drain(ctx context.Context) error {
	_, e := s.DB.ExecContext(ctx, "UPDATE jobs SET completed_at=? WHERE completed_at IS NULL", time.Now().UTC().Format(time.RFC3339))
	return e
}
