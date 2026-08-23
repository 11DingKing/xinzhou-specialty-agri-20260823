package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

type cancelOnFirstNowClock struct {
	at     time.Time
	cancel context.CancelFunc
	fired  bool
}

func (c *cancelOnFirstNowClock) Now() time.Time {
	if !c.fired {
		c.fired = true
		c.cancel()
	}
	return c.at
}

func TestCancelledLoginDoesNotPersistSession(t *testing.T) {
	database := testutil.Open(t)
	now := time.Now().UTC()
	ctx, cancel := context.WithCancel(context.Background())
	clock := &cancelOnFirstNowClock{at: now, cancel: cancel}
	auth := service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: clock}

	_, token, err := auth.Login(ctx, "operator@example.com", "operator-pass")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled login err=%v", err)
	}
	if token != "" {
		t.Fatalf("cancelled login returned token %q", token)
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM sessions"); got != 0 {
		t.Fatalf("cancelled login persisted %d session(s)", got)
	}

	normal := service.AuthService{Repo: repository.AuthRepository{DB: database.SQL}, SessionTTL: time.Hour, Clock: fixedClock{at: now}}
	user, token, err := normal.Login(context.Background(), "operator@example.com", "operator-pass")
	if err != nil || token == "" {
		t.Fatalf("normal login user=%+v token=%q err=%v", user, token, err)
	}
	if authenticated, err := normal.Authenticate(context.Background(), token); err != nil || authenticated.ID != user.ID {
		t.Fatalf("normal session authentication user=%+v err=%v", authenticated, err)
	}
}
