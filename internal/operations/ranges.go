package operations

func ChargeBand(percent int) string {
	switch {
	case percent < 0:
		return "invalid"
	case percent < 20:
		return "critical"
	case percent < 50:
		return "low"
	case percent < 80:
		return "medium"
	case percent <= 100:
		return "high"
	default:
		return "invalid"
	}
}
