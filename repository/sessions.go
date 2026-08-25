package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Sessions struct{ DB *sql.DB }

func (r Sessions) Put(ctx context.Context, s domain.Session) error {
	_, e := r.DB.ExecContext(ctx, "INSERT INTO sessions(id,user_id,expires_at) VALUES(?,?,?)", s.ID, s.UserID, s.ExpiresAt.Format(time.RFC3339))
	return e
}
func (r Sessions) Get(ctx context.Context, id string) (domain.Session, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var s domain.Session
	var exp string
	var rev sql.NullString
	e := r.DB.QueryRowContext(ctx, "SELECT id,user_id,expires_at,revoked_at FROM sessions WHERE id=?", id).Scan(&s.ID, &s.UserID, &exp, &rev)
	s.ExpiresAt, _ = time.Parse(time.RFC3339, exp)
	if rev.Valid {
		t, _ := time.Parse(time.RFC3339, rev.String)
		s.RevokedAt = &t
	}
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return s, e
}
func (r Sessions) Revoke(ctx context.Context, id string) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE id=? AND revoked_at IS NULL", time.Now().UTC().Format(time.RFC3339), id)
	return e
}
