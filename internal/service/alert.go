package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/google/uuid"
)

type AlertService struct {
	Repo  repository.AlertRepository
	Clock domain.Clock
}

func (s AlertService) Open(ctx context.Context, lotID, kind, severity, message string) (domain.Alert, error) {
	now := s.Clock.Now()
	x := domain.Alert{ID: uuid.NewString(), LotID: lotID, Kind: kind, Severity: severity, Message: message, Status: "open", CreatedAt: &now}
	return x, s.Repo.Create(ctx, x)
}
func (s AlertService) Acknowledge(ctx context.Context, id string) error {
	return s.Repo.Acknowledge(ctx, id, s.Clock.Now())
}
