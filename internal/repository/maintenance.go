package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type InspectionRepository struct{ DB *sql.DB }

func (r InspectionRepository) Get(ctx context.Context, id string) (domain.InspectionOrder, error) {
	var x domain.InspectionOrder
	var opened, updated, closed sql.NullString
	err := r.DB.QueryRowContext(ctx, "SELECT id,lot_id,technician_id,silo_id,summary,status,failure_code,version,opened_at,updated_at,closed_at FROM inspection_orders WHERE id=?", id).Scan(&x.ID, &x.LotID, &x.TechnicianID, &x.SiloID, &x.Summary, &x.Status, &x.FailureCode, &x.Version, &opened, &updated, &closed)
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.ErrNotFound
	}
	x.OpenedAt = nullableTime(opened)
	x.UpdatedAt = nullableTime(updated)
	x.ClosedAt = nullableTime(closed)
	return x, err
}
func (r InspectionRepository) List(ctx context.Context, status string) ([]domain.InspectionOrder, error) {
	q := "SELECT id,lot_id,technician_id,silo_id,summary,status,failure_code,version,opened_at,updated_at,closed_at FROM inspection_orders"
	args := []any{}
	if status != "" {
		q += " WHERE status=?"
		args = append(args, status)
	}
	q += " ORDER BY updated_at DESC"
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.InspectionOrder{}
	for rows.Next() {
		var x domain.InspectionOrder
		var a, b, c sql.NullString
		if err := rows.Scan(&x.ID, &x.LotID, &x.TechnicianID, &x.SiloID, &x.Summary, &x.Status, &x.FailureCode, &x.Version, &a, &b, &c); err != nil {
			return nil, err
		}
		x.OpenedAt = nullableTime(a)
		x.UpdatedAt = nullableTime(b)
		x.ClosedAt = nullableTime(c)
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r InspectionRepository) Insert(ctx context.Context, x domain.InspectionOrder) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO inspection_orders(id,lot_id,technician_id,silo_id,summary,status,version,opened_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", x.ID, x.LotID, x.TechnicianID, x.SiloID, x.Summary, x.Status, x.Version, strTimePtr(x.OpenedAt), strTimePtr(x.UpdatedAt))
	return err
}
func (r InspectionRepository) Transition(ctx context.Context, id string, from, to domain.InspectionStatus, version int, at string) error {
	closed := ""
	if to == domain.InspectionClosed {
		closed = at
	}
	res, err := r.DB.ExecContext(ctx, "UPDATE inspection_orders SET status=?,version=version+1,updated_at=?,closed_at=CASE WHEN ?='' THEN closed_at ELSE ? END WHERE id=? AND status=? AND version=?", to, at, closed, closed, id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
func strTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return strTime(*t)
}
