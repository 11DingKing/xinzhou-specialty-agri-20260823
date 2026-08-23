package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

func ValidateLotForCooperative(lot domain.Lot) error {
	if lot.ID == "" || lot.Code == "" {
		return domain.ErrInvalid
	}
	if lot.Status == domain.LotRetired {
		return fmt.Errorf("retired lot cannot enter cooperative")
	}
	return nil
}
func ValidateResource(kind string) error {
	switch kind {
	case "storage", "charging", "inspection":
		return nil
	default:
		return fmt.Errorf("unknown resource kind")
	}
}
