package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/google/uuid"
	"strings"
	"time"
)

type LotService struct {
	Repo  repository.LotRepository
	Audit repository.AuditRepository
	Clock domain.Clock
}

func (s LotService) Register(ctx context.Context, actor, requestID, code, name, model string) (domain.Lot, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(model) == "" {
		return domain.Lot{}, domain.ErrInvalid
	}
	now := s.Clock.Now()
	x := domain.Lot{ID: uuid.NewString(), Code: strings.TrimSpace(code), Name: strings.TrimSpace(name), Model: strings.TrimSpace(model), Status: domain.LotRegistered, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.Repo.Insert(ctx, x); err != nil {
		return domain.Lot{}, err
	}
	return x, nil
}
func (s LotService) Transition(ctx context.Context, id string, to domain.LotStatus, requestID string) (domain.Lot, error) {
	x, err := s.Repo.Get(ctx, id)
	if err != nil {
		return x, err
	}
	if !x.Status.CanTransition(to) {
		appErr := domain.WrapError("invalid_transition", "lot cannot enter requested state", domain.ErrConflict)
		return x, fmt.Errorf("transition lot: %v", appErr)
	}
	return s.Repo.UpdateStatus(ctx, id, x.Status, to, x.Version, s.Clock.Now().Format(time.RFC3339Nano))
}
