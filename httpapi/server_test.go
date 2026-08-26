package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/11DingKing/apprenticeship-quality-go/auth"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/service"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func httpServer(t *testing.T) (*storage.DB, http.Handler) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	u := repository.Users{DB: db.SQL}
	_, e = u.Create(ctx, domain.User{Username: "t", DisplayName: "Teacher", Role: domain.RoleTeacher, PasswordHash: auth.PasswordHash("p"), Active: true, CreatedAt: time.Now().UTC()})
	if e != nil {
		t.Fatal(e)
	}
	a := auth.Service{Users: u, Sessions: repository.Sessions{DB: db.SQL}, TTL: time.Hour}
	ps := service.PlacementService{DB: db.SQL, Positions: repository.Positions{DB: db.SQL}, Placements: repository.Placements{DB: db.SQL}, Audit: repository.Audit{DB: db.SQL}}
	es := service.EvidenceService{Evidence: repository.Evidence{DB: db.SQL}, Placements: repository.Placements{DB: db.SQL}, Jobs: repository.Jobs{DB: db.SQL}}
	h := (Server{Auth: a, Placements: ps, Evidence: es, Safety: service.SafetyService{DB: db.SQL}, DB: db.SQL}).Handler()
	return db, h
}
func TestHealthReady(t *testing.T) {
	db, h := httpServer(t)
	defer db.Close()
	for _, path := range []string{"/healthz", "/readyz"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s=%d", path, w.Code)
		}
		if w.Header().Get("X-Request-ID") == "" {
			t.Fatal("request id")
		}
	}
}
func TestLoginAndProtectedRoute(t *testing.T) {
	db, h := httpServer(t)
	defer db.Close()
	body, _ := json.Marshal(map[string]string{"username": "t", "password": "p"})
	r := httptest.NewRequest(http.MethodPost, "/v1/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("login=%d", w.Code)
	}
	var out struct{ Token string }
	if json.NewDecoder(w.Body).Decode(&out) != nil || out.Token == "" {
		t.Fatal("token")
	}
	r = httptest.NewRequest(http.MethodGet, "/v1/placements", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("protected=%d", w.Code)
	}
	r.Header.Set("Authorization", "Bearer "+out.Token)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("authorized=%d", w.Code)
	}
}
func TestLogout(t *testing.T) {
	db, h := httpServer(t)
	defer db.Close()
	r := httptest.NewRequest(http.MethodPost, "/v1/logout", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatalf("logout=%d", w.Code)
	}
}
func TestInvalidJSON(t *testing.T) {
	db, h := httpServer(t)
	defer db.Close()
	r := httptest.NewRequest(http.MethodPost, "/v1/login", bytes.NewBufferString("{"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("bad json=%d", w.Code)
	}
}
