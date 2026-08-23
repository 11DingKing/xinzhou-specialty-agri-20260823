package worker_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/worker"
	"testing"
	"time"
)

func TestBackoffBoundaries(t *testing.T) {
	if worker.Backoff(-1, time.Second, time.Minute) != time.Second {
		t.Fatal("negative attempt wrong")
	}
	if worker.Backoff(2, time.Second, time.Minute) != 4*time.Second {
		t.Fatal("doubling wrong")
	}
	if worker.Backoff(20, time.Second, 8*time.Second) != 8*time.Second {
		t.Fatal("max bound wrong")
	}
	if worker.ClampAttempts(-1, 5) != 0 || worker.ClampAttempts(9, 5) != 5 {
		t.Fatal("clamp wrong")
	}
}
