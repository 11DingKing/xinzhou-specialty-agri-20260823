package operations_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/operations"
	"testing"
)

func TestCapacityAndNames(t *testing.T) {
	if operations.Remaining(10, 3) != 7 || operations.Remaining(10, 11) != 0 {
		t.Fatal("remaining wrong")
	}
	if !operations.Full(10, 10) || operations.Full(0, 0) {
		t.Fatal("full wrong")
	}
	if operations.NormalizeCode(" lot-1 ") != "ROBOT-1" {
		t.Fatal("code normalization wrong")
	}
	if operations.NormalizeName("  Lot   One ") != "Lot One" {
		t.Fatal("name normalization wrong")
	}
	if operations.Priority("critical") <= operations.Priority("warning") {
		t.Fatal("priority wrong")
	}
}
