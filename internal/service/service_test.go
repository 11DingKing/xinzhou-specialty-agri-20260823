package service_test

import (
	"context"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"testing"
	"time"
)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }
func TestAuthLoginLogoutExpiry(t *testing.T) {
	database := testutil.Open(t)
	clock := fixedClock{at: time.Now().UTC()}
	auth := service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: clock}
	user, token, err := auth.Login(context.Background(), "operator@example.com", "operator-pass")
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "operator" || token == "" {
		t.Fatalf("user=%+v token=%q", user, token)
	}
	authenticated, err := auth.Authenticate(context.Background(), token)
	if err != nil || authenticated.ID != user.ID {
		t.Fatalf("authenticated=%+v err=%v", authenticated, err)
	}
	if err := auth.Logout(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Authenticate(context.Background(), token); err == nil {
		t.Fatal("revoked token accepted")
	}
	expired := service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Nanosecond, Clock: clock}
	_, token, err = expired.Login(context.Background(), "operator@example.com", "operator-pass")
	if err != nil {
		t.Fatal(err)
	}
	expired.Clock = fixedClock{at: clock.at.Add(time.Second)}
	if _, err = expired.Authenticate(context.Background(), token); err == nil {
		t.Fatal("expired token accepted")
	}
}
func TestLotServiceStateMachine(t *testing.T) {
	database := testutil.Open(t)
	clock := fixedClock{at: time.Now().UTC()}
	lots := repository.LotRepository{DB: database.SQL}
	svc := service.LotService{Repo: lots, Clock: clock}
	lot, err := svc.Register(context.Background(), "u", "req", "ROBOT-X", "Test Lot", "XR")
	if err != nil {
		t.Fatal(err)
	}
	lot, err = svc.Transition(context.Background(), lot.ID, domain.LotActive, "req")
	if err != nil || lot.Status != domain.LotActive {
		t.Fatalf("lot=%+v err=%v", lot, err)
	}
	if _, err = svc.Transition(context.Background(), lot.ID, domain.LotRegistered, "req"); err == nil {
		t.Fatal("invalid transition accepted")
	}
}
func TestReservationIdempotencyAndConflict(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('r1','ROBOT-R','R','M','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('silo1','STORE-R','storage','available',1,1,?,?)", now, now)
	clock := fixedClock{at: now}
	svc := service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: clock}
	reservation, err := svc.Create(ctx, "", "req", "r1", "silo1", "", "storage", "idem-1", now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	same, err := svc.Create(ctx, "", "req", "r1", "silo1", "", "storage", "idem-1", now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil || same.ID != reservation.ID {
		t.Fatalf("idempotent result=%+v err=%v", same, err)
	}
	_, err = svc.Create(ctx, "", "req", "r1", "silo1", "", "storage", "idem-2", now.Add(90*time.Minute), now.Add(3*time.Hour))
	if err == nil {
		t.Fatal("overlap accepted")
	}
}

func TestReservationRollsBackWhenAuditFails(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('rollback-r','ROLLBACK-R','R','M','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('rollback-silo','ROLLBACK-BAY','storage','available',1,1,?,?)", now, now)
	svc := service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: fixedClock{at: now}}
	_, err := svc.Create(ctx, "missing-user", "req", "rollback-r", "rollback-silo", "", "storage", "rollback-idem", now.Add(time.Hour), now.Add(2*time.Hour))
	if err == nil {
		t.Fatal("audit foreign key failure was accepted")
	}
	var status string
	if err := database.SQL.QueryRow("SELECT status FROM silos WHERE id='rollback-silo'").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "available" {
		t.Fatalf("silo state leaked after rollback: %s", status)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations WHERE idempotency_key='rollback-idem'"); got != 0 {
		t.Fatalf("reservation leaked after rollback: %d", got)
	}
}

func TestAutoAllocationClaimsCompatibleSiloAndColdpack(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('auto-r','AUTO-R','Runner','H1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('storage-silo','STORAGE-Z','storage','available',1,1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('charge-silo','CHARGE-Z','charging','available',1,1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO coldpacks(id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at) VALUES('healthy-coldpack','HEALTHY-B',2800,80,95,'available',1,?,?)", now, now)
	svc := service.ReservationService{
		DB:        database,
		Repo:      repository.ReservationRepository{DB: database.SQL},
		Silos:      repository.SiloRepository{DB: database.SQL},
		Coldpacks: repository.ColdpackRepository{DB: database.SQL},
		Audit:     repository.AuditRepository{DB: database.SQL},
		Outbox:    repository.OutboxRepository{DB: database.SQL},
		Clock:     fixedClock{at: now},
	}
	allocation, err := svc.AutoAllocate(ctx, "", "auto-request", "auto-r", "charging", "auto-idem", now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if allocation.SiloID == "" || allocation.ColdpackID == "" || allocation.Kind != "charging" {
		t.Fatalf("allocation=%+v", allocation)
	}
	var siloStatus, coldpackStatus string
	var siloKind string
	if err := database.SQL.QueryRow("SELECT kind,status FROM silos WHERE id=?", allocation.SiloID).Scan(&siloKind, &siloStatus); err != nil {
		t.Fatal(err)
	}
	var coldpackHealth int
	if err := database.SQL.QueryRow("SELECT health_percent,status FROM coldpacks WHERE id=?", allocation.ColdpackID).Scan(&coldpackHealth, &coldpackStatus); err != nil {
		t.Fatal(err)
	}
	if siloKind != "charging" || siloStatus != "held" || coldpackHealth < 70 || coldpackStatus != "reserved" {
		t.Fatalf("silo_kind=%s silo=%s health=%d coldpack=%s", siloKind, siloStatus, coldpackHealth, coldpackStatus)
	}
	replayed, err := svc.AutoAllocate(ctx, "", "auto-request-replay", "auto-r", "charging", "auto-idem", now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil || replayed.ID != allocation.ID {
		t.Fatalf("replayed=%+v err=%v", replayed, err)
	}
}

func TestReservationRejectsMismatchedIdempotentReplay(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('idem-r','IDEM-R','Runner','H1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('idem-silo','IDEM-BAY','storage','available',1,1,?,?)", now, now)
	svc := service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: fixedClock{at: now}}
	if _, err := svc.Create(ctx, "", "request-one", "idem-r", "idem-silo", "", "storage", "same-key", now.Add(time.Hour), now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, "", "request-two", "idem-r", "idem-silo", "", "storage", "same-key", now.Add(2*time.Hour), now.Add(3*time.Hour)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("mismatched replay err=%v", err)
	}
}
