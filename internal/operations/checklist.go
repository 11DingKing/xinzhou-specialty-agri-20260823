package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type ChecklistItem struct {
	Code, Label string
	Required    bool
	Complete    bool
}
type Checklist struct{ Items []ChecklistItem }

func (c Checklist) Validate() error {
	for _, item := range c.Items {
		if item.Required && !item.Complete {
			return fmt.Errorf("checklist item %s is incomplete", item.Code)
		}
	}
	return nil
}
func DefaultInspectionChecklist() Checklist {
	return Checklist{Items: []ChecklistItem{{Code: "power", Label: "Power isolated", Required: true}, {Code: "diagnostic", Label: "Diagnostics captured", Required: true}, {Code: "safety", Label: "Safety inspection", Required: true}, {Code: "handoff", Label: "Operator handoff", Required: false}}}
}
func EligibleForClose(order domain.InspectionOrder, c Checklist) error {
	if order.Status != domain.InspectionReady {
		return fmt.Errorf("order is not ready")
	}
	return c.Validate()
}
