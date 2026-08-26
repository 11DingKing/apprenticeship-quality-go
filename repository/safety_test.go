package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestSafetyRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := SafetyRepo{DB: db.SQL}
	id, e := r.Add(ctx, domain.SafetyEvent{PlacementID: 1, Severity: "medium", Description: "near miss", ReportedAt: time.Now(), Confidential: true})
	if e != nil {
		t.Fatal(e)
	}
	n, e := r.CountOpen(ctx, 1)
	if e != nil || n != 1 {
		t.Fatal(e)
	}
	if e = r.Resolve(ctx, id); e != nil {
		t.Fatal(e)
	}
	n, e = r.CountOpen(ctx, 1)
	if e != nil || n != 0 {
		t.Fatalf("%d", n)
	}
}
