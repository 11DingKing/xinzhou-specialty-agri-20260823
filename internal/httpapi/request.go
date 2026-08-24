package httpapi

import (
	"net/http"
	"strings"
)

func contentType(r *http.Request) string {
	return strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
}
func requireJSON(r *http.Request) bool { return contentType(r) == "application/json" }
