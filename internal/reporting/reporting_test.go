package reporting_test

import (
	"bytes"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/reporting"
	"testing"
	"time"
)

func TestDailyReport(t *testing.T) {
	now := time.Now().UTC()
	lots := []domain.Lot{{Status: domain.LotActive}, {Status: domain.LotQuarantined}}
	reservations := []domain.Reservation{{ID: "r", StartsAt: now, EndsAt: now.Add(time.Hour)}}
	orders := []domain.InspectionOrder{{Status: domain.InspectionOpen}}
	alerts := []domain.Alert{{Status: "open", Severity: "warning"}}
	items := []domain.StockItem{{SKU: "P", Quantity: 1, SafetyStock: 2}}
	report := reporting.Build(now, lots, reservations, orders, alerts, items)
	if report.ActiveLots != 1 || report.OpenInspection != 1 || len(report.Stock) != 1 {
		t.Fatalf("report=%+v", report)
	}
	var csv bytes.Buffer
	if err := reporting.WriteStock(&csv, report.Stock); err != nil || csv.Len() == 0 {
		t.Fatalf("csv=%q err=%v", csv.String(), err)
	}
}
func TestCalendarAndSLA(t *testing.T) {
	now := time.Now().UTC()
	items := []domain.Reservation{{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}}
	slots := reporting.FreeSlots(now, now.Add(3*time.Hour), items)
	if len(slots) != 2 {
		t.Fatalf("slots=%v", slots)
	}
	opened, closed := now, now.Add(2*time.Hour)
	sla := reporting.InspectionSLA([]domain.InspectionOrder{{OpenedAt: &opened, ClosedAt: &closed}}, time.Hour)
	if sla.Breaches != 1 {
		t.Fatalf("sla=%+v", sla)
	}
}
func TestReportingUtilities(t *testing.T) {
	if reporting.Ratio(1, 0) != 0 || reporting.Percent(1, 2) != 50 {
		t.Fatal("ratio wrong")
	}
	if reporting.Percentile([]float64{3, 1, 2}, .5) != 2 {
		t.Fatal("percentile wrong")
	}
	if reporting.LabelSeverity("critical") != "严重" {
		t.Fatal("label wrong")
	}
	if reporting.Average([]int{2, 4}) != 3 {
		t.Fatal("average wrong")
	}
}
