package db

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func SeedDemo(ctx context.Context, database *sql.DB) error {
	return WithTxOn(ctx, database, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		for _, user := range []struct{ email, name, role, pass string }{{"operator@example.com", "Cooperative Operator", "operator", "operator-pass"}, {"technician@example.com", "Lead Technician", "technician", "technician-pass"}} {
			hash, err := bcrypt.GenerateFromPassword([]byte(user.pass), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO users(id,email,name,role,password_hash,created_at) VALUES(?,?,?,?,?,?)", uuid.NewString(), user.email, user.name, user.role, string(hash), now); err != nil {
				return fmt.Errorf("seed user: %w", err)
			}
		}
		for _, silo := range []struct{ code, kind string }{{"STORAGE-A01", "storage"}, {"CHARGE-A01", "charging"}, {"REPAIR-A01", "inspection"}} {
			if _, err := tx.ExecContext(ctx, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)", uuid.NewString(), silo.code, silo.kind, "available", 1, 1, now, now); err != nil {
				return err
			}
		}
		for _, coldpack := range []struct {
			code                     string
			capacity, charge, health int
		}{{"BATTERY-A01", 2800, 92, 98}, {"BATTERY-A02", 2800, 74, 94}} {
			if _, err := tx.ExecContext(ctx, "INSERT INTO coldpacks(id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at) VALUES(?,?,?,?,?,'available',1,?,?)", uuid.NewString(), coldpack.code, coldpack.capacity, coldpack.charge, coldpack.health, now, now); err != nil {
				return fmt.Errorf("seed coldpack: %w", err)
			}
		}
		for _, part := range []struct {
			sku, desc        string
			quantity, safety int
		}{{"ACTUATOR-ARM", "Arm actuator", 12, 4}, {"SENSOR-LIDAR", "Lidar sensor", 8, 2}, {"SEAL-COOLING", "Cooling loop seal", 20, 6}} {
			if _, err := tx.ExecContext(ctx, "INSERT INTO stock_items(id,sku,description,quantity,safety_stock,version,updated_at) VALUES(?,?,?,?,?,?,?)", uuid.NewString(), part.sku, part.desc, part.quantity, part.safety, 1, now); err != nil {
				return err
			}
		}
		return nil
	})
}

func WithTxOn(ctx context.Context, database *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
