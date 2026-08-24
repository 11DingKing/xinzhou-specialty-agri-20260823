package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type LotRepository struct{ DB *sql.DB }

func scanLot(row interface{ Scan(...any) error }) (domain.Lot, error) {
	var r domain.Lot
	var created, updated string
	var coldpack, silo sql.NullString
	err := row.Scan(&r.ID, &r.Code, &r.Name, &r.Model, &r.Status, &coldpack, &silo, &r.Version, &created, &updated)
	r.ColdpackID = coldpack.String
	r.CurrentSiloID = silo.String
	r.CreatedAt = parseTime(created)
	r.UpdatedAt = parseTime(updated)
	return r, err
}
func (r LotRepository) Get(ctx context.Context, id string) (domain.Lot, error) {
	x, err := scanLot(r.DB.QueryRowContext(ctx, "SELECT id,code,name,model,status,coldpack_id,current_silo_id,version,created_at,updated_at FROM lots WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.ErrNotFound
	}
	return x, err
}
func (r LotRepository) List(ctx context.Context, status string, limit int) ([]domain.Lot, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := "SELECT id,code,name,model,status,coldpack_id,current_silo_id,version,created_at,updated_at FROM lots"
	args := []any{}
	if status != "" {
		q += " WHERE status=?"
		args = append(args, status)
	}
	q += " ORDER BY created_at DESC LIMIT ?"
	args = append(args, limit)
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Lot{}
	for rows.Next() {
		x, e := scanLot(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r LotRepository) Insert(ctx context.Context, lot domain.Lot) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO lots(id,code,name,model,status,coldpack_id,current_silo_id,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)", lot.ID, lot.Code, lot.Name, lot.Model, lot.Status, nullableString(lot.ColdpackID), nullableString(lot.CurrentSiloID), lot.Version, strTime(lot.CreatedAt), strTime(lot.UpdatedAt))
	return err
}

func (r LotRepository) InsertTx(ctx context.Context, tx *sql.Tx, lot domain.Lot) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO lots(id,code,name,model,status,coldpack_id,current_silo_id,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)", lot.ID, lot.Code, lot.Name, lot.Model, lot.Status, nullableString(lot.ColdpackID), nullableString(lot.CurrentSiloID), lot.Version, strTime(lot.CreatedAt), strTime(lot.UpdatedAt))
	return err
}
func (r LotRepository) UpdateStatus(ctx context.Context, id string, from, to domain.LotStatus, version int, at string) (domain.Lot, error) {
	result, err := r.DB.ExecContext(ctx, "UPDATE lots SET status=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?", to, at, id, from, version)
	if err != nil {
		return domain.Lot{}, err
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		return domain.Lot{}, domain.ErrConflict
	}
	return r.Get(ctx, id)
}
func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
func (r LotRepository) AssignSilo(ctx context.Context, id, silo string, version int, at string) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE lots SET current_silo_id=?,version=version+1,updated_at=? WHERE id=? AND version=?", silo, at, id, version)
	if err != nil {
		return fmt.Errorf("assign lot silo: %w", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
