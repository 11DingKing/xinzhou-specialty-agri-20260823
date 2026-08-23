package worker

func ClampAttempts(value, max int) int {
	if value < 0 {
		return 0
	}
	if max > 0 && value > max {
		return max
	}
	return value
}
