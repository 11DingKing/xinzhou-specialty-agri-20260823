package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type Incident struct {
	ID, LotID, Severity, Summary string
	OpenedAt, ResolvedAt           *time.Time
}

func OpenIncident(lotID, severity, summary string, at time.Time) (Incident, error) {
	if lotID == "" || summary == "" {
		return Incident{}, domain.ErrInvalid
	}
	if severity != "info" && severity != "warning" && severity != "critical" {
		return Incident{}, fmt.Errorf("invalid severity")
	}
	return Incident{ID: at.Format("20060102150405.000000000"), LotID: lotID, Severity: severity, Summary: summary, OpenedAt: &at}, nil
}
func (i *Incident) Resolve(at time.Time) error {
	if i.ResolvedAt != nil {
		return fmt.Errorf("incident already resolved")
	}
	i.ResolvedAt = &at
	return nil
}
