package db_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"path/filepath"
	"testing"
)

func TestFileDatabaseSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cooperative.db")
	ctx := context.Background()
	first, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Migrate(ctx, first.SQL); err != nil {
		t.Fatal(err)
	}
	if _, err = first.SQL.Exec("INSERT INTO users(id,email,name,role,password_hash,created_at) VALUES('persist','persist@example.com','Persist','operator','x','now')"); err != nil {
		t.Fatal(err)
	}
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err = db.Migrate(ctx, second.SQL); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = second.SQL.QueryRow("SELECT COUNT(*) FROM users WHERE id='persist'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d", count)
	}
}
