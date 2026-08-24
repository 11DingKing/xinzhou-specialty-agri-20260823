package domain

func AnyLot(values []Lot, fn func(Lot) bool) bool {
	for _, value := range values {
		if fn(value) {
			return true
		}
	}
	return false
}
func AllLot(values []Lot, fn func(Lot) bool) bool {
	for _, value := range values {
		if !fn(value) {
			return false
		}
	}
	return true
}
func CountLot(values []Lot, fn func(Lot) bool) int {
	count := 0
	for _, value := range values {
		if fn(value) {
			count++
		}
	}
	return count
}
