package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/operations"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
)

type DispatchService struct {
	Lots repository.LotRepository
	Silos   repository.SiloRepository
}

func (s DispatchService) Plan(ctx context.Context) ([]operations.Dispatch, error) {
	lots, err := s.Lots.List(ctx, "active", 100)
	if err != nil {
		return nil, err
	}
	return operations.Rank(lots), nil
}
func (s DispatchService) Assign(ctx context.Context, dispatch operations.Dispatch, siloID string) (operations.Dispatch, error) {
	silo, err := s.Silos.Get(ctx, siloID)
	if err != nil {
		return dispatch, err
	}
	if silo.Status != "available" {
		return dispatch, fmt.Errorf("silo %s unavailable", silo.Code)
	}
	return operations.Assign(dispatch, silo)
}
