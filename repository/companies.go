package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type CompanyStore struct{ DB *sql.DB }

func (r CompanyStore) Create(ctx context.Context, c domain.Company) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO companies(name,city,active,created_at) VALUES(?,?,?,?)", c.Name, c.City, c.Active, c.CreatedAt.Format(time.RFC3339))
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r CompanyStore) Get(ctx context.Context, id int64) (domain.Company, error) {
	var c domain.Company
	var a int
	var t string
	e := r.DB.QueryRowContext(ctx, "SELECT id,name,city,active,created_at FROM companies WHERE id=?", id).Scan(&c.ID, &c.Name, &c.City, &a, &t)
	c.Active = a != 0
	c.CreatedAt, _ = time.Parse(time.RFC3339, t)
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return c, e
}
