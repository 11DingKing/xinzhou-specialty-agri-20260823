package domain_test

import (
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"testing"
	"time"
)

func TestLotTransitions(t *testing.T) {
	tests := []struct {
		name     string
		from, to domain.LotStatus
		ok       bool
	}{{"registered active", domain.LotRegistered, domain.LotActive, true}, {"registered quarantine", domain.LotRegistered, domain.LotQuarantined, true}, {"registered retired", domain.LotRegistered, domain.LotRetired, false}, {"active quarantine", domain.LotActive, domain.LotQuarantined, true}, {"active retired", domain.LotActive, domain.LotRetired, true}, {"retired active", domain.LotRetired, domain.LotActive, false}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.CanTransition(tt.to); got != tt.ok {
				t.Fatalf("transition result=%v want=%v", got, tt.ok)
			}
		})
	}
}
func TestReservationTransitions(t *testing.T) {
	valid := [][2]domain.ReservationStatus{{domain.ReservationPending, domain.ReservationConfirmed}, {domain.ReservationConfirmed, domain.ReservationActive}, {domain.ReservationActive, domain.ReservationCompleted}, {domain.ReservationPending, domain.ReservationCancelled}}
	for _, pair := range valid {
		if !pair[0].CanTransition(pair[1]) {
			t.Fatalf("expected %s -> %s", pair[0], pair[1])
		}
	}
	if domain.ReservationCompleted.CanTransition(domain.ReservationActive) {
		t.Fatal("completed reservation reopened")
	}
}
func TestInspectionTransitions(t *testing.T) {
	for _, pair := range [][2]domain.InspectionStatus{{domain.InspectionOpen, domain.InspectionDiagnosing}, {domain.InspectionDiagnosing, domain.InspectionRepairing}, {domain.InspectionRepairing, domain.InspectionReady}, {domain.InspectionReady, domain.InspectionClosed}} {
		if !pair[0].CanTransition(pair[1]) {
			t.Fatalf("expected transition %s -> %s", pair[0], pair[1])
		}
	}
}
func TestValidation(t *testing.T) {
	if err := domain.ValidateIdentity("R-1", "", "model"); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := domain.ValidatePercent(101); err == nil {
		t.Fatal("invalid percent accepted")
	}
	start := time.Now()
	if err := domain.ValidateWindow(start, start); err == nil {
		t.Fatal("empty window accepted")
	}
	if !errors.Is(domain.WrapError("x", "y", domain.ErrConflict), domain.ErrConflict) {
		t.Fatal("wrapped app error lost cause")
	}
}
func TestClonesAndCollections(t *testing.T) {
	lots := []domain.Lot{{ID: "1", Code: "R1"}, {ID: "2", Code: "R2"}}
	clone := domain.CloneLots(lots)
	clone[0].Code = "changed"
	if lots[0].Code == "changed" {
		t.Fatal("clone shared slice")
	}
	ids := domain.IDs(lots)
	if len(ids) != 2 || ids[1] != "2" {
		t.Fatalf("unexpected ids %v", ids)
	}
	unique := domain.Unique([]string{"a", "a", "b", ""})
	if len(unique) != 2 {
		t.Fatalf("unexpected unique %v", unique)
	}
}
