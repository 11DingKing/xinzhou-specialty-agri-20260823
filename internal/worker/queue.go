package worker

import "sync"

type Queue[T any] struct {
	mu    sync.Mutex
	items []T
}

func (q *Queue[T]) Push(value T) { q.mu.Lock(); defer q.mu.Unlock(); q.items = append(q.items, value) }
func (q *Queue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	value := q.items[0]
	q.items = q.items[1:]
	return value, true
}
