package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func evidenceDB(t *testing.T) (context.Context, *storage.DB, EvidenceService) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO placements(id,student_id,position_id,status,start_date,agreement_ref) VALUES(1,1,1,'active',?,'e')", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		t.Fatal(e)
	}
	return ctx, db, EvidenceService{Evidence: repository.Evidence{DB: db.SQL}, Placements: repository.Placements{DB: db.SQL}, Jobs: repository.Jobs{DB: db.SQL}}
}
func TestEvidenceSubmitReview(t *testing.T) {
	ctx, db, s := evidenceDB(t)
	defer db.Close()
	id, e := s.Submit(ctx, 1, 1, "weekly", "completed tasks")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Review(ctx, 1, id, true); e != nil {
		t.Fatal(e)
	}
	var st string
	if e = db.SQL.QueryRow("SELECT status FROM evidence WHERE id=?", id).Scan(&st); e != nil || st != string(domain.EvidenceAccepted) {
		t.Fatalf("status=%s err=%v", st, e)
	}
}
func TestEvidenceRejectsInactive(t *testing.T) {
	ctx, db, s := evidenceDB(t)
	defer db.Close()
	_, _ = db.SQL.Exec("UPDATE placements SET status='draft' WHERE id=1")
	if _, e := s.Submit(ctx, 1, 1, "x", "y"); e != domain.ErrInvalidState {
		t.Fatalf("%v", e)
	}
}
