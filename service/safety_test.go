package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestSafetyLifecycle(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	id, e := (&SafetyService{DB: db.SQL}).Report(ctx, 1, "high", "injury", true)
	if e != nil {
		t.Fatal(e)
	}
	n, e := (&SafetyService{DB: db.SQL}).Open(ctx, 1)
	if e != nil || n != 1 {
		t.Fatal(e)
	}
	if e = (&SafetyService{DB: db.SQL}).Resolve(ctx, id); e != nil {
		t.Fatal(e)
	}
	n, e = (&SafetyService{DB: db.SQL}).Open(ctx, 1)
	if e != nil || n != 0 {
		t.Fatalf("open=%d", n)
	}
}
