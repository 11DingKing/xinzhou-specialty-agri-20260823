package worker_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/worker"
	"testing"
)

func TestQueueAndStats(t *testing.T) {
	queue := &worker.Queue[int]{}
	queue.Push(1)
	queue.Push(2)
	if value, ok := queue.Pop(); !ok || value != 1 {
		t.Fatalf("value=%d ok=%v", value, ok)
	}
	stats := &worker.Stats{}
	stats.Processed()
	stats.Failed()
	stats.Retried()
	processed, failed, retried := stats.Snapshot()
	if processed != 1 || failed != 1 || retried != 1 {
		t.Fatalf("stats=%d %d %d", processed, failed, retried)
	}
}
