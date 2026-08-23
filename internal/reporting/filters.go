package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"strings"
)

func FilterLots(items []domain.Lot, status, query string) []domain.Lot {
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]domain.Lot, 0, len(items))
	for _, item := range items {
		if status != "" && string(item.Status) != status {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Code), query) && !strings.Contains(strings.ToLower(item.Name), query) {
			continue
		}
		out = append(out, item)
	}
	return out
}
func FilterAlerts(items []domain.Alert, severity string) []domain.Alert {
	out := make([]domain.Alert, 0, len(items))
	for _, item := range items {
		if severity == "" || item.Severity == severity {
			out = append(out, item)
		}
	}
	return out
}
