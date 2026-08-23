package security_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/security"
	"net/http/httptest"
	"testing"
)

func TestPasswordsAndTokens(t *testing.T) {
	hash, err := security.HashPassword("strong-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !security.CheckPassword(hash, "strong-pass") || security.CheckPassword(hash, "wrong") {
		t.Fatal("password check wrong")
	}
	token := security.Sign("user-1", "secret")
	value, err := security.Verify(token, "secret")
	if err != nil || value != "user-1" {
		t.Fatalf("value=%q err=%v", value, err)
	}
	if _, err := security.Verify(token, "other"); err == nil {
		t.Fatal("bad secret accepted")
	}
}
func TestRolesHeadersAndOrigin(t *testing.T) {
	if !security.RoleTechnician.CanManageInspection() || security.RoleOperator.CanManageInspection() {
		t.Fatal("role rules wrong")
	}
	request := httptest.NewRequest("GET", "http://127.0.0.1:8080/", nil)
	if !security.IsLoopback(request) {
		t.Fatal("loopback not detected")
	}
	if !security.OriginAllowed("https://cooperative.test", []string{"https://cooperative.test"}) {
		t.Fatal("origin rejected")
	}
	if !security.Equal("abc", "abc") || security.Equal("abc", "abd") {
		t.Fatal("constant equal wrong")
	}
}
