package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

func TestFailedStockConsumeDoesNotCreateAlert(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC)
	var technicianID string
	if err := database.SQL.QueryRowContext(ctx, "SELECT id FROM users WHERE email=?", "technician@example.com").Scan(&technicianID); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)", "alert-lot", "ALERT-LOT", "Alert lot", "X1", "active", 1, now, now)
	var siloID string
	if err := database.SQL.QueryRowContext(ctx, "SELECT id FROM silos WHERE kind='inspection' LIMIT 1").Scan(&siloID); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, database.SQL, "INSERT INTO inspection_orders(id,lot_id,technician_id,silo_id,summary,status,updated_at) VALUES(?,?,?,?,?,?,?)", "valid-order", "alert-lot", technicianID, siloID, "replace actuator", "open", now)

	svc := service.StockService{
		DB:     database,
		Repo:   repository.StockRepository{DB: database.SQL},
		Audit:  repository.AuditRepository{DB: database.SQL},
		Alerts: repository.AlertRepository{DB: database.SQL},
		Clock:  fixedClock{at: now},
	}

	var beforeQuantity, beforeVersion int
	if err := database.SQL.QueryRowContext(ctx, "SELECT quantity,version FROM stock_items WHERE sku=?", "ACTUATOR-ARM").Scan(&beforeQuantity, &beforeVersion); err != nil {
		t.Fatal(err)
	}
	beforeMovements := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM stock_movements")
	beforeAudits := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events")
	beforeAlerts := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM alerts WHERE kind='stock_low' AND status='open'")

	if _, err := svc.Consume(ctx, technicianID, "failed-consume", "ACTUATOR-ARM", "missing-order", 9); err == nil {
		t.Fatal("consume with missing inspection order unexpectedly succeeded")
	}
	var quantity, version int
	if err := database.SQL.QueryRowContext(ctx, "SELECT quantity,version FROM stock_items WHERE sku=?", "ACTUATOR-ARM").Scan(&quantity, &version); err != nil {
		t.Fatal(err)
	}
	if quantity != beforeQuantity || version != beforeVersion {
		t.Fatalf("stock changed after failed consume: quantity=%d version=%d", quantity, version)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM stock_movements"); got != beforeMovements {
		t.Fatalf("movement leaked after failed consume: before=%d after=%d", beforeMovements, got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events"); got != beforeAudits {
		t.Fatalf("audit leaked after failed consume: before=%d after=%d", beforeAudits, got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM alerts WHERE kind='stock_low' AND status='open'"); got != beforeAlerts {
		t.Fatalf("failed consume left a low-stock alert: before=%d after=%d", beforeAlerts, got)
	}

	updated, err := svc.Consume(ctx, technicianID, "successful-consume", "ACTUATOR-ARM", "valid-order", 9)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Quantity != 3 || updated.Quantity >= updated.SafetyStock {
		t.Fatalf("successful low-stock consume returned %+v", updated)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM alerts WHERE kind='stock_low' AND status='open'"); got != beforeAlerts+1 {
		t.Fatalf("successful low-stock consume created %d alerts, want %d", got, beforeAlerts+1)
	}

	if _, err := svc.Consume(ctx, technicianID, "normal-consume", "SENSOR-LIDAR", "valid-order", 1); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM alerts WHERE kind='stock_low' AND status='open'"); got != beforeAlerts+1 {
		t.Fatalf("normal-stock consume created an alert: %d", got)
	}
}

var _ domain.Clock = fixedClock{}
