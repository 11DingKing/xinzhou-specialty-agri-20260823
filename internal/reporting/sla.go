package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type SLA struct {
	Target   time.Duration
	Breaches int
	Average  time.Duration
}

func InspectionSLA(orders []domain.InspectionOrder, target time.Duration) SLA {
	var total time.Duration
	breaches := 0
	count := 0
	for _, order := range orders {
		if order.OpenedAt == nil || order.ClosedAt == nil {
			continue
		}
		duration := order.ClosedAt.Sub(*order.OpenedAt)
		total += duration
		count++
		if duration > target {
			breaches++
		}
	}
	if count == 0 {
		return SLA{Target: target}
	}
	return SLA{Target: target, Breaches: breaches, Average: total / time.Duration(count)}
}
