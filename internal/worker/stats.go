package worker

import "sync/atomic"

type Stats struct {
	processed atomic.Uint64
	failed    atomic.Uint64
	retried   atomic.Uint64
}

func (s *Stats) Processed() { s.processed.Add(1) }
func (s *Stats) Failed()    { s.failed.Add(1) }
func (s *Stats) Retried()   { s.retried.Add(1) }
func (s *Stats) Snapshot() (uint64, uint64, uint64) {
	return s.processed.Load(), s.failed.Load(), s.retried.Load()
}
