package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func loginToken(t *testing.T, server interface{ Handler() http.Handler }, email, password string) string {
	t.Helper()
	body := strings.NewReader(`{"email":"` + email + `","password":"` + password + `"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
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
	return payload.Token
}
func TestLotHTTPWorkflow(t *testing.T) {
	server := newServer(t)
	token := loginToken(t, server, "operator@example.com", "operator-pass")
	body := strings.NewReader(`{"Code":"ROBOT-HTTP","Name":"HTTP Runner","Model":"H1"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/lots", body)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodGet, "/api/v1/lots", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "ROBOT-HTTP") {
		t.Fatalf("list status=%d body=%s", response.Code, response.Body.String())
	}
}
func TestRoleAuthorization(t *testing.T) {
	server := newServer(t)
	operator := loginToken(t, server, "operator@example.com", "operator-pass")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/stock/consume", strings.NewReader(`{"SKU":"ACTUATOR-ARM","Quantity":1}`))
	request.Header.Set("Authorization", "Bearer "+operator)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	technician := loginToken(t, server, "technician@example.com", "technician-pass")
	request = httptest.NewRequest(http.MethodPost, "/api/v1/stock/consume", strings.NewReader(`{"SKU":"ACTUATOR-ARM","Quantity":1}`))
	request.Header.Set("Authorization", "Bearer "+technician)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
func TestInvalidJSON(t *testing.T) {
	server := newServer(t)
	token := loginToken(t, server, "operator@example.com", "operator-pass")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/lots", strings.NewReader("{"))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "invalid_json") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestAutomaticAllocationHTTPWorkflow(t *testing.T) {
	server := newServer(t)
	token := loginToken(t, server, "operator@example.com", "operator-pass")
	create := httptest.NewRequest(http.MethodPost, "/api/v1/lots", strings.NewReader(`{"Code":"AUTO-HTTP","Name":"Auto Runner","Model":"H2"}`))
	create.Header.Set("Authorization", "Bearer "+token)
	created := httptest.NewRecorder()
	server.Handler().ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	var lot struct {
		ID string `json:"ID"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &lot); err != nil {
		t.Fatal(err)
	}
	activate := httptest.NewRequest(http.MethodPost, "/api/v1/lots/"+lot.ID+"/status", strings.NewReader(`{"Status":"active"}`))
	activate.Header.Set("Authorization", "Bearer "+token)
	activated := httptest.NewRecorder()
	server.Handler().ServeHTTP(activated, activate)
	if activated.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", activated.Code, activated.Body.String())
	}
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	payload := `{"LotID":"` + lot.ID + `","Kind":"storage","IdempotencyKey":"auto-http-key","StartsAt":"` + start.Format(time.RFC3339) + `","EndsAt":"` + start.Add(time.Hour).Format(time.RFC3339) + `"}`
	allocate := httptest.NewRequest(http.MethodPost, "/api/v1/allocations/auto", strings.NewReader(payload))
	allocate.Header.Set("Authorization", "Bearer "+token)
	allocated := httptest.NewRecorder()
	server.Handler().ServeHTTP(allocated, allocate)
	if allocated.Code != http.StatusCreated || !strings.Contains(allocated.Body.String(), `"Kind":"storage"`) {
		t.Fatalf("allocate status=%d body=%s", allocated.Code, allocated.Body.String())
	}
}
