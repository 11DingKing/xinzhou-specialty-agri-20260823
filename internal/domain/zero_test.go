package domain_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"testing"
)

func TestZeroAndStatusHelpers(t *testing.T) {
	if !domain.Zero(0) || domain.Zero(1) {
		t.Fatal("zero helper wrong")
	}
	if !domain.IsTerminalReservation(domain.ReservationCompleted) || domain.IsTerminalReservation(domain.ReservationActive) {
		t.Fatal("reservation terminal wrong")
	}
	if !domain.IsTerminalInspection(domain.InspectionClosed) {
		t.Fatal("inspection terminal wrong")
	}
	if !domain.IsOperationalLot(domain.LotQuarantined) || domain.IsOperationalLot(domain.LotRetired) {
		t.Fatal("operational lot wrong")
	}
	if domain.LotStatusLabel(domain.LotActive) != "active" {
		t.Fatal("status label wrong")
	}
	if !domain.HasPermission("operator", domain.PermissionWrite) || domain.HasPermission("guest", domain.PermissionRead) {
		t.Fatal("permissions wrong")
	}
}
