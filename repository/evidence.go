package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"time"
)

type Evidence struct{ DB *sql.DB }

func (r Evidence) Add(ctx context.Context, e domain.Evidence) (int64, error) {
	res, x := r.DB.ExecContext(ctx, "INSERT INTO evidence(placement_id,kind,summary,status,submitted_by,submitted_at) VALUES(?,?,?,?,?,?)", e.PlacementID, e.Kind, e.Summary, e.Status, e.SubmittedBy, e.SubmittedAt.Format(time.RFC3339))
	if x != nil {
		return 0, x
	}
	return res.LastInsertId()
}
func (r Evidence) Review(ctx context.Context, id, reviewer int64, status domain.EvidenceStatus) error {
	_, e := r.DB.ExecContext(ctx, "UPDATE evidence SET status=?,reviewed_by=? WHERE id=? AND status=?", status, reviewer, id, domain.EvidenceSubmitted)
	return e
}
func (r Evidence) Pending(ctx context.Context, pid int64) (int, error) {
	var n int
	e := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM evidence WHERE placement_id=? AND status=?", pid, domain.EvidenceSubmitted).Scan(&n)
	return n, e
}
