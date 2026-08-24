package observability

import (
	"context"
	"log/slog"
	"time"
)

type requestKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}
func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestKey{}).(string)
	return value
}
func LogRequest(logger *slog.Logger, ctx context.Context, method, path string, status int, duration time.Duration) {
	if logger == nil {
		return
	}
	logger.InfoContext(ctx, "http request", "request_id", RequestID(ctx), "method", method, "path", path, "status", status, "duration_ms", duration.Milliseconds())
}
