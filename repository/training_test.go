package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestTrainingRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := Trainings{DB: db.SQL}
	for _, title := range []string{"orientation", "safety", "privacy"} {
		if _, e = r.Add(ctx, domain.Training{PlacementID: 1, Title: title}); e != nil {
			t.Fatal(e)
		}
	}
	n, e := r.Pending(ctx, 1)
	if e != nil || n != 3 {
		t.Fatal(e)
	}
	if e = r.Pass(ctx, 1); e != nil {
		t.Fatal(e)
	}
	n, e = r.Pending(ctx, 1)
	if e != nil || n != 2 {
		t.Fatalf("pending=%d", n)
	}
}
