package policy_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/policy"
	"testing"
)

func TestTransitionsAndRecords(t *testing.T) {
	if err := policy.LotTransition(domain.LotRegistered, domain.LotActive); err != nil {
		t.Fatal(err)
	}
	if err := policy.LotTransition(domain.LotRetired, domain.LotActive); err == nil {
		t.Fatal("invalid transition accepted")
	}
	if err := policy.ValidateRecord(policy.TransitionRecord{From: "a", To: "b", ActorID: "u"}); err != nil {
		t.Fatal(err)
	}
	if err := policy.ValidateRecord(policy.TransitionRecord{}); err == nil {
		t.Fatal("empty record accepted")
	}
}
