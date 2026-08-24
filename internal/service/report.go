package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/reporting"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"time"
)

type ReportService struct {
	Lots       repository.LotRepository
	Reservations repository.ReservationRepository
	Inspection  repository.InspectionRepository
	Alerts       repository.AlertRepository
	Stock    repository.StockRepository
}

func (s ReportService) Daily(ctx context.Context, date time.Time) (reporting.DailyReport, error) {
	lots, err := s.Lots.List(ctx, "", 100)
	if err != nil {
		return reporting.DailyReport{}, err
	}
	reservations, err := s.Reservations.List(ctx, "", "")
	if err != nil {
		return reporting.DailyReport{}, err
	}
	orders, err := s.Inspection.List(ctx, "")
	if err != nil {
		return reporting.DailyReport{}, err
	}
	alerts, err := s.Alerts.ListOpen(ctx)
	if err != nil {
		return reporting.DailyReport{}, err
	}
	items, err := s.Stock.List(ctx, false)
	if err != nil {
		return reporting.DailyReport{}, err
	}
	return reporting.Build(date, lots, reservations, orders, alerts, items), nil
}
func FilterOrders(orders []domain.InspectionOrder, status domain.InspectionStatus) []domain.InspectionOrder {
	out := []domain.InspectionOrder{}
	for _, order := range orders {
		if status == "" || order.Status == status {
			out = append(out, order)
		}
	}
	return out
}
