package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
)

type Positions struct{ DB *sql.DB }

func (r Positions) Reserve(ctx context.Context, id int64) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil { return err }
	if err = r.ReserveTx(ctx, tx, id); err != nil { _ = tx.Rollback(); return err }
	return tx.Commit()
}

func (r Positions) Create(ctx context.Context, p domain.Position) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO positions(company_id,title,capacity,filled,version,active) VALUES(?,?,?,?,?,?)", p.CompanyID, p.Title, p.Capacity, 0, 1, true)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Positions) ReserveTx(ctx context.Context, tx *sql.Tx, id int64) error {
	res, e := tx.ExecContext(ctx, "UPDATE positions SET filled=filled+1,version=version+1 WHERE id=? AND active=1 AND filled<capacity", id)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrCapacity
	}
	return nil
}
func (r Positions) ReleaseTx(ctx context.Context, tx *sql.Tx, id int64) error {
	res, e := tx.ExecContext(ctx, "UPDATE positions SET filled=filled-1,version=version+1 WHERE id=? AND filled>0", id)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Positions) Get(ctx context.Context, id int64) (domain.Position, error) {
	var p domain.Position
	var a int
	e := r.DB.QueryRowContext(ctx, "SELECT id,company_id,title,capacity,filled,version,active FROM positions WHERE id=?", id).Scan(&p.ID, &p.CompanyID, &p.Title, &p.Capacity, &p.Filled, &p.Version, &a)
	p.Active = a != 0
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return p, e
}
