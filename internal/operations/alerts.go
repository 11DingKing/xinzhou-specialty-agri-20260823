package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

func AlertForLot(lot domain.Lot, kind, message string) domain.Alert {
	return domain.Alert{LotID: lot.ID, Kind: kind, Severity: "warning", Message: message, Status: "open"}
}
func ValidateAlert(alert domain.Alert) error {
	if alert.LotID == "" || alert.Kind == "" || alert.Message == "" {
		return domain.ErrInvalid
	}
	if alert.Severity != "info" && alert.Severity != "warning" && alert.Severity != "critical" {
		return fmt.Errorf("invalid severity")
	}
	return nil
}
