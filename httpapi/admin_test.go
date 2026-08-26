package httpapi

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/service"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminHandler(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	h := Admin{Metrics: service.MetricsService{DB: db.SQL}}.Handler()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("status=%d", w.Code)
	}
}
