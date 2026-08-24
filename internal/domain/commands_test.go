package domain_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"testing"
	"time"
)

func TestCommands(t *testing.T) {
	if err := (domain.RegisterLotCommand{Code: "R", Name: "N", Model: "M"}).Valid(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := (domain.ReserveResourceCommand{StartsAt: now, EndsAt: now.Add(time.Hour)}).Valid(); err != nil {
		t.Fatal(err)
	}
	if err := (domain.OpenInspectionCommand{}).Valid(); err == nil {
		t.Fatal("empty command accepted")
	}
	if err := (domain.ConsumeStockCommand{SKU: "P", Quantity: 0}).Valid(); err == nil {
		t.Fatal("invalid quantity accepted")
	}
}
