package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
)

func TestAttendanceSummary(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO attendances(placement_id,work_date,location,minutes,verified) VALUES(1,'2026-08-01','remote',480,1),(1,'2026-08-02','onsite',420,0)")
	if e != nil {
		t.Fatal(e)
	}
	n, e := (&AttendanceService{DB: db.SQL}).Summary(ctx, 1)
	if e != nil || n != 480 {
		t.Fatalf("minutes=%d err=%v", n, e)
	}
}
