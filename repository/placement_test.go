package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestPlacementVersionAndList(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO placements(student_id,position_id,status,start_date,version,agreement_ref) VALUES(1,1,'draft',?,1,'a')", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		t.Fatal(e)
	}
	r := Placements{DB: db.SQL}
	p, e := r.Get(ctx, 1)
	if e != nil {
		t.Fatal(e)
	}
	tx, _ := db.SQL.Begin()
	if e = r.TransitionTx(ctx, tx, 1, domain.PlacementDraft, domain.PlacementSigned, p.Version); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if _, e = r.List(ctx, "signed", 10); e != nil {
		t.Fatal(e)
	}
}
