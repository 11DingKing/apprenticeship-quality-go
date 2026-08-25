package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestAppealsRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := Appeals{DB: db.SQL}
	id, e := r.Add(ctx, AppealRecord{PlacementID: 1, FiledBy: 2, Reason: "delay", CreatedAt: time.Now()})
	if e != nil {
		t.Fatal(e)
	}
	if e = r.SetStatus(ctx, id, "accepted"); e != nil {
		t.Fatal(e)
	}
	all, e := r.All(ctx)
	if e != nil || len(all) != 1 {
		t.Fatal(e)
	}
}
