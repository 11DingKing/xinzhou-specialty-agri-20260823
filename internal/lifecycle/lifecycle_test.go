package lifecycle_test

import (
	"context"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/lifecycle"
	"testing"
	"time"
)

type component struct{ err error }

func (c component) Run(context.Context) error { return c.err }
func TestManagerRejectsLateComponents(t *testing.T) {
	manager := &lifecycle.Manager{}
	if err := manager.Add(component{}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	_ = manager.Run(ctx)
	if err := manager.Add(component{}); err == nil {
		t.Fatal("late component accepted")
	}
}
func TestManagerPropagatesError(t *testing.T) {
	manager := &lifecycle.Manager{}
	want := errors.New("component failed")
	if err := manager.Add(component{err: want}); err != nil {
		t.Fatal(err)
	}
	if err := manager.Run(context.Background()); !errors.Is(err, want) {
		t.Fatalf("err=%v", err)
	}
}
