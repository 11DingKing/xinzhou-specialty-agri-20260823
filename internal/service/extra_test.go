package service_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"testing"
	"time"
)

func TestCatalogAndRetention(t *testing.T) {
	database := testutil.Open(t)
	catalog := service.CatalogService{Silos: repository.SiloRepository{DB: database.SQL}, Coldpacks: repository.ColdpackRepository{DB: database.SQL}, Stock: repository.StockRepository{DB: database.SQL}}
	silos, err := catalog.AvailableSilos(context.Background(), "")
	if err != nil || len(silos) != 3 {
		t.Fatalf("silos=%v err=%v", silos, err)
	}
	items, err := catalog.LowStock(context.Background())
	if err != nil || len(items) != 0 {
		t.Fatalf("items=%v err=%v", items, err)
	}
	retention := service.RetentionService{DB: database}
	if _, err := retention.ActiveSessions(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
}
