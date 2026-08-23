package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type transitionLotView struct {
	ID      string `json:"ID"`
	Code    string `json:"Code"`
	Status  string `json:"Status"`
	Version int    `json:"Version"`
}

func createTransitionLot(t *testing.T, server interface{ Handler() http.Handler }, token, code string) transitionLotView {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/lots", strings.NewReader(`{"Code":"`+code+`","Name":"`+code+`","Model":"M1"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var lot transitionLotView
	if err := json.Unmarshal(response.Body.Bytes(), &lot); err != nil {
		t.Fatal(err)
	}
	return lot
}

func transitionLotStatus(t *testing.T, server interface{ Handler() http.Handler }, token, id, status string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/lots/"+id+"/status", strings.NewReader(`{"Status":"`+status+`"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	return response
}

func listTransitionLots(t *testing.T, server interface{ Handler() http.Handler }, token string) []transitionLotView {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/lots", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Lots []transitionLotView `json:"lots"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Lots
}

func findTransitionLot(t *testing.T, lots []transitionLotView, id string) transitionLotView {
	t.Helper()
	for _, lot := range lots {
		if lot.ID == id {
			return lot
		}
	}
	t.Fatalf("lot %s not found", id)
	return transitionLotView{}
}

func TestRetiredLotTransitionReturnsConflict(t *testing.T) {
	server := newServer(t)
	token := loginToken(t, server, "operator@example.com", "operator-pass")
	retired := createTransitionLot(t, server, token, "RETIRED-CONFLICT")
	if response := transitionLotStatus(t, server, token, retired.ID, "active"); response.Code != http.StatusOK {
		t.Fatalf("registered to active status=%d body=%s", response.Code, response.Body.String())
	}
	if response := transitionLotStatus(t, server, token, retired.ID, "retired"); response.Code != http.StatusOK {
		t.Fatalf("active to retired status=%d body=%s", response.Code, response.Body.String())
	}
	before := findTransitionLot(t, listTransitionLots(t, server, token), retired.ID)
	if before.Status != "retired" {
		t.Fatalf("before status=%s", before.Status)
	}
	response := transitionLotStatus(t, server, token, retired.ID, "active")
	if response.Code != http.StatusConflict {
		t.Fatalf("retired reactivation status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Error.Code != "invalid_transition" {
		t.Fatalf("error code=%q body=%s", payload.Error.Code, response.Body.String())
	}
	after := findTransitionLot(t, listTransitionLots(t, server, token), retired.ID)
	if after.Status != "retired" || after.Version != before.Version {
		t.Fatalf("retired lot changed: before=%+v after=%+v", before, after)
	}
	registered := createTransitionLot(t, server, token, "REGISTERED-VALID")
	response = transitionLotStatus(t, server, token, registered.ID, "active")
	if response.Code != http.StatusOK {
		t.Fatalf("registered activation status=%d body=%s", response.Code, response.Body.String())
	}
	active := findTransitionLot(t, listTransitionLots(t, server, token), registered.ID)
	if active.Status != "active" {
		t.Fatalf("registered lot did not activate: %+v", active)
	}
}
