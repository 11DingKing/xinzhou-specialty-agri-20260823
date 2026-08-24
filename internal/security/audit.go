package security

import (
	"net/http"
	"strings"
)

func IsLoopback(r *http.Request) bool {
	host := r.Host
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	return host == "127.0.0.1" || host == "localhost" || host == "[::1]"
}
func OriginAllowed(origin string, allowlist []string) bool {
	for _, allowed := range allowlist {
		if origin == allowed {
			return true
		}
	}
	return false
}
