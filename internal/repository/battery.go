package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type ColdpackRepository struct{ DB *sql.DB }

func (r ColdpackRepository) Get(ctx context.Context, id string) (domain.Coldpack, error) {
	var b domain.Coldpack
	var c, u string
	err := r.DB.QueryRowContext(ctx, "SELECT id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at FROM coldpacks WHERE id=?", id).Scan(&b.ID, &b.Code, &b.CapacityWh, &b.ChargePercent, &b.HealthPercent, &b.Status, &b.Version, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return b, domain.ErrNotFound
	}
	b.CreatedAt = parseTime(c)
	b.UpdatedAt = parseTime(u)
	return b, err
}
func (r ColdpackRepository) ListAvailable(ctx context.Context, minHealth int) ([]domain.Coldpack, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at FROM coldpacks WHERE status='available' AND health_percent>=? ORDER BY charge_percent DESC", minHealth)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Coldpack{}
	for rows.Next() {
		var b domain.Coldpack
		var c, u string
		if err := rows.Scan(&b.ID, &b.Code, &b.CapacityWh, &b.ChargePercent, &b.HealthPercent, &b.Status, &b.Version, &c, &u); err != nil {
			return nil, err
		}
		b.CreatedAt = parseTime(c)
		b.UpdatedAt = parseTime(u)
		out = append(out, b)
	}
	return out, rows.Err()
}
func (r ColdpackRepository) Reserve(ctx context.Context, id string, version int, at string) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE coldpacks SET status='reserved',version=version+1,updated_at=? WHERE id=? AND status='available' AND version=?", at, id, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
