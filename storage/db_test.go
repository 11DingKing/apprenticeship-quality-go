package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestMigrationAndRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.db")
	db, e := Open(ctx, path)
	if e != nil {
		t.Fatal(e)
	}
	if e = Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	var n int
	if e = db.SQL.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table'").Scan(&n); e != nil || n < 12 {
		t.Fatalf("tables=%d err=%v", n, e)
	}
	db.Close()
	db, e = Open(ctx, path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
}
func TestTransactionRollback(t *testing.T) {
	ctx := context.Background()
	db, e := Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	e = db.Tx(ctx, func(tx *sql.Tx) error {
		_, x := tx.Exec("INSERT INTO users(username,display_name,role,password_hash,created_at) VALUES('a','A','student','x','now')")
		if x != nil {
			return x
		}
		return errors.New("rollback")
	})
	if e == nil {
		t.Fatal("expected rollback")
	}
}
