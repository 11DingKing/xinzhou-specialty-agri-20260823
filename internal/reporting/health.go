package reporting

import (
	"math"
	"time"
)

type HealthPoint struct {
	At             time.Time
	Charge, Health float64
}

func AverageCharge(points []HealthPoint) float64 {
	if len(points) == 0 {
		return 0
	}
	var total float64
	for _, point := range points {
		total += point.Charge
	}
	return total / float64(len(points))
}
func Trend(points []HealthPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	first, last := points[0], points[len(points)-1]
	hours := last.At.Sub(first.At).Hours()
	if hours <= 0 {
		return 0
	}
	return math.Round((last.Health-first.Health)/hours*1000) / 1000
}
func Healthy(points []HealthPoint, minimum float64) bool { return AverageCharge(points) >= minimum }
