package httpapi

import (
	"net/url"
	"strconv"
)

type Page struct{ Limit, Offset int }

func parsePage(q url.Values) Page {
	p := Page{Limit: 50}
	if n, _ := strconv.Atoi(q.Get("limit")); n > 0 {
		p.Limit = n
	}
	if n, _ := strconv.Atoi(q.Get("offset")); n >= 0 {
		p.Offset = n
	}
	return p
}
func clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
func pageValues(q url.Values) (int, int) {
	p := parsePage(q)
	return clamp(p.Limit, 1, 100), clamp(p.Offset, 0, 100000)
}
