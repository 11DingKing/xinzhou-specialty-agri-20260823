package httpapi

import (
	"net/http"
	"strconv"
)

func limitBody(next http.Handler, max int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, max)
		next.ServeHTTP(w, r)
	})
}
func statusCode(value string) int {
	code, _ := strconv.Atoi(value)
	if code < 100 || code > 599 {
		return http.StatusInternalServerError
	}
	return code
}
