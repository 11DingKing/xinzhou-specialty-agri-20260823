package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type ReservationRepository struct{ DB *sql.DB }

func (r ReservationRepository) GetByIdempotency(ctx context.Context, key string) (domain.Reservation, error) {
	var x domain.Reservation
	var start, end, c, u string
	err := r.DB.QueryRowContext(ctx, "SELECT id,lot_id,silo_id,COALESCE(coldpack_id,''),kind,starts_at,ends_at,status,idempotency_key,version,created_at,updated_at FROM reservations WHERE idempotency_key=?", key).Scan(&x.ID, &x.LotID, &x.SiloID, &x.ColdpackID, &x.Kind, &start, &end, &x.Status, &x.IdempotencyKey, &x.Version, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.ErrNotFound
	}
	x.StartsAt = parseTime(start)
	x.EndsAt = parseTime(end)
	x.CreatedAt = parseTime(c)
	x.UpdatedAt = parseTime(u)
	return x, err
}
func (r ReservationRepository) GetByIdempotencyTx(ctx context.Context, tx *sql.Tx, key string) (domain.Reservation, error) {
	var x domain.Reservation
	var start, end, c, u string
	err := tx.QueryRowContext(ctx, "SELECT id,lot_id,silo_id,COALESCE(coldpack_id,''),kind,starts_at,ends_at,status,idempotency_key,version,created_at,updated_at FROM reservations WHERE idempotency_key=?", key).Scan(&x.ID, &x.LotID, &x.SiloID, &x.ColdpackID, &x.Kind, &start, &end, &x.Status, &x.IdempotencyKey, &x.Version, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.ErrNotFound
	}
	x.StartsAt = parseTime(start)
	x.EndsAt = parseTime(end)
	x.CreatedAt = parseTime(c)
	x.UpdatedAt = parseTime(u)
	return x, err
}
func (r ReservationRepository) List(ctx context.Context, lotID, status string) ([]domain.Reservation, error) {
	q := "SELECT id,lot_id,silo_id,COALESCE(coldpack_id,''),kind,starts_at,ends_at,status,idempotency_key,version,created_at,updated_at FROM reservations WHERE 1=1"
	args := []any{}
	if lotID != "" {
		q += " AND lot_id=?"
		args = append(args, lotID)
	}
	if status != "" {
		q += " AND status=?"
		args = append(args, status)
	}
	q += " ORDER BY starts_at"
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Reservation{}
	for rows.Next() {
		var x domain.Reservation
		var start, end, c, u string
		if err := rows.Scan(&x.ID, &x.LotID, &x.SiloID, &x.ColdpackID, &x.Kind, &start, &end, &x.Status, &x.IdempotencyKey, &x.Version, &c, &u); err != nil {
			return nil, err
		}
		x.StartsAt = parseTime(start)
		x.EndsAt = parseTime(end)
		x.CreatedAt = parseTime(c)
		x.UpdatedAt = parseTime(u)
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r ReservationRepository) Insert(ctx context.Context, tx *sql.Tx, x domain.Reservation) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO reservations(id,lot_id,silo_id,coldpack_id,kind,starts_at,ends_at,status,idempotency_key,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", x.ID, x.LotID, x.SiloID, nullableString(x.ColdpackID), x.Kind, strTime(x.StartsAt), strTime(x.EndsAt), x.Status, x.IdempotencyKey, x.Version, strTime(x.CreatedAt), strTime(x.UpdatedAt))
	return err
}
func (r ReservationRepository) UpdateStatus(ctx context.Context, id string, from, to domain.ReservationStatus, version int, at string) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE reservations SET status=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?", to, at, id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
