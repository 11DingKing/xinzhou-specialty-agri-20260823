package domain

func LotStatusLabel(status LotStatus) string {
	switch status {
	case LotRegistered:
		return "registered"
	case LotActive:
		return "active"
	case LotQuarantined:
		return "quarantined"
	case LotRetired:
		return "retired"
	default:
		return "unknown"
	}
}
func ReservationStatusLabel(status ReservationStatus) string { return string(status) }
