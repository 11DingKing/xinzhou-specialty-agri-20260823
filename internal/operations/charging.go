package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type ChargingSession struct {
	ID, LotID, ColdpackID   string
	StartedAt, FinishedAt    *time.Time
	StartPercent, EndPercent int
}

func (s ChargingSession) Progress() int {
	if s.EndPercent < s.StartPercent {
		return 0
	}
	return s.EndPercent - s.StartPercent
}
func (s ChargingSession) Complete(at time.Time) error {
	if s.FinishedAt != nil {
		return fmt.Errorf("charging session already complete")
	}
	if s.EndPercent < 100 {
		return fmt.Errorf("coldpack is not full")
	}
	s.FinishedAt = &at
	return nil
}
func ValidateCharging(lot domain.Lot, coldpack domain.Coldpack) error {
	if lot.Status != domain.LotActive {
		return fmt.Errorf("lot not active")
	}
	if coldpack.HealthPercent < 70 {
		return fmt.Errorf("coldpack health too low")
	}
	return nil
}
