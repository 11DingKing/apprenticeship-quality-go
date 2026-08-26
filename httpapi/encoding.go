package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/middleware"
	"net/http"
)

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

func writeError(w http.ResponseWriter, r *http.Request, e error) {
	code := "internal"
	if e == domain.ErrUnauthenticated {
		code = "unauthenticated"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status(e))
	_ = json.NewEncoder(w).Encode(ErrorBody{Code: code, Message: e.Error(), RequestID: middleware.ID(r.Context())})
}
func decode(r *http.Request, v any) error {
	if r.Body == nil {
		return domain.ErrInvalidState
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
