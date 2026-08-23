package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

func TestInspectionOpenConflictDoesNotLeaveOrder(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	var technicianID string
	if err := database.SQL.QueryRow("SELECT id FROM users WHERE email=?", "technician@example.com").Scan(&technicianID); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)", "inspection-lot", "INSPECT-LOT", "Inspection lot", "M1", "active", 1, now, now)
	var occupiedSiloID string
	if err := database.SQL.QueryRow("SELECT id FROM silos WHERE code=?", "REPAIR-A01").Scan(&occupiedSiloID); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, database.SQL, "UPDATE silos SET status=?,version=? WHERE id=?", "occupied", 7, occupiedSiloID)
	before := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM inspection_orders")
	svc := service.InspectionService{DB: database, Repo: repository.InspectionRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Clock: fixedClock{at: now}}
	if _, err := svc.Open(ctx, technicianID, "request-conflict", "inspection-lot", occupiedSiloID, "occupied bay"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("occupied silo error=%v", err)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM inspection_orders"); got != before {
		t.Fatalf("failed open left inspection order: before=%d after=%d", before, got)
	}
	var status string
	var version int
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id=?", occupiedSiloID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != "occupied" || version != 7 {
		t.Fatalf("occupied silo changed after conflict: status=%s version=%d", status, version)
	}
	var availableSiloID string
	if err := database.SQL.QueryRow("SELECT id FROM silos WHERE code=?", "STORAGE-A01").Scan(&availableSiloID); err != nil {
		t.Fatal(err)
	}
	opened, err := svc.Open(ctx, technicianID, "request-success", "inspection-lot", availableSiloID, "available bay")
	if err != nil {
		t.Fatalf("available silo open failed: %v", err)
	}
	if opened.Status != domain.InspectionOpen || testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM inspection_orders WHERE id=? AND status=?", opened.ID, domain.InspectionOpen) != 1 {
		t.Fatalf("successful open=%+v", opened)
	}
	if err := database.SQL.QueryRow("SELECT status FROM silos WHERE id=?", availableSiloID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "occupied" {
		t.Fatalf("available silo was not occupied: %s", status)
	}
}
