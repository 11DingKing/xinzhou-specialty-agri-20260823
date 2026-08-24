package httpapi_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
)

type durableLogoutClock struct{ now time.Time }

func (c durableLogoutClock) Now() time.Time { return c.now }

func durableLogoutServer(t *testing.T) (*httpapi.Server, *db.DB) {
	t.Helper()
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "logout.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Migrate(context.Background(), database.SQL); err != nil {
		t.Fatal(err)
	}
	if err := db.SeedDemo(context.Background(), database.SQL); err != nil {
		t.Fatal(err)
	}
	clock := durableLogoutClock{now: time.Now().UTC()}
	services := httpapi.Services{
		Auth:   service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: clock},
		Lots:   service.LotService{Repo: repository.LotRepository{DB: database.SQL}, Clock: clock},
		Health: database.Health,
	}
	return httpapi.New(":0", services, slog.New(slog.NewTextHandler(io.Discard, nil))), database
}

func durableLogoutLogin(t *testing.T, server *httpapi.Server) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"operator@example.com","password":"operator-pass"}`))
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Token == "" {
		t.Fatal("login returned an empty token")
	}
	return payload.Token
}

func durableLogoutRequest(server *httpapi.Server, method, path, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	return response
}

func TestLogoutWaitsForDurableRevocation(t *testing.T) {
	server, database := durableLogoutServer(t)
	blockedToken := durableLogoutLogin(t, server)
	otherToken := durableLogoutLogin(t, server)
	if _, err := database.SQL.Exec("PRAGMA journal_mode=WAL"); err != nil {
		t.Fatal(err)
	}
	locker, err := database.SQL.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec("UPDATE users SET name=name WHERE email='operator@example.com'"); err != nil {
		_ = locker.Rollback()
		t.Fatal(err)
	}
	responses := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		responses <- durableLogoutRequest(server, http.MethodPost, "/api/v1/auth/logout", blockedToken)
	}()
	select {
	case response := <-responses:
		if err := locker.Rollback(); err != nil {
			t.Fatal(err)
		}
		if response.Code == http.StatusOK {
			t.Fatalf("logout acknowledged before the session revocation committed: body=%s", response.Body.String())
		}
		t.Fatalf("logout returned before the database write was released: status=%d body=%s", response.Code, response.Body.String())
	case <-time.After(200 * time.Millisecond):
	}
	if err := locker.Rollback(); err != nil {
		t.Fatal(err)
	}
	select {
	case response := <-responses:
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "logged_out") {
			t.Fatalf("logout after releasing the writer status=%d body=%s", response.Code, response.Body.String())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("logout did not complete after the database writer was released")
	}
	var revoked sql.NullString
	if err := database.SQL.QueryRow("SELECT revoked_at FROM sessions WHERE token_hash=?", durableLogoutHash(blockedToken)).Scan(&revoked); err != nil {
		t.Fatal(err)
	}
	if !revoked.Valid {
		t.Fatal("successful logout did not persist revoked_at")
	}
	if response := durableLogoutRequest(server, http.MethodGet, "/api/v1/lots", blockedToken); response.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token status=%d body=%s", response.Code, response.Body.String())
	}
	if response := durableLogoutRequest(server, http.MethodGet, "/api/v1/lots", otherToken); response.Code != http.StatusOK {
		t.Fatalf("unrelated session status=%d body=%s", response.Code, response.Body.String())
	}
	if token := durableLogoutLogin(t, server); token == "" {
		t.Fatal("normal login returned an empty token")
	}
}

func durableLogoutHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
