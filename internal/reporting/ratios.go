package reporting

func Ratio(part, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(part) / float64(total)
}
func Percent(part, total int) float64 { return Ratio(part, total) * 100 }
