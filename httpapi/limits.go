package httpapi

import (
	"net/http"
	"strconv"
)

func headerInt(r *http.Request, name string, def int) int {
	if n, e := strconv.Atoi(r.Header.Get(name)); e == nil && n >= 0 {
		return n
	}
	return def
}
func setNoCache(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
