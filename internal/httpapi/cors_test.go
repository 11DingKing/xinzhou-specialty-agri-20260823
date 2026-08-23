package httpapi_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	handler := httpapi.CORS([]string{"https://ops.example"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	request := httptest.NewRequest(http.MethodOptions, "/", nil)
	request.Header.Set("Origin", "https://ops.example")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "https://ops.example" {
		t.Fatalf("status=%d headers=%v", response.Code, response.Header())
	}
}
