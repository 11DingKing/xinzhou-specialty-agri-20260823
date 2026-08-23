package observability

import (
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	requests  atomic.Uint64
	errors    atomic.Uint64
	latencyMu sync.Mutex
	latencies []time.Duration
}

func (m *Metrics) ObserveRequest(duration time.Duration, failed bool) {
	m.requests.Add(1)
	if failed {
		m.errors.Add(1)
	}
	m.latencyMu.Lock()
	if len(m.latencies) >= 256 {
		copy(m.latencies, m.latencies[1:])
		m.latencies = m.latencies[:255]
	}
	m.latencies = append(m.latencies, duration)
	m.latencyMu.Unlock()
}
func (m *Metrics) Snapshot() (requests, errors uint64, avg time.Duration) {
	requests = m.requests.Load()
	errors = m.errors.Load()
	m.latencyMu.Lock()
	defer m.latencyMu.Unlock()
	if len(m.latencies) == 0 {
		return
	}
	var total time.Duration
	for _, d := range m.latencies {
		total += d
	}
	return requests, errors, total / time.Duration(len(m.latencies))
}
