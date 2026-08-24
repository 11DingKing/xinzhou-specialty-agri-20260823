package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

func TestLotRegistrationAuditFailureRollsBackLot(t *testing.T) {
	t.Run("audit failure leaves no durable records", func(t *testing.T) {
		database := testutil.Open(t)
		now := time.Now().UTC()
		svc := service.LotService{
			Repo:  repository.LotRepository{DB: database.SQL},
			Audit: repository.AuditRepository{DB: database.SQL},
			Clock: fixedClock{at: now},
		}
		if _, err := svc.Register(context.Background(), "missing-operator", "lot-audit-failure", "LOT-AUDIT-11", "Audit Lot", "M1"); err == nil {
			t.Fatal("registration succeeded while audit actor was invalid")
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM lots WHERE code=?", "LOT-AUDIT-11"); got != 0 {
			t.Fatalf("lot remained after audit failure: %d", got)
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE request_id=?", "lot-audit-failure"); got != 0 {
			t.Fatalf("audit row remained after failed registration: %d", got)
		}
	})

	t.Run("recovered audit storage records one lot and event", func(t *testing.T) {
		database := testutil.Open(t)
		now := time.Now().UTC()
		var actor string
		if err := database.SQL.QueryRow("SELECT id FROM users WHERE email=?", "operator@example.com").Scan(&actor); err != nil {
			t.Fatal(err)
		}
		svc := service.LotService{
			Repo:  repository.LotRepository{DB: database.SQL},
			Audit: repository.AuditRepository{DB: database.SQL},
			Clock: fixedClock{at: now},
		}
		lot, err := svc.Register(context.Background(), actor, "lot-audit-recovered", "LOT-AUDIT-RECOVERED", "Recovered Lot", "M2")
		if err != nil {
			t.Fatal(err)
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM lots WHERE code=?", lot.Code); got != 1 {
			t.Fatalf("lot count=%d", got)
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='lot' AND object_id=?", lot.ID); got != 1 {
			t.Fatalf("audit count=%d", got)
		}
		if _, err := svc.Register(context.Background(), actor, "lot-audit-recovered-retry", lot.Code, "Recovered Lot", "M2"); err == nil {
			t.Fatal("duplicate registration succeeded")
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM lots WHERE code=?", lot.Code); got != 1 {
			t.Fatalf("duplicate retry changed lot count=%d", got)
		}
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='lot' AND object_id=?", lot.ID); got != 1 {
			t.Fatalf("duplicate retry changed audit count=%d", got)
		}
	})
}
