package reporting

import (
	"encoding/json"
	"fmt"
)

func JSON(value any) ([]byte, error) { return json.Marshal(value) }
func MustJSON(value any) []byte {
	raw, err := JSON(value)
	if err != nil {
		panic(fmt.Sprintf("report json: %v", err))
	}
	return raw
}
func Snapshot(report DailyReport) map[string]any {
	return map[string]any{"date": report.Date, "lots_total": report.LotsTotal, "active_lots": report.ActiveLots, "open_alerts": report.OpenAlerts, "open_inspection": report.OpenInspection}
}
