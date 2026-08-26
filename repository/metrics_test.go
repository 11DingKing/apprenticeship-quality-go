package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestMetricsRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	m, e := Snapshot(ctx, db.SQL)
	if e != nil {
		t.Fatal(e)
	}
	if m.Active != 0 || m.OpenSafety != 0 {
		t.Fatal(m)
	}
}
