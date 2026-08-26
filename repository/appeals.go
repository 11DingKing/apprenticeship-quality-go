package repository

import (
	"context"
	"database/sql"
	"time"
)

type AppealRecord struct {
	ID, PlacementID, FiledBy int64
	Status, Reason           string
	CreatedAt                time.Time
}
type Appeals struct{ DB *sql.DB }

func (r Appeals) Add(ctx context.Context, a AppealRecord) (int64, error) {
	res, e := r.DB.ExecContext(ctx, "INSERT INTO audit_events(actor_id,action,entity,entity_id,result,request_id,created_at) VALUES(?,?,?,?,?,?,?)", a.FiledBy, "appeal.file", "placement", a.PlacementID, a.Reason, "", a.CreatedAt.Format(time.RFC3339))
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}
func (r Appeals) SetStatus(ctx context.Context, id int64, status string) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE audit_events SET result=? WHERE id=?", status, id)
	return e
}
func (r Appeals) All(ctx context.Context) ([]AppealRecord, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,entity_id,actor_id,result,request_id,created_at FROM audit_events WHERE action='appeal.file'")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []AppealRecord{}
	for rows.Next() {
		var a AppealRecord
		var t string
		if e := rows.Scan(&a.ID, &a.PlacementID, &a.FiledBy, &a.Status, &a.Reason, &t); e != nil {
			return nil, e
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, a)
	}
	return out, rows.Err()
}
