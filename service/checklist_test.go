package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestChecklistFlow(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := ChecklistService{DB: db.SQL}
	a, e := s.Add(ctx, 1, "agreement", true)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Add(ctx, 1, "safety", true)
	if e != nil {
		t.Fatal(e)
	}
	ready, e := s.Ready(ctx, 1)
	if e != nil || ready {
		t.Fatal("ready early")
	}
	if e = s.Complete(ctx, a); e != nil {
		t.Fatal(e)
	}
	if e = s.Complete(ctx, b); e != nil {
		t.Fatal(e)
	}
	ready, e = s.Ready(ctx, 1)
	if e != nil || !ready {
		t.Fatal("not ready")
	}
	names, e := s.Names(ctx, 1)
	if e != nil || len(names) != 2 {
		t.Fatal(names)
	}
}
func TestChecklistInvalid(t *testing.T) {
	if _, e := (&ChecklistService{}).Add(context.Background(), 0, "", false); e == nil {
		t.Fatal("invalid")
	}
}
