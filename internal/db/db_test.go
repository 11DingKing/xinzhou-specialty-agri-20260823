package db_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrationsAreIdempotent(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, database.SQL); err != nil {
		t.Fatal(err)
	}
	var versions int
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != 2 {
		t.Fatalf("versions=%d", versions)
	}
	for _, table := range []string{"users", "sessions", "lots", "coldpacks", "silos", "reservations", "inspection_orders", "stock_items", "stock_movements", "alerts", "audit_events", "outbox_jobs"} {
		var count int
		if err := database.SQL.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("missing table %s", table)
		}
	}
}
func TestTransactionRollback(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	err := database.WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO users(id,email,name,role,password_hash,created_at) VALUES('u','u@example.com','U','operator','x','now')"); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if err == nil {
		t.Fatal("expected rollback error")
	}
	if got := testutil.Count(t, database.SQL, "SELECT COUNT(*) FROM users WHERE id='u'"); got != 0 {
		t.Fatalf("rolled back rows=%d", got)
	}
}
func TestRestartRecovery(t *testing.T) {
	ctx := context.Background()
	first, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Migrate(ctx, first.SQL); err != nil {
		t.Fatal(err)
	}
	testutil.Exec(t, first.SQL, "INSERT INTO schema_migrations(version,applied_at) VALUES(99,?)", time.Now().UTC().Format(time.RFC3339Nano))
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err = db.Migrate(ctx, second.SQL); err != nil {
		t.Fatal(err)
	}
}
func TestHealthAndForeignKeys(t *testing.T) {
	database := testutil.Open(t)
	if err := database.Health(context.Background()); err != nil {
		t.Fatal(err)
	}
	var enabled int
	if err := database.SQL.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatal("foreign keys disabled")
	}
}

func TestMigrationUpgradesExistingOutboxWithoutLosingJobs(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade.db")
	database, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.SQL.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);
		INSERT INTO schema_migrations(version,applied_at) VALUES(1,'2026-08-23T00:00:00Z');
		CREATE TABLE outbox_jobs (id TEXT PRIMARY KEY, topic TEXT NOT NULL, payload TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, available_at TEXT NOT NULL, processed_at TEXT, last_error TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
		INSERT INTO outbox_jobs(id,topic,payload,available_at,created_at) VALUES('preserved','lot.ready','{}','2026-08-23T00:00:00Z','2026-08-23T00:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, database.SQL); err != nil {
		t.Fatal(err)
	}
	var versions, jobs, leaseColumns int
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM outbox_jobs WHERE id='preserved'").Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM pragma_table_info('outbox_jobs') WHERE name IN ('lease_owner','lease_until','terminal_at')").Scan(&leaseColumns); err != nil {
		t.Fatal(err)
	}
	if versions != 2 || jobs != 1 || leaseColumns != 3 {
		t.Fatalf("versions=%d jobs=%d lease_columns=%d", versions, jobs, leaseColumns)
	}
}
