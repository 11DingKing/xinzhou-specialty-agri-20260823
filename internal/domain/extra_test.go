package domain_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"testing"
	"time"
)

func TestTimeRangeAndEvents(t *testing.T) {
	now := time.Now()
	r := domain.TimeRange{Start: now, End: now.Add(time.Hour)}
	if !r.Valid() || r.Duration() != time.Hour {
		t.Fatalf("range=%+v", r)
	}
	event := domain.NewEvent("lot.updated", "r1", "u1", "req", now, map[string]any{"status": "active"})
	if event.Topic != "lot.updated" || event.Payload["status"] != "active" {
		t.Fatalf("event=%+v", event)
	}
	decoded, err := domain.DecodeEvent(event.Marshal())
	if err != nil || decoded.AggregateID != "r1" {
		t.Fatalf("decoded=%+v err=%v", decoded, err)
	}
}
