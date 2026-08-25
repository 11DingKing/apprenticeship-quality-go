package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestTerminationRestart(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, _ = db.SQL.Exec("INSERT INTO placements(id,student_id,position_id,status,start_date,agreement_ref) VALUES(1,1,1,'training',?,'t')", time.Now().UTC().Format(time.RFC3339))
	s := TerminationService{DB: db.SQL}
	if e = s.Request(ctx, 1, "unsafe commute"); e != nil {
		t.Fatal(e)
	}
	if !s.CanRestart(ctx, 1) {
		t.Fatal("not restartable")
	}
	if e = s.Restart(ctx, 1); e != nil {
		t.Fatal(e)
	}
}
func TestTerminationRejectsActive(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, _ = db.SQL.Exec("INSERT INTO placements(id,student_id,position_id,status,start_date,agreement_ref) VALUES(1,1,1,'active',?,'a')", time.Now().UTC().Format(time.RFC3339))
	if e = (&TerminationService{DB: db.SQL}).Request(ctx, 1, "x"); e == nil {
		t.Fatal("active terminated")
	}
}
