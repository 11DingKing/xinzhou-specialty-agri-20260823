package policy

import (
	"fmt"
	"time"
)

type Quota struct {
	MaxConcurrent int
	Window        time.Duration
}

func (q Quota) Validate(count int) error {
	if q.MaxConcurrent < 1 {
		return fmt.Errorf("quota must be positive")
	}
	if count >= q.MaxConcurrent {
		return fmt.Errorf("quota exhausted")
	}
	return nil
}
func DailyReservationQuota() Quota { return Quota{MaxConcurrent: 3, Window: 24 * time.Hour} }
func InspectionSiloQuota() Quota   { return Quota{MaxConcurrent: 1, Window: 0} }
