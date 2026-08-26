package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestMetricsSnapshot(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	m, e := (&MetricsService{DB: db.SQL}).Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if m.Active != 0 || m.Minutes != 0 {
		t.Fatal(m)
	}
}
