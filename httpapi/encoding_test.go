package httpapi

import (
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	writeError(w, r, domain.ErrUnauthenticated)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}
func TestRoutesHelpers(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	if bearer(r) != "" {
		t.Fatal("bearer")
	}
	w := httptest.NewRecorder()
	if method(w, r, "POST") {
		t.Fatal("method")
	}
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
