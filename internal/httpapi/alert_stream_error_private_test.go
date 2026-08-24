package httpapi_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/mattn/go-sqlite3"
)

var privateAlertDriverID atomic.Uint64

type privateAlertClock struct{ now time.Time }

func (c privateAlertClock) Now() time.Time { return c.now }

type privateAlertDriver struct{}

func (privateAlertDriver) Open(name string) (driver.Conn, error) {
	fault := strings.Contains(name, "_alert_fault=1")
	name = strings.ReplaceAll(name, "&_alert_fault=1", "")
	name = strings.ReplaceAll(name, "&_alert_fault=0", "")
	connection, err := (&sqlite3.SQLiteDriver{}).Open(name)
	if err != nil {
		return nil, err
	}
	return &privateAlertConnection{Conn: connection, fault: fault}, nil
}

type privateAlertConnection struct {
	driver.Conn
	fault bool
}

func (c *privateAlertConnection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if execer, ok := c.Conn.(driver.ExecerContext); ok {
		return execer.ExecContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

func (c *privateAlertConnection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.fault && strings.Contains(query, "FROM alerts WHERE status='open'") {
		return &privateAlertRows{}, nil
	}
	if queryer, ok := c.Conn.(driver.QueryerContext); ok {
		return queryer.QueryContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

type privateAlertRows struct{ step int }

func (*privateAlertRows) Columns() []string {
	return []string{"id", "lot_id", "kind", "severity", "message", "status", "created_at", "acknowledged_at"}
}

func (*privateAlertRows) Close() error { return nil }

func (r *privateAlertRows) Next(values []driver.Value) error {
	if r.step == 0 {
		r.step++
		values[0] = "alert-partial"
		values[1] = "lot-critical"
		values[2] = "quality"
		values[3] = "critical"
		values[4] = "cold-chain threshold exceeded"
		values[5] = "open"
		values[6] = time.Now().UTC().Format(time.RFC3339Nano)
		values[7] = nil
		return nil
	}
	if r.step == 1 {
		r.step++
		return errors.New("forced alert cursor failure")
	}
	return io.EOF
}

func openPrivateAlertDatabase(t *testing.T, fault bool) *sql.DB {
	t.Helper()
	driverName := fmt.Sprintf("private-alert-%d", privateAlertDriverID.Add(1))
	sql.Register(driverName, privateAlertDriver{})
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_alert_fault=%d", driverName, map[bool]int{false: 0, true: 1}[fault])
	database, err := sql.Open(driverName, dsn)
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	if err := db.Migrate(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	if err := db.SeedDemo(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func newPrivateAlertServer(database *sql.DB) *httpapi.Server {
	clock := privateAlertClock{now: time.Now().UTC()}
	alerts := repository.AlertRepository{DB: database}
	return httpapi.New(":0", httpapi.Services{
		Auth: service.AuthService{
			Repo:       repository.AuthRepository{DB: database},
			SessionTTL: time.Hour,
			Clock:      clock,
		},
		Alerts: service.AlertService{Repo: alerts, Clock: clock},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestAlertListReadFailureDoesNotCommitPartialSuccess(t *testing.T) {
	issueToken := func(server *httpapi.Server) string {
		login := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"operator@example.com","password":"operator-pass"}`))
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, login)
		if response.Code != http.StatusOK {
			t.Fatalf("login status=%d body=%s", response.Code, response.Body.String())
		}
		var payload struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		return payload.Token
	}
	requestAlerts := func(server *httpapi.Server, token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		return response
	}

	faultDatabase := openPrivateAlertDatabase(t, true)
	var alertsBefore int
	if err := faultDatabase.QueryRow("SELECT COUNT(*) FROM alerts").Scan(&alertsBefore); err != nil {
		t.Fatal(err)
	}
	faultServer := newPrivateAlertServer(faultDatabase)
	failure := requestAlerts(faultServer, issueToken(faultServer))
	if failure.Code != http.StatusInternalServerError {
		t.Errorf("row failure status=%d body=%s", failure.Code, failure.Body.String())
	}
	var failurePayload map[string]json.RawMessage
	if err := json.Unmarshal(failure.Body.Bytes(), &failurePayload); err != nil {
		t.Errorf("row failure returned invalid JSON: %v; body=%s", err, failure.Body.String())
	} else {
		if _, mixed := failurePayload["alerts"]; mixed {
			t.Errorf("row failure leaked a partial alerts payload: %s", failure.Body.String())
		}
		var envelope struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(failure.Body.Bytes(), &envelope); err != nil || envelope.Error.Code != "internal" {
			t.Errorf("row failure did not return the uniform error envelope: %s", failure.Body.String())
		}
	}
	var alertsAfter int
	if err := faultDatabase.QueryRow("SELECT COUNT(*) FROM alerts").Scan(&alertsAfter); err != nil {
		t.Fatal(err)
	}
	if alertsAfter != alertsBefore {
		t.Errorf("read failure changed persisted alerts: before=%d after=%d", alertsBefore, alertsAfter)
	}

	normalDatabase := openPrivateAlertDatabase(t, false)
	createdAt := time.Now().UTC().Format(time.RFC3339Nano)
	for _, id := range []string{"alert-normal-1", "alert-normal-2"} {
		if _, err := normalDatabase.Exec("INSERT INTO alerts(id,lot_id,kind,severity,message,status,created_at) VALUES(?,?,?,?,?,'open',?)", id, "lot-normal", "quality", "warning", "inspect batch", createdAt); err != nil {
			t.Fatal(err)
		}
	}
	normalServer := newPrivateAlertServer(normalDatabase)
	success := requestAlerts(normalServer, issueToken(normalServer))
	if success.Code != http.StatusOK {
		t.Fatalf("complete alert list status=%d body=%s", success.Code, success.Body.String())
	}
	var successPayload struct {
		Alerts []json.RawMessage `json:"alerts"`
	}
	if err := json.Unmarshal(success.Body.Bytes(), &successPayload); err != nil {
		t.Fatalf("complete alert list returned invalid JSON: %v; body=%s", err, success.Body.String())
	}
	if len(successPayload.Alerts) != 2 {
		t.Fatalf("complete alert list count=%d body=%s", len(successPayload.Alerts), success.Body.String())
	}
}
