package policy

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

func LotEligible(lot domain.Lot, start, end time.Time) error {
	if lot.Status != domain.LotActive {
		return fmt.Errorf("lot %s is not active", lot.Code)
	}
	if !end.After(start) {
		return fmt.Errorf("reservation window is empty")
	}
	return nil
}
func ColdpackEligible(coldpack domain.Coldpack, minimumHealth, minimumCharge int) error {
	if coldpack.Status != "available" {
		return fmt.Errorf("coldpack %s is not available", coldpack.Code)
	}
	if coldpack.HealthPercent < minimumHealth {
		return fmt.Errorf("coldpack health below minimum")
	}
	if coldpack.ChargePercent < minimumCharge {
		return fmt.Errorf("coldpack charge below minimum")
	}
	return nil
}
func SiloEligible(silo domain.Silo, kind string) error {
	if silo.Status != "available" {
		return fmt.Errorf("silo %s is not available", silo.Code)
	}
	if kind != "" && silo.Kind != kind {
		return fmt.Errorf("silo kind mismatch")
	}
	return nil
}
