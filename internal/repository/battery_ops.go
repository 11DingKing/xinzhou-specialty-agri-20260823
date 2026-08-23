package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

func ChargeColdpack(ctx context.Context, tx *sql.Tx, id string, percent, version int, at string) (domain.Coldpack, error) {
	if percent < 0 || percent > 100 {
		return domain.Coldpack{}, domain.ErrInvalid
	}
	result, err := tx.ExecContext(ctx, "UPDATE coldpacks SET charge_percent=?,status=CASE WHEN ?=100 THEN 'available' ELSE 'charging' END,version=version+1,updated_at=? WHERE id=? AND version=?", percent, percent, at, id, version)
	if err != nil {
		return domain.Coldpack{}, err
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		return domain.Coldpack{}, domain.ErrConflict
	}
	var b domain.Coldpack
	var created, updated string
	err = tx.QueryRowContext(ctx, "SELECT id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at FROM coldpacks WHERE id=?", id).Scan(&b.ID, &b.Code, &b.CapacityWh, &b.ChargePercent, &b.HealthPercent, &b.Status, &b.Version, &created, &updated)
	b.CreatedAt = parseTime(created)
	b.UpdatedAt = parseTime(updated)
	return b, err
}
func RetireColdpack(ctx context.Context, database *sql.DB, id string, at string) error {
	_, err := database.ExecContext(ctx, "UPDATE coldpacks SET status='retired',updated_at=? WHERE id=? AND status!='retired'", at, id)
	return err
}
