package httpapi_test

import (
	"bytes"
	"encoding/json"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type reservationReplayClock struct{ now time.Time }

func (c reservationReplayClock) Now() time.Time { return c.now }

func TestReservationIdempotentReplayReturnsOriginal(t *testing.T) {
	database := testutil.Open(t)
	now := time.Date(2026, 8, 24, 2, 0, 0, 0, time.UTC)
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('replay-lot','REPLAY-LOT','Replay Lot','R1','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('replay-silo-a','REPLAY-A','storage','available',1,1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('replay-silo-b','REPLAY-B','storage','available',1,1,?,?)", now, now)
	clock := reservationReplayClock{now: now}
	server := httpapi.New(":0", httpapi.Services{
		Auth:         service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: clock},
		Lots:         service.LotService{Repo: repository.LotRepository{DB: database.SQL}, Clock: clock},
		Reservations: service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: clock},
		Health:       database.Health,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	loginBody := bytes.NewBufferString(`{"email":"operator@example.com","password":"operator-pass"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", loginBody)
	loginReq.Header.Set("Content-Type", "application/json")
	loginRes := httptest.NewRecorder()
	server.Handler().ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", loginRes.Code, loginRes.Body.String())
	}
	var login struct{ Token string }
	if err := json.Unmarshal(loginRes.Body.Bytes(), &login); err != nil || login.Token == "" {
		t.Fatalf("login payload=%s err=%v", loginRes.Body.String(), err)
	}

	start := now.Add(time.Hour).Format(time.RFC3339)
	end := now.Add(2 * time.Hour).Format(time.RFC3339)
	body := []byte(`{"LotID":"replay-lot","SiloID":"replay-silo-a","Kind":"storage","IdempotencyKey":"idem-replay-007","StartsAt":"` + start + `","EndsAt":"` + end + `"}`)
	post := func(payload []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/reservations", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+login.Token)
		res := httptest.NewRecorder()
		server.Handler().ServeHTTP(res, req)
		return res
	}
	first := post(body)
	if first.Code != http.StatusCreated {
		t.Fatalf("first reservation status=%d body=%s", first.Code, first.Body.String())
	}
	var original domain.Reservation
	if err := json.Unmarshal(first.Body.Bytes(), &original); err != nil || original.ID == "" {
		t.Fatalf("first reservation=%s err=%v", first.Body.String(), err)
	}
	reservationsBefore := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations")
	auditBefore := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='reservation'")
	outboxBefore := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created'")

	replay := post(body)
	if replay.Code != http.StatusCreated {
		t.Fatalf("identical replay status=%d body=%s", replay.Code, replay.Body.String())
	}
	var replayed domain.Reservation
	if err := json.Unmarshal(replay.Body.Bytes(), &replayed); err != nil || replayed.ID != original.ID {
		t.Fatalf("replayed=%s err=%v original=%s", replay.Body.String(), err, original.ID)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM reservations"); got != reservationsBefore {
		t.Fatalf("replay created reservation: before=%d after=%d", reservationsBefore, got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM audit_events WHERE object_type='reservation'"); got != auditBefore {
		t.Fatalf("replay created audit event: before=%d after=%d", auditBefore, got)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM outbox_jobs WHERE topic='reservation.created'"); got != outboxBefore {
		t.Fatalf("replay created outbox job: before=%d after=%d", outboxBefore, got)
	}

	conflicting := []byte(`{"LotID":"replay-lot","SiloID":"replay-silo-b","Kind":"storage","IdempotencyKey":"idem-replay-007","StartsAt":"` + start + `","EndsAt":"` + end + `"}`)
	conflict := post(conflicting)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("conflicting replay status=%d body=%s", conflict.Code, conflict.Body.String())
	}
	var errorBody struct{ Error struct{ Code string } }
	if err := json.Unmarshal(conflict.Body.Bytes(), &errorBody); err != nil || errorBody.Error.Code != "idempotency_conflict" {
		t.Fatalf("conflicting replay body=%s err=%v", conflict.Body.String(), err)
	}
	var status string
	var version int
	if err := database.SQL.QueryRow("SELECT status,version FROM silos WHERE id='replay-silo-b'").Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != "available" || version != 1 {
		t.Fatalf("conflicting replay changed new silo: status=%s version=%d", status, version)
	}
}
