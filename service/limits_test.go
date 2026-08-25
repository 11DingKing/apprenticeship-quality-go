package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestLimitService(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := LimitService{DB: db.SQL}
	if e = s.Check(ctx, 1, 1); e != nil {
		t.Fatal(e)
	}
	n, e := s.Count(ctx, 1)
	if e != nil || n != 0 {
		t.Fatal(n)
	}
}
