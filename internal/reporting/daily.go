package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
	"time"
)

type DailyReport struct {
	Date                                                                      time.Time
	LotsTotal, ActiveLots, QuarantinedLots, OpenInspection, OpenAlerts int
	Reservations                                                              []ReservationSummary
	Stock                                                                 []StockWarning
}
type ReservationSummary struct {
	ID, LotCode, SiloCode, Status string
	Start, End                     time.Time
}
type StockWarning struct {
	SKU                   string
	Quantity, SafetyStock int
}

func Build(date time.Time, lots []domain.Lot, reservations []domain.Reservation, inspection []domain.InspectionOrder, alerts []domain.Alert, stock []domain.StockItem) DailyReport {
	report := DailyReport{Date: date.UTC(), LotsTotal: len(lots)}
	for _, lot := range lots {
		switch lot.Status {
		case domain.LotActive:
			report.ActiveLots++
		case domain.LotQuarantined:
			report.QuarantinedLots++
		}
	}
	for _, order := range inspection {
		if order.Status != domain.InspectionClosed {
			report.OpenInspection++
		}
	}
	for _, alert := range alerts {
		if alert.Status == "open" {
			report.OpenAlerts++
		}
	}
	for _, reservation := range reservations {
		report.Reservations = append(report.Reservations, ReservationSummary{ID: reservation.ID, Status: string(reservation.Status), Start: reservation.StartsAt, End: reservation.EndsAt})
	}
	for _, item := range stock {
		if item.Quantity < item.SafetyStock {
			report.Stock = append(report.Stock, StockWarning{SKU: item.SKU, Quantity: item.Quantity, SafetyStock: item.SafetyStock})
		}
	}
	sort.Slice(report.Reservations, func(i, j int) bool { return report.Reservations[i].Start.Before(report.Reservations[j].Start) })
	return report
}
