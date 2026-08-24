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

func TestReservationOutboxFailureRollsBack(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC)
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('outbox-lot','OUTBOX-LOT','Outbox Lot','M1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('outbox-silo','OUTBOX-SILO','storage','available',1,1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "CREATE TRIGGER reject_reservation_created BEFORE INSERT ON outbox_jobs WHEN NEW.topic='reservation.created' BEGIN SELECT RAISE(ABORT,'outbox unavailable'); END")

	svc := service.ReservationService{
		DB:     database,
		Repo:   repository.ReservationRepository{DB: database.SQL},
		Audit:  repository.AuditRepository{DB: database.SQL},
		Outbox: repository.OutboxRepository{DB: database.SQL},
		Clock:  fixedClock{at: now},
	}
	_, err := svc.Create(ctx, "", "request-outbox-1", "outbox-lot", "outbox-silo", "", "storage", "outbox-idempotency", start, end)
	if err == nil {
		t.Fatal("reservation succeeded while reservation.created storage was failing")
	}

	var status string
	var version int
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id='outbox-silo'").Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != "available" || version != 1 {
		t.Fatalf("silo state leaked after outbox failure: status=%s version=%d", status, version)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations WHERE idempotency_key='outbox-idempotency'"); got != 0 {
		t.Fatalf("reservation leaked after outbox failure: %d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE request_id='request-outbox-1'"); got != 0 {
		t.Fatalf("audit leaked after outbox failure: %d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created'"); got != 0 {
		t.Fatalf("outbox row leaked after failed insert: %d", got)
	}
	if _, err := svc.Repo.GetByIdempotency(ctx, "outbox-idempotency"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("failed request left an idempotent reservation: %v", err)
	}

	testutil.Exec(t, database.SQL, "DROP TRIGGER reject_reservation_created")
	reservation, err := svc.Create(ctx, "", "request-outbox-2", "outbox-lot", "outbox-silo", "", "storage", "outbox-idempotency", start, end)
	if err != nil {
		t.Fatalf("retry after outbox recovery failed: %v", err)
	}
	if reservation.ID == "" {
		t.Fatal("successful retry returned an empty reservation id")
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations WHERE idempotency_key='outbox-idempotency'"); got != 1 {
		t.Fatalf("expected one reservation after retry, got %d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='reservation' AND object_id=? AND result='success'", reservation.ID); got != 1 {
		t.Fatalf("expected one success audit after retry, got %d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created' AND payload=?", reservation.ID); got != 1 {
		t.Fatalf("expected one durable reservation.created event after retry, got %d", got)
	}
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id='outbox-silo'").Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != "held" || version != 2 {
		t.Fatalf("retry did not hold the silo exactly once: status=%s version=%d", status, version)
	}
	replayed, err := svc.Create(ctx, "", "request-outbox-3", "outbox-lot", "outbox-silo", "", "storage", "outbox-idempotency", start, end)
	if err != nil || replayed.ID != reservation.ID {
		t.Fatalf("idempotent replay mismatch: replayed=%+v err=%v", replayed, err)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created' AND payload=?", reservation.ID); got != 1 {
		t.Fatalf("idempotent replay duplicated durable event: %d", got)
	}
}
