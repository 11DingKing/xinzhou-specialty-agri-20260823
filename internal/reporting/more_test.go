package reporting_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/reporting"
	"testing"
	"time"
)

func TestUtilizationAndHealth(t *testing.T) {
	now := time.Now()
	reservations := []domain.Reservation{{StartsAt: now, EndsAt: now.Add(2 * time.Hour), Status: domain.ReservationCompleted}, {StartsAt: now, EndsAt: now.Add(time.Hour), Status: domain.ReservationCancelled}}
	if reporting.ReservationHours(reservations) != 3 {
		t.Fatal("hours wrong")
	}
	if reporting.CompletionRate(reservations) != .5 {
		t.Fatal("completion rate wrong")
	}
	points := []reporting.HealthPoint{{At: now, Charge: 50, Health: 90}, {At: now.Add(time.Hour), Charge: 70, Health: 89}}
	if reporting.AverageCharge(points) != 60 || reporting.Trend(points) != -1 {
		t.Fatal("health summary wrong")
	}
}
func TestReportSerialization(t *testing.T) {
	report := reporting.DailyReport{Date: time.Now(), LotsTotal: 2}
	raw, err := reporting.JSON(report)
	if err != nil || len(raw) == 0 {
		t.Fatalf("raw=%s err=%v", raw, err)
	}
	snapshot := reporting.Snapshot(report)
	if snapshot["lots_total"] != 2 {
		t.Fatalf("snapshot=%v", snapshot)
	}
	values := reporting.Truncate([]int{1, 2, 3}, 2)
	if len(values) != 2 {
		t.Fatalf("values=%v", values)
	}
}
