package worker

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"log/slog"
	"time"
)

type RetentionWorker struct {
	Service  service.RetentionService
	Interval time.Duration
	Logger   *slog.Logger
}

func (w RetentionWorker) Run(ctx context.Context) {
	if w.Interval <= 0 {
		w.Interval = time.Hour
	}
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if _, err := w.Service.PruneSessions(ctx, now); err != nil && w.Logger != nil {
				w.Logger.Error("prune sessions", "error", err)
			}
		}
	}
}
