package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Users struct{ DB *sql.DB }

func (r Users) Create(ctx context.Context, u domain.User) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO users(username,display_name,role,password_hash,active,created_at) VALUES(?,?,?,?,?,?)", u.Username, u.DisplayName, u.Role, u.PasswordHash, u.Active, u.CreatedAt.Format(time.RFC3339))
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Users) ByUsername(ctx context.Context, name string) (domain.User, error) {
	var u domain.User
	var active int
	var t string
	e := r.DB.QueryRowContext(ctx, "SELECT id,username,display_name,role,password_hash,active,created_at FROM users WHERE username=?", name).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.PasswordHash, &active, &t)
	u.Active = active != 0
	u.CreatedAt, _ = time.Parse(time.RFC3339, t)
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return u, e
}
func (r Users) ByID(ctx context.Context, id int64) (domain.User, error) {
	var u domain.User
	var active int
	var t string
	e := r.DB.QueryRowContext(ctx, "SELECT id,username,display_name,role,password_hash,active,created_at FROM users WHERE id=?", id).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.PasswordHash, &active, &t)
	u.Active = active != 0
	u.CreatedAt, _ = time.Parse(time.RFC3339, t)
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return u, e
}
