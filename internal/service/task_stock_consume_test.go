package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

func TestStockConsumeRollsBackOnMovementFailure(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	var technicianID, siloID string
	if err := database.SQL.QueryRow("SELECT id FROM users WHERE email='technician@example.com'").Scan(&technicianID); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT id FROM silos WHERE kind='inspection' LIMIT 1").Scan(&siloID); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('consume-lot','CONSUME-LOT','Consume lot','M1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO inspection_orders(id,lot_id,technician_id,silo_id,summary,status,version,opened_at,updated_at) VALUES('valid-order','consume-lot',?,?,?,'open',1,?,?)", technicianID, siloID, "Routine repair", now, now)

	svc := service.StockService{DB: database, Repo: repository.StockRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Alerts: repository.AlertRepository{DB: database.SQL}, Clock: fixedClock{at: now}}
	var beforeQuantity, beforeVersion int
	if err := database.SQL.QueryRow("SELECT quantity,version FROM stock_items WHERE sku='ACTUATOR-ARM'").Scan(&beforeQuantity, &beforeVersion); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM stock_movements").Scan(new(int)); err != nil {
		t.Fatal(err)
	}
	beforeMovements := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM stock_movements")
	beforeAudits := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='stock'")
	if _, err := svc.Consume(ctx, technicianID, "invalid-request", "ACTUATOR-ARM", "missing-order", 1); err == nil {
		t.Fatal("consume with an unknown inspection order succeeded")
	}
	var afterQuantity, afterVersion int
	if err := database.SQL.QueryRow("SELECT quantity,version FROM stock_items WHERE sku='ACTUATOR-ARM'").Scan(&afterQuantity, &afterVersion); err != nil {
		t.Fatal(err)
	}
	if afterQuantity != beforeQuantity || afterVersion != beforeVersion {
		t.Fatalf("inventory changed after failed consume: quantity %d->%d version %d->%d", beforeQuantity, afterQuantity, beforeVersion, afterVersion)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM stock_movements"); got != beforeMovements {
		t.Fatalf("movement ledger changed after failed consume: %d->%d", beforeMovements, got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='stock'"); got != beforeAudits {
		t.Fatalf("stock audit changed after failed consume: %d->%d", beforeAudits, got)
	}

	if _, err := svc.Consume(ctx, technicianID, "valid-request", "SENSOR-LIDAR", "valid-order", 1); err != nil {
		t.Fatalf("valid consume failed: %v", err)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM stock_movements WHERE order_id='valid-order'"); got != 1 {
		t.Fatalf("valid consume movement count=%d, want 1", got)
	}
}
