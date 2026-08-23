package policy

import "github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"

type Action string

const (
	ActionRead        Action = "read"
	ActionCreate      Action = "create"
	ActionTransition  Action = "transition"
	ActionConsume     Action = "consume"
	ActionAcknowledge Action = "acknowledge"
)

func Allowed(role string, resource string, action Action) bool {
	if role != "operator" && role != "technician" {
		return false
	}
	switch resource {
	case "lots", "silos", "coldpacks", "reservations":
		return role == "operator" && (action == ActionRead || action == ActionCreate || action == ActionTransition)
	case "inspection", "stock":
		return role == "technician" && (action == ActionRead || action == ActionCreate || action == ActionTransition || action == ActionConsume)
	case "alerts":
		return action == ActionRead || action == ActionAcknowledge
	case "audit":
		return role == "operator" || role == "technician"
	default:
		return false
	}
}
func CanTransitionLot(actor domain.User, from, to domain.LotStatus) bool {
	return Allowed(actor.Role, "lots", ActionTransition) && from.CanTransition(to)
}
func CanTransitionReservation(actor domain.User, from, to domain.ReservationStatus) bool {
	return Allowed(actor.Role, "reservations", ActionTransition) && from.CanTransition(to)
}
