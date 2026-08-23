package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type ColdpackPlan struct {
	ColdpackID                        string
	RequiredCharge, EstimatedMinutes int
}

func PlanColdpack(lot domain.Lot, coldpacks []domain.Coldpack) (ColdpackPlan, error) {
	if lot.Status != domain.LotActive {
		return ColdpackPlan{}, fmt.Errorf("lot is not active")
	}
	for _, coldpack := range coldpacks {
		if coldpack.Status == "available" && coldpack.HealthPercent >= 80 && coldpack.ChargePercent >= 30 {
			return ColdpackPlan{ColdpackID: coldpack.ID, RequiredCharge: 100 - coldpack.ChargePercent, EstimatedMinutes: (100 - coldpack.ChargePercent) * 2}, nil
		}
	}
	return ColdpackPlan{}, domain.ErrUnavailable
}
