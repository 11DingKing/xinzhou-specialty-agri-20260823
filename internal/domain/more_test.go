package domain_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"testing"
)

func TestPredicatesAndBounds(t *testing.T) {
	lots := []domain.Lot{{Status: domain.LotActive}, {Status: domain.LotRetired}}
	if !domain.AnyLot(lots, func(r domain.Lot) bool { return r.Status == domain.LotActive }) {
		t.Fatal("any failed")
	}
	if domain.AllLot(lots, func(r domain.Lot) bool { return r.Status == domain.LotActive }) {
		t.Fatal("all incorrectly true")
	}
	if domain.CountLot(lots, func(r domain.Lot) bool { return r.Status == domain.LotRetired }) != 1 {
		t.Fatal("count failed")
	}
	if domain.Max(1, 2) != 2 || domain.Min(1, 2) != 1 || domain.Clamp(20, 0, 10) != 10 {
		t.Fatal("bounds wrong")
	}
}
