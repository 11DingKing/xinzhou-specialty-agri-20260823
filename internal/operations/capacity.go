package operations

func Remaining(capacity, used int) int {
	if used >= capacity {
		return 0
	}
	return capacity - used
}
func Full(capacity, used int) bool { return capacity > 0 && used >= capacity }
