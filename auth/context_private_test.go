package auth

import (
	"context"
	"testing"
)

func TestAuthenticateHonorsCanceledRequestContext(t *testing.T) {
	base, db, s := authDB(t)
	defer db.Close()
	sess, _, err := s.Login(base, "alice", "secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(base)
	cancel()
	if _, err = s.Authenticate(ctx, sess.ID); err == nil {
		t.Fatal("canceled authentication completed successfully")
	}
}
