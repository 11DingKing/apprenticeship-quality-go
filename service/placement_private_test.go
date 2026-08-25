package service

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
)

func TestFailedPlacementDoesNotLeakReservedCapacity(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	if err = storage.Migrate(ctx, db); err != nil { t.Fatal(err) }
	_, err = db.SQL.Exec("INSERT INTO users(id,username,display_name,role,password_hash,created_at) VALUES(1,'teacher','T','teacher','hash',?)", time.Now().UTC().Format(time.RFC3339))
	if err != nil { t.Fatal(err) }
	_, err = db.SQL.Exec("INSERT INTO students(id,user_id,name,major,eligible) VALUES(1,1,'S','CS',1)")
	if err != nil { t.Fatal(err) }
	_, err = db.SQL.Exec("INSERT INTO positions(id,company_id,title,capacity,filled,version,active) VALUES(1,1,'Dev',2,0,1,1)")
	if err != nil { t.Fatal(err) }
	svc := PlacementService{DB: db.SQL, Positions: repository.Positions{DB: db.SQL}, Placements: repository.Placements{DB: db.SQL}, Audit: repository.Audit{DB: db.SQL}}
	if _, err = svc.Create(ctx, 1, 1, 1, "agreement-1", "first"); err != nil { t.Fatal(err) }
	if _, err = svc.Create(ctx, 1, 1, 1, "agreement-1", "duplicate"); err == nil { t.Fatal("duplicate agreement unexpectedly succeeded") }
	var filled int
	if err = db.SQL.QueryRow("SELECT filled FROM positions WHERE id=1").Scan(&filled); err != nil { t.Fatal(err) }
	if filled != 1 { t.Fatalf("failed placement changed capacity to %d", filled) }
	var count int
	if err = db.SQL.QueryRow("SELECT count(*) FROM placements WHERE position_id=1").Scan(&count); err != nil { t.Fatal(err) }
	if count != 1 { t.Fatalf("expected one persisted placement, got %d", count) }
	if !domain.CanPlacementTransition(domain.PlacementDraft, domain.PlacementSigned) { t.Fatal("normal workflow unavailable") }
}
