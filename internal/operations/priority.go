package operations

func Priority(severity string) int {
	switch severity {
	case "critical":
		return 4
	case "high":
		return 3
	case "warning":
		return 2
	case "info":
		return 1
	default:
		return 0
	}
}
func Higher(left, right string) bool { return Priority(left) > Priority(right) }
