package db_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"testing"
)

func TestDiagnostics(t *testing.T) {
	database := testutil.Open(t)
	stats, err := db.TableStats(context.Background(), database.SQL)
	if err != nil || len(stats) < 10 {
		t.Fatalf("stats=%v err=%v", stats, err)
	}
	if err := db.ForeignKeys(context.Background(), database.SQL); err != nil {
		t.Fatal(err)
	}
}
