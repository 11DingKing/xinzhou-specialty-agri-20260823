package policy

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type TransitionRecord struct {
	From, To string
	ActorID  string
}

func ValidateRecord(r TransitionRecord) error {
	if r.From == "" || r.To == "" || r.ActorID == "" {
		return fmt.Errorf("transition record is incomplete")
	}
	return nil
}
func LotTransition(from, to domain.LotStatus) error {
	return domain.EnsureTransition(string(from), string(to), from.CanTransition(to))
}
func ReservationTransition(from, to domain.ReservationStatus) error {
	return domain.EnsureTransition(string(from), string(to), from.CanTransition(to))
}
