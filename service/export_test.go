package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestExportEmpty(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	v, e := (&ExportService{DB: db.SQL}).Placements(ctx, "active")
	if e != nil || v != "[]" {
		t.Fatalf("%q %v", v, e)
	}
}
func TestExportTimestamp(t *testing.T) {
	if (&ExportService{}).GeneratedAt().IsZero() {
		t.Fatal("timestamp")
	}
}
