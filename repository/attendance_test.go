package repository

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestAttendanceRepo(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := AttendanceRepo{DB: db.SQL}
	for i := 0; i < 4; i++ {
		e = r.Add(ctx, domain.Attendance{PlacementID: 1, WorkDate: time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC), Location: "remote", Minutes: 60 + i})
		if e != nil {
			t.Fatal(e)
		}
	}
	list, e := r.ForPlacement(ctx, 1)
	if e != nil || len(list) != 4 {
		t.Fatalf("len=%d err=%v", len(list), e)
	}
	if e = r.Verify(ctx, list[0].ID); e != nil {
		t.Fatal(e)
	}
	list, e = r.ForPlacement(ctx, 1)
	if e != nil || !list[0].Verified {
		t.Fatal("verify")
	}
}
