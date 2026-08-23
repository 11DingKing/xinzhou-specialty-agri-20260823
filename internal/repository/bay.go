package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type SiloRepository struct{ DB *sql.DB }

func (r SiloRepository) Get(ctx context.Context, id string) (domain.Silo, error) {
	var b domain.Silo
	var c, u string
	var lot sql.NullString
	err := r.DB.QueryRowContext(ctx, "SELECT id,code,kind,status,capacity,current_lot_id,version,created_at,updated_at FROM silos WHERE id=?", id).Scan(&b.ID, &b.Code, &b.Kind, &b.Status, &b.Capacity, &lot, &b.Version, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return b, domain.ErrNotFound
	}
	b.CurrentLotID = lot.String
	b.CreatedAt = parseTime(c)
	b.UpdatedAt = parseTime(u)
	return b, err
}
func (r SiloRepository) ListAvailable(ctx context.Context, kind string) ([]domain.Silo, error) {
	q := "SELECT id,code,kind,status,capacity,current_lot_id,version,created_at,updated_at FROM silos WHERE status='available'"
	args := []any{}
	if kind != "" {
		q += " AND kind=?"
		args = append(args, kind)
	}
	q += " ORDER BY code"
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Silo{}
	for rows.Next() {
		var b domain.Silo
		var c, u string
		var lot sql.NullString
		if err := rows.Scan(&b.ID, &b.Code, &b.Kind, &b.Status, &b.Capacity, &lot, &b.Version, &c, &u); err != nil {
			return nil, err
		}
		b.CurrentLotID = lot.String
		b.CreatedAt = parseTime(c)
		b.UpdatedAt = parseTime(u)
		out = append(out, b)
	}
	return out, rows.Err()
}
func (r SiloRepository) Hold(ctx context.Context, id string, version int, at string) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE silos SET status='held',version=version+1,updated_at=? WHERE id=? AND status='available' AND version=?", at, id, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (r SiloRepository) Release(ctx context.Context, id string, version int, at string) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE silos SET status='available',current_lot_id=NULL,version=version+1,updated_at=? WHERE id=? AND version=?", at, id, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
