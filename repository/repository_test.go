package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func repoDB(t *testing.T) (context.Context, *storage.DB) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	return ctx, db
}
func TestUsersCompaniesPositions(t *testing.T) {
	ctx, db := repoDB(t)
	defer db.Close()
	u := Users{DB: db.SQL}
	uid, e := u.Create(ctx, domain.User{Username: "s", DisplayName: "S", Role: domain.RoleStudent, PasswordHash: "h", Active: true, CreatedAt: time.Now().UTC()})
	if e != nil {
		t.Fatal(e)
	}
	got, e := u.ByID(ctx, uid)
	if e != nil || got.Username != "s" {
		t.Fatal(e)
	}
	cs := CompanyStore{DB: db.SQL}
	cid, e := cs.Create(ctx, domain.Company{Name: "Acme", City: "Shanghai", Active: true, CreatedAt: time.Now().UTC()})
	if e != nil {
		t.Fatal(e)
	}
	ps := Positions{DB: db.SQL}
	pid, e := ps.Create(ctx, domain.Position{CompanyID: cid, Title: "QA", Capacity: 1})
	if e != nil {
		t.Fatal(e)
	}
	tx, _ := db.SQL.BeginTx(ctx, nil)
	if e = ps.ReserveTx(ctx, tx, pid); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if e = ps.ReserveTx(ctx, dbTx(db), pid); e != domain.ErrCapacity {
		t.Fatalf("capacity=%v", e)
	}
}
func dbTx(db *storage.DB) *sql.Tx { tx, _ := db.SQL.Begin(); return tx }
