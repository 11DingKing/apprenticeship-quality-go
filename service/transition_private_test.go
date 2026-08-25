package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestStalePlacementVersionCannotOverwriteTransition(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO placements(id,student_id,position_id,status,start_date,version,agreement_ref) VALUES(1,1,1,'draft',?,1,'v')", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		t.Fatal(e)
	}
	p := repository.Placements{DB: db.SQL}
	a := repository.Audit{DB: db.SQL}
	if e = TransitionTx(ctx, db.SQL, p, a, 1, 1, domain.PlacementDraft, domain.PlacementSigned, 1, "first"); e != nil {
		t.Fatal(e)
	}
	if e = TransitionTx(ctx, db.SQL, p, a, 1, 1, domain.PlacementSigned, domain.PlacementTraining, 1, "stale"); e == nil {
		t.Fatal("stale version was accepted")
	}
	var status string
	var version int
	if e = db.SQL.QueryRow("SELECT status,version FROM placements WHERE id=1").Scan(&status, &version); e != nil {
		t.Fatal(e)
	}
	if status != string(domain.PlacementSigned) || version != 2 {
		t.Fatalf("status=%s version=%d", status, version)
	}
}
