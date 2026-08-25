package httpapi

import (
	"net/url"
	"testing"
)

func TestPagination(t *testing.T) {
	l, o := pageValues(url.Values{"limit": []string{"200"}, "offset": []string{"-4"}})
	if l != 100 || o != 0 {
		t.Fatalf("%d %d", l, o)
	}
	l, o = pageValues(url.Values{"limit": []string{"10"}, "offset": []string{"20"}})
	if l != 10 || o != 20 {
		t.Fatal("page")
	}
}
