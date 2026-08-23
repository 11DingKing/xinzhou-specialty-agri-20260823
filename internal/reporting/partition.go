package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

func ByDay(events []domain.AuditEvent) map[string][]domain.AuditEvent {
	out := map[string][]domain.AuditEvent{}
	for _, event := range events {
		key := event.CreatedAt.UTC().Format("2006-01-02")
		out[key] = append(out[key], event)
	}
	return out
}
func DayBounds(day time.Time) (time.Time, time.Time) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	return start, start.Add(24 * time.Hour)
}
