package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type key string

const RequestID key = "request_id"

func Request(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			b := make([]byte, 12)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		ctx := context.WithValue(r.Context(), RequestID, id)
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		defer func() {
			slog.Info("http", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start).String(), "request_id", id)
		}()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func ID(ctx context.Context) string { v, _ := ctx.Value(RequestID).(string); return v }
