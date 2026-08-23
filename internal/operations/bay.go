package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type SiloAssignment struct{ SiloID, LotID string }

func AssignLot(silo domain.Silo, lot domain.Lot) (SiloAssignment, error) {
	if silo.Status != "available" {
		return SiloAssignment{}, fmt.Errorf("silo is not available")
	}
	if lot.Status != domain.LotActive {
		return SiloAssignment{}, fmt.Errorf("lot is not active")
	}
	return SiloAssignment{SiloID: silo.ID, LotID: lot.ID}, nil
}
func ReleaseLot(silo domain.Silo) error {
	if silo.CurrentLotID == "" {
		return fmt.Errorf("silo is already empty")
	}
	return nil
}
