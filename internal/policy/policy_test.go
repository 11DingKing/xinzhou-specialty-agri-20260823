package policy_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/policy"
	"testing"
	"time"
)

func TestRoleAccess(t *testing.T) {
	cases := []struct {
		role, res string
		action    policy.Action
		want      bool
	}{{"operator", "lots", policy.ActionRead, true}, {"operator", "inspection", policy.ActionCreate, false}, {"technician", "inspection", policy.ActionCreate, true}, {"technician", "stock", policy.ActionConsume, true}, {"technician", "reservations", policy.ActionCreate, false}, {"guest", "alerts", policy.ActionRead, false}}
	for _, tt := range cases {
		t.Run(tt.role+tt.res, func(t *testing.T) {
			if got := policy.Allowed(tt.role, tt.res, tt.action); got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}
func TestWindows(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	window, err := policy.NewWindow(now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	other, _ := policy.NewWindow(now.Add(30*time.Minute), now.Add(2*time.Hour))
	if !window.Overlaps(other) {
		t.Fatal("overlap not detected")
	}
	if !window.Contains(now.Add(30 * time.Minute)) {
		t.Fatal("time not contained")
	}
	if _, err := policy.NewWindow(now, now.Add(25*time.Hour)); err == nil {
		t.Fatal("long window accepted")
	}
}
func TestEligibility(t *testing.T) {
	lot := domain.Lot{Code: "R1", Status: domain.LotActive}
	if err := policy.LotEligible(lot, time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	coldpack := domain.Coldpack{Code: "B1", Status: "available", HealthPercent: 90, ChargePercent: 50}
	if err := policy.ColdpackEligible(coldpack, 80, 30); err != nil {
		t.Fatal(err)
	}
	silo := domain.Silo{Code: "C1", Kind: "charging", Status: "available"}
	if err := policy.SiloEligible(silo, "storage"); err == nil {
		t.Fatal("wrong kind accepted")
	}
}
func TestQuota(t *testing.T) {
	quota := policy.DailyReservationQuota()
	if err := quota.Validate(2); err != nil {
		t.Fatal(err)
	}
	if err := quota.Validate(3); err == nil {
		t.Fatal("exhausted quota accepted")
	}
	if err := policy.Required("x", ""); err == nil {
		t.Fatal("empty required accepted")
	}
	if err := policy.Code("bad code"); err == nil {
		t.Fatal("invalid code accepted")
	}
}
