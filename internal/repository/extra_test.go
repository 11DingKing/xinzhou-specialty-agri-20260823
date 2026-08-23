package repository_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"testing"
	"time"
)

func TestSessionRetentionAndAuditQueries(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	count, err := repository.CountActiveSessions(ctx, database.SQL, now)
	if err != nil || count != 0 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if _, err := repository.DeleteExpiredSessions(ctx, database.SQL, now); err != nil {
		t.Fatal(err)
	}
	audits, err := repository.RecentAudits(ctx, database.SQL, 10)
	if err != nil || len(audits) != 0 {
		t.Fatalf("audits=%v err=%v", audits, err)
	}
	pending, err := repository.PendingOutbox(ctx, database.SQL)
	if err != nil || pending != 0 {
		t.Fatalf("pending=%d err=%v", pending, err)
	}
}
func TestAlertCounts(t *testing.T) {
	database := testutil.Open(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	testutil.Exec(t, database.SQL, "INSERT INTO lots(id,code,name,model,status,version,created_at,updated_at) VALUES('alert-r','ALERT-R','R','M','active',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO alerts(id,lot_id,kind,severity,message,status,created_at) VALUES('a1','alert-r','thermal','critical','hot','open',?)", now)
	count, err := repository.CountOpenAlerts(context.Background(), database.SQL, "alert-r")
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := repository.ResolveLotAlerts(context.Background(), database.SQL, "alert-r", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	count, err = repository.CountOpenAlerts(context.Background(), database.SQL, "alert-r")
	if err != nil || count != 0 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}
