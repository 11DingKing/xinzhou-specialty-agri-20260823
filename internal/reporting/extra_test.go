package reporting_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/reporting"
	"testing"
	"time"
)

func TestOccupancyAndAlerts(t *testing.T) {
	occupancy := reporting.SilosOccupancy([]domain.Silo{{Status: "occupied"}, {Status: "available"}, {Status: "isolated"}})
	if occupancy.Rate() != 1.0/3.0 {
		t.Fatalf("occupancy=%+v", occupancy)
	}
	alerts := reporting.SummarizeAlerts([]domain.Alert{{Status: "open", Severity: "critical"}, {Status: "open", Severity: "warning"}, {Status: "acknowledged", Severity: "critical"}})
	if len(alerts) != 2 {
		t.Fatalf("alerts=%v", alerts)
	}
	if len(reporting.Critical([]domain.Alert{{Status: "open", Severity: "critical"}})) != 1 {
		t.Fatal("critical filter wrong")
	}
}
func TestTimelinePartition(t *testing.T) {
	now := time.Now().UTC()
	events := []domain.AuditEvent{{CreatedAt: now, Action: "a", ObjectType: "lot", ObjectID: "1"}, {CreatedAt: now.Add(time.Hour), Action: "b", ObjectType: "silo", ObjectID: "2"}}
	timeline := reporting.Timeline(events)
	if len(timeline) != 2 || timeline[0].Action != "a" {
		t.Fatalf("timeline=%v", timeline)
	}
	days := reporting.ByDay(events)
	if len(days) != 1 {
		t.Fatalf("days=%v", days)
	}
}
