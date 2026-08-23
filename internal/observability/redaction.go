package observability

import "strings"

func RedactToken(value string) string {
	if value == "" {
		return ""
	}
	if len(value) < 8 {
		return "[redacted]"
	}
	return value[:4] + "..." + value[len(value)-4:]
}
func SensitiveHeader(name string) bool {
	switch strings.ToLower(name) {
	case "authorization", "cookie", "set-cookie", "x-api-key":
		return true
	default:
		return false
	}
}
