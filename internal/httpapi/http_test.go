package httpapi_test

import (
	"encoding/json"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type clock struct{ now time.Time }

func (c clock) Now() time.Time { return c.now }
func newServer(t *testing.T) *httpapi.Server {
	database := testutil.Open(t)
	now := time.Now().UTC()
	c := clock{now: now}
	services := httpapi.Services{Auth: service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: c}, Lots: service.LotService{Repo: repository.LotRepository{DB: database.SQL}, Clock: c}, Reservations: service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: c}, Inspection: service.InspectionService{DB: database, Repo: repository.InspectionRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Clock: c}, Stock: service.StockService{DB: database, Repo: repository.StockRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Alerts: repository.AlertRepository{DB: database.SQL}, Clock: c}, Alerts: service.AlertService{Repo: repository.AlertRepository{DB: database.SQL}, Clock: c}, Health: database.Health}
	return httpapi.New(":0", services, slog.New(slog.NewTextHandler(io.Discard, nil)))
}
func TestHealthAndAuth(t *testing.T) {
	server := newServer(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, response.Code)
		}
	}
	body := strings.NewReader(`{"email":"operator@example.com","password":"operator-pass"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", response.Code, response.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["token"] == nil {
		t.Fatal("missing token")
	}
}
func TestAuthErrorsAndRequestID(t *testing.T) {
	server := newServer(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/lots", nil)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", response.Code)
	}
	if response.Header().Get("X-Request-ID") == "" {
		t.Fatal("request id missing")
	}
	if !strings.Contains(response.Body.String(), "unauthorized") {
		t.Fatalf("body=%s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), response.Header().Get("X-Request-ID")) {
		t.Fatalf("error body does not carry request id: %s", response.Body.String())
	}
}
