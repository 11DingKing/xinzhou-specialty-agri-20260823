package operations

import (
	"sync"
	"time"
)

type TelemetrySample struct {
	LotID                    string
	At                         time.Time
	Temperature, Voltage, Load float64
}
type TelemetryBuffer struct {
	mu      sync.RWMutex
	byLot map[string][]TelemetrySample
	max     int
}

func NewTelemetryBuffer(max int) *TelemetryBuffer {
	if max < 1 {
		max = 100
	}
	return &TelemetryBuffer{byLot: make(map[string][]TelemetrySample), max: max}
}
func (b *TelemetryBuffer) Add(sample TelemetrySample) {
	b.mu.Lock()
	defer b.mu.Unlock()
	items := append(b.byLot[sample.LotID], sample)
	if len(items) > b.max {
		items = items[len(items)-b.max:]
	}
	b.byLot[sample.LotID] = items
}
func (b *TelemetryBuffer) Latest(lotID string) (TelemetrySample, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	items := b.byLot[lotID]
	if len(items) == 0 {
		return TelemetrySample{}, false
	}
	return items[len(items)-1], true
}
func (b *TelemetryBuffer) Since(lotID string, at time.Time) []TelemetrySample {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := []TelemetrySample{}
	for _, item := range b.byLot[lotID] {
		if !item.At.Before(at) {
			out = append(out, item)
		}
	}
	return out
}
