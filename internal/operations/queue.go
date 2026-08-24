package operations

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sync"
)

type LotQueue struct {
	mu    sync.Mutex
	items []domain.Lot
}

func (q *LotQueue) Push(lot domain.Lot) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, lot)
}
func (q *LotQueue) Pop() (domain.Lot, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return domain.Lot{}, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}
func (q *LotQueue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.items) }
