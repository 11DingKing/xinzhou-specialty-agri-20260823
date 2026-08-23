package domain

import "sort"

func SortLotsByCode(values []Lot) {
	sort.SliceStable(values, func(i, j int) bool { return values[i].Code < values[j].Code })
}
func SortReservationsByStart(values []Reservation) {
	sort.SliceStable(values, func(i, j int) bool { return values[i].StartsAt.Before(values[j].StartsAt) })
}
func SortAlertsBySeverity(values []Alert) {
	sort.SliceStable(values, func(i, j int) bool { return values[i].Severity < values[j].Severity })
}
