package httpapi

import (
	"net/http"
	"strings"
)

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") || r.Header.Get("Accept") == ""
}
func setNoStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
func allowMethods(w http.ResponseWriter, methods ...string) {
	w.Header().Set("Allow", strings.Join(methods, ", "))
}
