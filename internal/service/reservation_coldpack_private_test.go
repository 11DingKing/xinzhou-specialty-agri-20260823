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

func TestReservationColdpackConflictRollsBackAllResources(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('cold-r','COLD-R','Runner','H1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('cold-silo','COLD-BAY','charging','available',1,7,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO coldpacks(id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at) VALUES('cold-pack','COLD-PACK',2800,80,55,'available',3,?,?)", now, now)
	svc := service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Coldpacks: repository.ColdpackRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: fixedClock{at: now}}
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	if _, err := svc.Create(ctx, "", "cold-request-1", "cold-r", "cold-silo", "cold-pack", "charging", "cold-idem-1", start, end); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("low-health coldpack error=%v", err)
	}
	var siloStatus, coldpackStatus string
	var siloVersion, coldpackVersion int
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id='cold-silo'").Scan(&siloStatus, &siloVersion); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT status,version FROM coldpacks WHERE id='cold-pack'").Scan(&coldpackStatus, &coldpackVersion); err != nil {
		t.Fatal(err)
	}
	if siloStatus != "available" || siloVersion != 7 || coldpackStatus != "available" || coldpackVersion != 3 {
		t.Fatalf("resources changed after conflict: silo=%s/%d coldpack=%s/%d", siloStatus, siloVersion, coldpackStatus, coldpackVersion)
	}
	for _, table := range []string{"reservations", "audit_events", "outbox_jobs"} {
		if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM "+table); got != 0 {
			t.Fatalf("%s rows after conflict=%d", table, got)
		}
	}
	testutil.Exec(t, database.SQL, "UPDATE coldpacks SET health_percent=95 WHERE id='cold-pack'")
	reservation, err := svc.Create(ctx, "", "cold-request-2", "cold-r", "cold-silo", "cold-pack", "charging", "cold-idem-2", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if reservation.SiloID != "cold-silo" || reservation.ColdpackID != "cold-pack" {
		t.Fatalf("reservation=%+v", reservation)
	}
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id='cold-silo'").Scan(&siloStatus, &siloVersion); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT status,version FROM coldpacks WHERE id='cold-pack'").Scan(&coldpackStatus, &coldpackVersion); err != nil {
		t.Fatal(err)
	}
	if siloStatus != "held" || siloVersion != 8 || coldpackStatus != "reserved" || coldpackVersion != 4 {
		t.Fatalf("successful resources=%s/%d %s/%d", siloStatus, siloVersion, coldpackStatus, coldpackVersion)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations WHERE idempotency_key='cold-idem-2'"); got != 1 {
		t.Fatalf("reservations=%d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='reservation'"); got != 1 {
		t.Fatalf("audit events=%d", got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created'"); got != 1 {
		t.Fatalf("outbox jobs=%d", got)
	}
}
