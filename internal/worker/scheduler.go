package worker

import (
	"context"
	"sync"
	"time"
)

type Scheduler struct {
	mu    sync.Mutex
	tasks map[string]time.Time
}

func NewScheduler() *Scheduler { return &Scheduler{tasks: make(map[string]time.Time)} }
func (s *Scheduler) Schedule(id string, at time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[id]; exists {
		return false
	}
	s.tasks[id] = at
	return true
}
func (s *Scheduler) Due(now time.Time) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for id, at := range s.tasks {
		if !at.After(now) {
			out = append(out, id)
			delete(s.tasks, id)
		}
	}
	return out
}
func (s *Scheduler) Run(ctx context.Context, interval time.Duration, fn func(context.Context, []string)) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			ids := s.Due(now)
			if len(ids) > 0 {
				fn(ctx, ids)
			}
		}
	}
}
