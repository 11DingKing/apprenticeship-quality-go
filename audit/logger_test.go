package audit

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestLoggerPersists(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	l := Logger{Repo: repository.Audit{DB: db.SQL}}
	actor := int64(2)
	if e = l.Write(ctx, &actor, "submit", "evidence", 4, "ok", "req"); e != nil {
		t.Fatal(e)
	}
	items, e := l.Repo.Recent(ctx, 10)
	if e != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), e)
	}
	if items[0].CreatedAt.After(time.Now().Add(time.Second)) {
		t.Fatal("future audit")
	}
	if items[0].Action != "submit" {
		t.Fatal("action")
	}
}
