package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

func ReservationHours(items []domain.Reservation) float64 {
	var total time.Duration
	for _, item := range items {
		if item.EndsAt.After(item.StartsAt) {
			total += item.EndsAt.Sub(item.StartsAt)
		}
	}
	return total.Hours()
}
func CompletionRate(items []domain.Reservation) float64 {
	if len(items) == 0 {
		return 0
	}
	count := 0
	for _, item := range items {
		if item.Status == domain.ReservationCompleted {
			count++
		}
	}
	return float64(count) / float64(len(items))
}
