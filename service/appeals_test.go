package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestAppealService(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := AppealService{DB: db.SQL}
	id, e := s.File(ctx, 1, 2, "schedule conflict")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Resolve(ctx, id, true); e != nil {
		t.Fatal(e)
	}
	items, e := s.List(ctx, 1)
	if e != nil || len(items) != 1 || items[0].Status != "accepted" {
		t.Fatalf("items=%v err=%v", items, e)
	}
}
func TestAppealValidation(t *testing.T) {
	s := AppealService{}
	if _, e := s.File(context.Background(), 0, 1, "x"); e == nil {
		t.Fatal("invalid")
	}
}
