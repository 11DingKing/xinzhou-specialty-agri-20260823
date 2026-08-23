package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
)

type AlertSummary struct {
	Severity string
	Count    int
}

func SummarizeAlerts(alerts []domain.Alert) []AlertSummary {
	counts := map[string]int{}
	for _, alert := range alerts {
		if alert.Status == "open" {
			counts[alert.Severity]++
		}
	}
	out := []AlertSummary{}
	for severity, count := range counts {
		out = append(out, AlertSummary{Severity: severity, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Severity < out[j].Severity })
	return out
}
func Critical(alerts []domain.Alert) []domain.Alert {
	out := []domain.Alert{}
	for _, alert := range alerts {
		if alert.Severity == "critical" && alert.Status == "open" {
			out = append(out, alert)
		}
	}
	return out
}
