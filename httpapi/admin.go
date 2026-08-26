package httpapi

import (
	"github.com/11DingKing/apprenticeship-quality-go/middleware"
	"github.com/11DingKing/apprenticeship-quality-go/service"
	"net/http"
)

type Admin struct{ Metrics service.MetricsService }

func (a Admin) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		m, e := a.Metrics.Snapshot(r.Context())
		if e != nil {
			writeError(w, r, e)
			return
		}
		w.Header().Set("X-Request-ID", middleware.ID(r.Context()))
		write(w, 200, m)
	})
}
