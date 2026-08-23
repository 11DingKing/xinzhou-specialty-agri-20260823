package service

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/policy"
)

type PolicyService struct{}

func (PolicyService) Authorize(user domain.User, resource string, action policy.Action) error {
	if !policy.Allowed(user.Role, resource, action) {
		return domain.ErrForbidden
	}
	return nil
}
func (PolicyService) TransitionLot(user domain.User, from, to domain.LotStatus) error {
	if !policy.CanTransitionLot(user, from, to) {
		return domain.ErrForbidden
	}
	return nil
}
