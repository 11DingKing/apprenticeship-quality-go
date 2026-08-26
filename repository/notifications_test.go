package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestNotificationsRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := Notifications{DB: db.SQL}
	if e = r.Queue(ctx, "x", "{}"); e != nil {
		t.Fatal(e)
	}
	n, e := r.Pending(ctx)
	if e != nil || n != 1 {
		t.Fatal(n)
	}
	if e = r.Drain(ctx); e != nil {
		t.Fatal(e)
	}
	n, e = r.Pending(ctx)
	if e != nil || n != 0 {
		t.Fatal(n)
	}
}
