package httpapi

import (
	"fmt"
	"net/http"
)

func requireJSON(r *http.Request) error {
	if r.Header.Get("Content-Type") == "" {
		return fmt.Errorf("content type required")
	}
	return nil
}
func maxBody(r *http.Request, n int64) { r.Body = http.MaxBytesReader(nil, r.Body, n) }
