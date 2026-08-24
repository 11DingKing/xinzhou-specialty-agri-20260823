package domain

func IsTerminalReservation(status ReservationStatus) bool {
	return status == ReservationCompleted || status == ReservationCancelled
}
func IsTerminalInspection(status InspectionStatus) bool {
	return status == InspectionClosed || status == InspectionCancelled()
}
func IsOperationalLot(status LotStatus) bool {
	return status == LotActive || status == LotQuarantined
}
