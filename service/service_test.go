package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func serviceDB(t *testing.T) (context.Context, *storage.DB, PlacementService, int64, int64) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO users(id,username,display_name,role,password_hash,created_at) VALUES(1,'teacher','T','teacher','x',?)", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO students(id,user_id,name,major,eligible) VALUES(1,1,'S','CS',1)")
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO companies(id,name,city,created_at) VALUES(1,'C','X',?)", time.Now().UTC().Format(time.RFC3339))
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.SQL.Exec("INSERT INTO positions(id,company_id,title,capacity) VALUES(1,1,'Dev',1)")
	if e != nil {
		t.Fatal(e)
	}
	ps := PlacementService{DB: db.SQL, Positions: repository.Positions{DB: db.SQL}, Placements: repository.Placements{DB: db.SQL}, Audit: repository.Audit{DB: db.SQL}}
	return ctx, db, ps, 1, 1
}
func TestPlacementWorkflow(t *testing.T) {
	ctx, db, s, student, pos := serviceDB(t)
	defer db.Close()
	id, e := s.Create(ctx, 1, student, pos, "agr-1", "req")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Placements.Get(ctx, id)
	if e != nil || p.Status != domain.PlacementDraft {
		t.Fatal(e)
	}
	if e = s.Transition(ctx, 1, id, domain.PlacementSigned, "r2"); e != nil {
		t.Fatal(e)
	}
	if e = s.Transition(ctx, 1, id, domain.PlacementTraining, "r3"); e != nil {
		t.Fatal(e)
	}
	if e = s.Transition(ctx, 1, id, domain.PlacementActive, "r4"); e != nil {
		t.Fatal(e)
	}
	if e = s.Transition(ctx, 1, id, domain.PlacementCompleted, "r5"); e != nil {
		t.Fatal(e)
	}
}
func TestInvalidTransition(t *testing.T) {
	ctx, db, s, student, pos := serviceDB(t)
	defer db.Close()
	id, e := s.Create(ctx, 1, student, pos, "agr-2", "req")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Transition(ctx, 1, id, domain.PlacementActive, "bad"); e != domain.ErrInvalidState {
		t.Fatalf("%v", e)
	}
}
func TestConcurrentCapacity(t *testing.T) {
	ctx, db, s, student, pos := serviceDB(t)
	defer db.Close()
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func(i int) { _, e := s.Create(ctx, 1, student, pos, "agr-"+string(rune('a'+i)), "r"); errs <- e }(i)
	}
	a, b := <-errs, <-errs
	if (a == nil) == (b == nil) {
		t.Fatalf("capacity results %v %v", a, b)
	}
}
