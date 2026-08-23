package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
)

type CatalogService struct {
	Silos      repository.SiloRepository
	Coldpacks repository.ColdpackRepository
	Stock repository.StockRepository
}

func (s CatalogService) AvailableSilos(ctx context.Context, kind string) ([]domain.Silo, error) {
	return s.Silos.ListAvailable(ctx, kind)
}
func (s CatalogService) AvailableColdpacks(ctx context.Context, minHealth int) ([]domain.Coldpack, error) {
	return s.Coldpacks.ListAvailable(ctx, minHealth)
}
func (s CatalogService) LowStock(ctx context.Context) ([]domain.StockItem, error) {
	return s.Stock.List(ctx, true)
}
