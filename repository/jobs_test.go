package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestJobRetryAndFinish(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	j := Jobs{DB: db.SQL}
	if e = j.Enqueue(ctx, "x", "payload"); e != nil {
		t.Fatal(e)
	}
	got, e := j.Claim(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if got.Kind != "x" || got.Payload != "payload" {
		t.Fatal("claim")
	}
	if e = j.Fail(ctx, got.ID, "temporary"); e != nil {
		t.Fatal(e)
	}
	var attempts int
	if e = db.SQL.QueryRow("SELECT attempts FROM jobs WHERE id=?", got.ID).Scan(&attempts); e != nil || attempts != 1 {
		t.Fatalf("attempts=%d", attempts)
	}
	_, _ = db.SQL.Exec("UPDATE jobs SET available_at=? WHERE id=?", time.Now().UTC().Add(-time.Minute).Format(time.RFC3339), got.ID)
	got, e = j.Claim(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = j.Finish(ctx, got.ID); e != nil {
		t.Fatal(e)
	}
}
