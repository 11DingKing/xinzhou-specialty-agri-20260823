package domain

import "fmt"

type LotStatus string

const (
	LotRegistered  LotStatus = "registered"
	LotActive      LotStatus = "active"
	LotQuarantined LotStatus = "quarantined"
	LotRetired     LotStatus = "retired"
)

func (s LotStatus) CanTransition(to LotStatus) bool {
	switch s {
	case LotRegistered:
		return to == LotActive || to == LotQuarantined
	case LotActive:
		return to == LotQuarantined || to == LotRetired
	case LotQuarantined:
		return to == LotActive || to == LotRetired
	case LotRetired:
		return false
	}
	return false
}

type SiloStatus string

const (
	SiloAvailable SiloStatus = "available"
	SiloHeld      SiloStatus = "held"
	SiloOccupied  SiloStatus = "occupied"
	SiloIsolated  SiloStatus = "isolated"
)

func (s SiloStatus) CanTransition(to SiloStatus) bool {
	switch s {
	case SiloAvailable:
		return to == SiloHeld || to == SiloIsolated
	case SiloHeld:
		return to == SiloOccupied || to == SiloAvailable || to == SiloIsolated
	case SiloOccupied:
		return to == SiloAvailable || to == SiloIsolated
	case SiloIsolated:
		return to == SiloAvailable
	}
	return false
}

type ReservationStatus string

const (
	ReservationPending   ReservationStatus = "pending"
	ReservationConfirmed ReservationStatus = "confirmed"
	ReservationActive    ReservationStatus = "active"
	ReservationCompleted ReservationStatus = "completed"
	ReservationCancelled ReservationStatus = "cancelled"
)

func (s ReservationStatus) CanTransition(to ReservationStatus) bool {
	switch s {
	case ReservationPending:
		return to == ReservationConfirmed || to == ReservationCancelled
	case ReservationConfirmed:
		return to == ReservationActive || to == ReservationCancelled
	case ReservationActive:
		return to == ReservationCompleted || to == ReservationCancelled
	default:
		return false
	}
}

type InspectionStatus string

const (
	InspectionOpen       InspectionStatus = "open"
	InspectionDiagnosing InspectionStatus = "diagnosing"
	InspectionRepairing  InspectionStatus = "repairing"
	InspectionReady      InspectionStatus = "ready"
	InspectionClosed     InspectionStatus = "closed"
)

func (s InspectionStatus) CanTransition(to InspectionStatus) bool {
	switch s {
	case InspectionOpen:
		return to == InspectionDiagnosing || to == InspectionCancelled()
	case InspectionDiagnosing:
		return to == InspectionRepairing || to == InspectionReady
	case InspectionRepairing:
		return to == InspectionReady || to == InspectionDiagnosing
	case InspectionReady:
		return to == InspectionClosed
	default:
		return false
	}
}
func InspectionCancelled() InspectionStatus { return "cancelled" }

func EnsureTransition(from, to string, allowed bool) error {
	if !allowed {
		return fmt.Errorf("invalid state transition %s -> %s", from, to)
	}
	return nil
}
