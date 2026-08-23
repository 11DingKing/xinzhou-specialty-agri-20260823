package domain

func CloneLot(value Lot) Lot { return value }
func CloneLots(values []Lot) []Lot {
	out := make([]Lot, len(values))
	copy(out, values)
	return out
}
func CloneReservations(values []Reservation) []Reservation {
	out := make([]Reservation, len(values))
	copy(out, values)
	return out
}
