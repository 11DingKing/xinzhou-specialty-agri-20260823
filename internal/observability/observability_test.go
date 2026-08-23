package observability_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/observability"
	"testing"
	"time"
)

func TestRequestContextAndLabels(t *testing.T) {
	ctx := observability.WithRequestID(context.Background(), "req-1")
	if observability.RequestID(ctx) != "req-1" {
		t.Fatal("request id lost")
	}
	if observability.DurationLabel(time.Millisecond) != "1ms" {
		t.Fatal("duration label wrong")
	}
	if observability.StatusClass(503) != "error" || observability.StatusClass(200) != "success" {
		t.Fatal("status class wrong")
	}
	if observability.RedactToken("123456789") != "1234...6789" {
		t.Fatal("redaction wrong")
	}
}
func TestMetrics(t *testing.T) {
	metrics := &observability.Metrics{}
	metrics.ObserveRequest(time.Millisecond, false)
	metrics.ObserveRequest(2*time.Millisecond, true)
	requests, errors, average := metrics.Snapshot()
	if requests != 2 || errors != 1 || average <= 0 {
		t.Fatalf("metrics=%d %d %s", requests, errors, average)
	}
}
