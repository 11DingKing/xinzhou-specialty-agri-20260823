package lifecycle

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Component interface{ Run(context.Context) error }
type Manager struct {
	components []Component
	mu         sync.Mutex
	started    bool
}

func (m *Manager) Add(component Component) error {
	if component == nil {
		return errors.New("nil component")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		return errors.New("manager already started")
	}
	m.components = append(m.components, component)
	return nil
}
func (m *Manager) Run(ctx context.Context) error {
	m.mu.Lock()
	m.started = true
	components := append([]Component(nil), m.components...)
	m.mu.Unlock()
	errCh := make(chan error, len(components))
	for _, component := range components {
		go func(c Component) { errCh <- c.Run(ctx) }(component)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
func Graceful(ctx context.Context, shutdown func(context.Context) error) error {
	timeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return shutdown(timeout)
}
