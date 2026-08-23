package reporting

func Sum(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}
func Average(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	return float64(Sum(values)) / float64(len(values))
}
func MinMax(values []int) (int, int) {
	if len(values) == 0 {
		return 0, 0
	}
	min, max := values[0], values[0]
	for _, value := range values[1:] {
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	return min, max
}
