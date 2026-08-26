package httpapi

import (
	"context"
	"encoding/json"
	"github.com/11DingKing/apprenticeship-quality-go/auth"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/middleware"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/service"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	Auth       auth.Service
	Placements service.PlacementService
	Evidence   service.EvidenceService
	Safety     service.SafetyService
	Audits     repository.Audit
	DB         interface{ PingContext(context.Context) error }
}

func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/v1/login", s.login)
	mux.HandleFunc("/v1/logout", s.logout)
	mux.HandleFunc("/v1/placements", s.placements)
	mux.HandleFunc("/v1/evidence", s.evidence)
	mux.HandleFunc("/v1/safety", s.safety)
	return middleware.Request(middleware.Recover(mux))
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s Server) health(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]string{"status": "ok"})
}
func (s Server) ready(w http.ResponseWriter, r *http.Request) {
	if s.DB != nil {
		if e := s.DB.PingContext(r.Context()); e != nil {
			write(w, 503, map[string]string{"status": "not_ready"})
			return
		}
	}
	write(w, 200, map[string]string{"status": "ready"})
}
func (s Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		write(w, 400, map[string]string{"code": "invalid_request"})
		return
	}
	sess, u, e := s.Auth.Login(r.Context(), in.Username, in.Password)
	if e != nil {
		write(w, 401, map[string]string{"code": "unauthenticated"})
		return
	}
	write(w, 200, map[string]any{"token": sess.ID, "expires_at": sess.ExpiresAt, "user": u})
}
func (s Server) logout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token != "" {
		_ = s.Auth.Logout(r.Context(), token)
	}
	write(w, 204, nil)
}
func (s Server) user(r *http.Request) (domain.User, error) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == "" {
		return domain.User{}, domain.ErrUnauthenticated
	}
	return s.Auth.Authenticate(r.Context(), token)
}
func (s Server) placements(w http.ResponseWriter, r *http.Request) {
	u, e := s.user(r)
	if e != nil {
		write(w, 401, map[string]string{"code": "unauthenticated"})
		return
	}
	if r.Method == "GET" {
		items, e := s.Placements.Placements.List(r.Context(), r.URL.Query().Get("status"), 50)
		if e != nil {
			write(w, 500, map[string]string{"code": "storage"})
			return
		}
		write(w, 200, items)
		return
	}
	var in struct {
		StudentID, PositionID int64
		Agreement             string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		write(w, 400, map[string]string{"code": "invalid_request"})
		return
	}
	id, e := s.Placements.Create(r.Context(), u.ID, in.StudentID, in.PositionID, in.Agreement, middleware.ID(r.Context()))
	if e != nil {
		write(w, 409, map[string]string{"code": e.Error()})
		return
	}
	write(w, 201, map[string]any{"id": id})
}
func (s Server) evidence(w http.ResponseWriter, r *http.Request) {
	u, e := s.user(r)
	if e != nil {
		write(w, 401, map[string]string{"code": "unauthenticated"})
		return
	}
	var in struct {
		PlacementID   int64
		Kind, Summary string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		write(w, 400, map[string]string{"code": "invalid_request"})
		return
	}
	id, e := s.Evidence.Submit(r.Context(), u.ID, in.PlacementID, in.Kind, in.Summary)
	if e != nil {
		write(w, 409, map[string]string{"code": e.Error()})
		return
	}
	write(w, 201, map[string]any{"id": id})
}
func (s Server) safety(w http.ResponseWriter, r *http.Request) {
	u, e := s.user(r)
	if e != nil {
		write(w, 401, map[string]string{"code": "unauthenticated"})
		return
	}
	if e = service.RequireSafetyReporter(u.Role); e != nil {
		write(w, 403, map[string]string{"code": "forbidden"})
		return
	}
	var in struct {
		PlacementID           int64
		Severity, Description string
		Confidential          bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		write(w, 400, map[string]string{"code": "invalid_request"})
		return
	}
	id, e := s.Safety.Report(r.Context(), in.PlacementID, in.Severity, in.Description, in.Confidential)
	if e != nil {
		write(w, 500, map[string]string{"code": "storage"})
		return
	}
	_ = u
	write(w, 201, map[string]any{"id": id, "reported_at": time.Now().UTC()})
}
