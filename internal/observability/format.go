package observability

import (
	"fmt"
	"time"
)

func DurationLabel(value time.Duration) string {
	if value < time.Millisecond {
		return fmt.Sprintf("%dns", value.Nanoseconds())
	}
	if value < time.Second {
		return fmt.Sprintf("%dms", value.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", value.Seconds())
}
func StatusClass(status int) string {
	switch {
	case status >= 500:
		return "error"
	case status >= 400:
		return "client_error"
	case status >= 300:
		return "redirect"
	default:
		return "success"
	}
}
