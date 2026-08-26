package middleware

import (
	"encoding/json"
	"net/http"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(500)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": "internal", "message": "internal server error", "request_id": ID(r.Context())})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
