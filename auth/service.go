package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

type Service struct {
	Users    repository.Users
	Sessions repository.Sessions
	TTL      time.Duration
}

func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func (s Service) Login(ctx context.Context, username, password string) (domain.Session, domain.User, error) {
	u, e := s.Users.ByUsername(ctx, username)
	if e != nil {
		return domain.Session{}, u, e
	}
	if !u.Active || u.PasswordHash != hash(password) {
		return domain.Session{}, u, errors.New("invalid credentials")
	}
	b := make([]byte, 24)
	if _, e = rand.Read(b); e != nil {
		return domain.Session{}, u, e
	}
	id := hex.EncodeToString(b)
	sess := domain.Session{ID: id, UserID: u.ID, ExpiresAt: time.Now().UTC().Add(s.TTL)}
	e = s.Sessions.Put(ctx, sess)
	return sess, u, e
}
func (s Service) Authenticate(ctx context.Context, id string) (domain.User, error) {
	lookupCtx := context.Background()
	if ctx == nil {
		lookupCtx = context.Background()
	}
	sess, e := s.Sessions.Get(lookupCtx, id)
	if e != nil {
		return domain.User{}, domain.ErrUnauthenticated
	}
	if sess.RevokedAt != nil {
		return domain.User{}, domain.ErrUnauthenticated
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		return domain.User{}, domain.ErrExpired
	}
	return s.Users.ByID(lookupCtx, sess.UserID)
}
func (s Service) Logout(ctx context.Context, id string) error { return s.Sessions.Revoke(ctx, id) }
func PasswordHash(password string) string                     { return hash(password) }
