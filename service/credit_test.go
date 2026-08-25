package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestCreditGuard(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, _ = db.SQL.Exec("INSERT INTO students(id,user_id,name,major,eligible) VALUES(1,1,'S','M',1)")
	_, _ = db.SQL.Exec("INSERT INTO placements(id,student_id,position_id,status,start_date,agreement_ref) VALUES(1,1,1,'active',?,'c')", time.Now().UTC().Format(time.RFC3339))
	if e = (&CreditService{DB: db.SQL}).Award(ctx, 1, 1, 4); e == nil {
		t.Fatal("awarded before completion")
	}
	_, _ = db.SQL.Exec("UPDATE placements SET status='completed' WHERE id=1")
	if e = (&CreditService{DB: db.SQL}).Award(ctx, 1, 1, 4); e != nil {
		t.Fatal(e)
	}
	var credits int
	_ = db.SQL.QueryRow("SELECT credits FROM students WHERE id=1").Scan(&credits)
	if credits != 4 {
		t.Fatalf("credits=%d", credits)
	}
}
