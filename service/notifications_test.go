package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestNotifications(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := NotificationService{DB: db.SQL}
	if e = s.Queue(ctx, 1, "reminder", map[string]string{"x": "y"}); e != nil {
		t.Fatal(e)
	}
	n, e := s.Pending(ctx)
	if e != nil || n != 1 {
		t.Fatal(n)
	}
	if e = s.Drain(ctx); e != nil {
		t.Fatal(e)
	}
	n, e = s.Pending(ctx)
	if e != nil || n != 0 {
		t.Fatal(n)
	}
}
func TestNotificationPayload(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = (&NotificationService{DB: db.SQL}).Queue(ctx, 2, "x", map[string]string{}); e != nil {
		t.Fatal(e)
	}
}
