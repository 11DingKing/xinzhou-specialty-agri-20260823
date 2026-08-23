package worker

import (
	"context"
	"log/slog"
	"time"
)

type HealthProbe func(context.Context) error
type HealthWorker struct {
	Probe    HealthProbe
	Interval time.Duration
	Logger   *slog.Logger
}

func (w HealthWorker) Run(ctx context.Context) {
	if w.Interval <= 0 {
		w.Interval = 30 * time.Second
	}
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := w.Probe(probeCtx)
			cancel()
			if err != nil && w.Logger != nil {
				w.Logger.Error("dependency health check failed", "error", err)
			}
		}
	}
}
