package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestCountAndHealth(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = Health(ctx, db.SQL); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 7; i++ {
		_, e = db.SQL.Exec("INSERT INTO placements(student_id,position_id,status,start_date,agreement_ref) VALUES(1,1,?,datetime('now'),?)", []string{"draft", "signed", "training", "active", "active", "completed", "terminated"}[i], string(rune('a'+i)))
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, st := range []string{"draft", "signed", "training", "active", "completed", "terminated"} {
		n, e := CountByStatus(ctx, db.SQL, st)
		if e != nil || n < 1 {
			t.Fatalf("%s %d %v", st, n, e)
		}
	}
}
