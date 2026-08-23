package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type IsolationRecord struct {
	LotID, Reason, ActorID string
	At                       time.Time
}

func Isolate(lot domain.Lot, actor, reason string, at time.Time) (IsolationRecord, error) {
	if lot.Status == domain.LotRetired {
		return IsolationRecord{}, fmt.Errorf("retired lot cannot be isolated")
	}
	if actor == "" || reason == "" {
		return IsolationRecord{}, domain.ErrInvalid
	}
	return IsolationRecord{LotID: lot.ID, ActorID: actor, Reason: reason, At: at.UTC()}, nil
}
