package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestHeaderInt(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	if headerInt(r, "X", 4) != 4 {
		t.Fatal("default")
	}
	r.Header.Set("X", "9")
	if headerInt(r, "X", 4) != 9 {
		t.Fatal("header")
	}
}
func TestNoCache(t *testing.T) {
	w := httptest.NewRecorder()
	setNoCache(w)
	if w.Header().Get("Cache-Control") == "" {
		t.Fatal("cache")
	}
}
