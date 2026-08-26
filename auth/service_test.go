package auth

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func authDB(t *testing.T) (context.Context, *storage.DB, Service) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	u := repository.Users{DB: db.SQL}
	_, e = u.Create(ctx, domain.User{Username: "alice", DisplayName: "Alice", Role: domain.RoleTeacher, PasswordHash: PasswordHash("secret"), Active: true, CreatedAt: time.Now().UTC()})
	if e != nil {
		t.Fatal(e)
	}
	return ctx, db, Service{Users: u, Sessions: repository.Sessions{DB: db.SQL}, TTL: time.Hour}
}
func TestLoginLogoutExpiry(t *testing.T) {
	ctx, db, s := authDB(t)
	defer db.Close()
	sess, u, e := s.Login(ctx, "alice", "secret")
	if e != nil || u.Role != domain.RoleTeacher || sess.ID == "" {
		t.Fatalf("login %v", e)
	}
	if _, e = s.Authenticate(ctx, sess.ID); e != nil {
		t.Fatal(e)
	}
	if e = s.Logout(ctx, sess.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, sess.ID); e == nil {
		t.Fatal("revoked session")
	}
}
func TestBadPassword(t *testing.T) {
	ctx, db, s := authDB(t)
	defer db.Close()
	if _, _, e := s.Login(ctx, "alice", "wrong"); e == nil {
		t.Fatal("bad password accepted")
	}
}
func TestExpiredSession(t *testing.T) {
	ctx, db, s := authDB(t)
	defer db.Close()
	s.TTL = -time.Minute
	sess, _, e := s.Login(ctx, "alice", "secret")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Authenticate(ctx, sess.ID); e != domain.ErrExpired {
		t.Fatalf("%v", e)
	}
}
