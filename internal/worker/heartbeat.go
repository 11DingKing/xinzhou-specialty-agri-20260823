package worker

import (
	"context"
	"sync/atomic"
	"time"
)

type Heartbeat struct{ last atomic.Int64 }

func (h *Heartbeat) Beat(at time.Time) { h.last.Store(at.UnixNano()) }
func (h *Heartbeat) Last() time.Time {
	value := h.last.Load()
	if value == 0 {
		return time.Time{}
	}
	return time.Unix(0, value).UTC()
}
func (h *Heartbeat) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case at := <-ticker.C:
			h.Beat(at)
		}
	}
}
