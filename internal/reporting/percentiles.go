package reporting

import "sort"

func Percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	sort.Float64s(copyValues)
	if p <= 0 {
		return copyValues[0]
	}
	if p >= 1 {
		return copyValues[len(copyValues)-1]
	}
	index := int(float64(len(copyValues)-1) * p)
	return copyValues[index]
}
