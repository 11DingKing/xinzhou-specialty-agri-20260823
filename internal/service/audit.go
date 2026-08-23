package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
)

type AuditService struct{ Repo repository.AuditRepository }

func (s AuditService) ForObject(ctx context.Context, typ, id string) ([]domain.AuditEvent, error) {
	if typ == "" || id == "" {
		return nil, domain.ErrInvalid
	}
	return s.Repo.ListForObject(ctx, typ, id)
}
