package operations_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/operations"
	"testing"
)

func TestColdpackPlanAndReorder(t *testing.T) {
	lot := domain.Lot{Status: domain.LotActive}
	plan, err := operations.PlanColdpack(lot, []domain.Coldpack{{ID: "b", Status: "available", HealthPercent: 90, ChargePercent: 60}})
	if err != nil || plan.ColdpackID != "b" || plan.RequiredCharge != 40 {
		t.Fatalf("plan=%+v err=%v", plan, err)
	}
	request, err := operations.Reorder(domain.StockItem{SKU: "PART", Quantity: 1, SafetyStock: 3})
	if err != nil || request.Quantity != 5 {
		t.Fatalf("request=%+v err=%v", request, err)
	}
}
func TestChargeBandsAndSets(t *testing.T) {
	cases := map[int]string{-1: "invalid", 0: "critical", 19: "critical", 20: "low", 50: "medium", 80: "high", 101: "invalid"}
	for value, want := range cases {
		if got := operations.ChargeBand(value); got != want {
			t.Fatalf("value=%d got=%s want=%s", value, got, want)
		}
	}
	difference := operations.Difference([]string{"a", "b"}, []string{"b"})
	if len(difference) != 1 || difference[0] != "a" {
		t.Fatalf("difference=%v", difference)
	}
	intersection := operations.Intersection([]string{"a", "b"}, []string{"b", "c"})
	if len(intersection) != 1 || intersection[0] != "b" {
		t.Fatalf("intersection=%v", intersection)
	}
}
func TestChecklist(t *testing.T) {
	checklist := operations.DefaultInspectionChecklist()
	if err := checklist.Validate(); err == nil {
		t.Fatal("empty checklist accepted")
	}
	for i := range checklist.Items {
		if checklist.Items[i].Required {
			checklist.Items[i].Complete = true
		}
	}
	if err := checklist.Validate(); err != nil {
		t.Fatal(err)
	}
	order := domain.InspectionOrder{Status: domain.InspectionReady}
	if err := operations.EligibleForClose(order, checklist); err != nil {
		t.Fatal(err)
	}
}
