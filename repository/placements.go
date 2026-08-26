package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Placements struct{ DB *sql.DB }

func (r Placements) CreateTx(ctx context.Context, tx *sql.Tx, p domain.Placement) (int64, error) {
	res, e := tx.ExecContext(ctx, "INSERT INTO placements(student_id,position_id,status,start_date,version,agreement_ref) VALUES(?,?,?,?,?,?)", p.StudentID, p.PositionID, p.Status, p.StartDate.Format(time.RFC3339), 1, p.AgreementRef)
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Placements) Get(ctx context.Context, id int64) (domain.Placement, error) {
	var p domain.Placement
	var st, sd string
	var ed sql.NullString
	e := r.DB.QueryRowContext(ctx, "SELECT id,student_id,position_id,status,start_date,end_date,version,agreement_ref FROM placements WHERE id=?", id).Scan(&p.ID, &p.StudentID, &p.PositionID, &st, &sd, &ed, &p.Version, &p.AgreementRef)
	p.Status = domain.PlacementStatus(st)
	p.StartDate, _ = time.Parse(time.RFC3339, sd)
	if ed.Valid {
		t, _ := time.Parse(time.RFC3339, ed.String)
		p.EndDate = &t
	}
	if e == sql.ErrNoRows {
		e = domain.ErrNotFound
	}
	return p, e
}
func (r Placements) TransitionTx(ctx context.Context, tx *sql.Tx, id int64, from, to domain.PlacementStatus, version int) error {
	res, e := tx.ExecContext(ctx, "UPDATE placements SET status=?,version=version+1 WHERE id=? AND status=? AND version=?", to, id, from, version)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Placements) List(ctx context.Context, status string, limit int) ([]domain.Placement, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,student_id,position_id,status,start_date,version,agreement_ref FROM placements WHERE status=? ORDER BY id DESC LIMIT ?", status, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Placement{}
	for rows.Next() {
		var p domain.Placement
		var st, sd string
		if e := rows.Scan(&p.ID, &p.StudentID, &p.PositionID, &st, &sd, &p.Version, &p.AgreementRef); e != nil {
			return nil, e
		}
		p.Status = domain.PlacementStatus(st)
		p.StartDate, _ = time.Parse(time.RFC3339, sd)
		out = append(out, p)
	}
	return out, rows.Err()
}
