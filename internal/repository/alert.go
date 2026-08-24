package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type AlertRepository struct{ DB *sql.DB }

func (r AlertRepository) Create(ctx context.Context, a domain.Alert) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO alerts(id,lot_id,kind,severity,message,status,created_at) VALUES(?,?,?,?,?,?,?)", a.ID, nullableString(a.LotID), a.Kind, a.Severity, a.Message, a.Status, strTimePtr(a.CreatedAt))
	return err
}
func (r AlertRepository) ListOpen(ctx context.Context) ([]domain.Alert, error) {
	out := []domain.Alert{}
	err := r.ForEachOpen(ctx, func(a domain.Alert) error {
		out = append(out, a)
		return nil
	})
	return out, err
}

func (r AlertRepository) ForEachOpen(ctx context.Context, visit func(domain.Alert) error) error {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,lot_id,kind,severity,message,status,created_at,acknowledged_at FROM alerts WHERE status='open' ORDER BY created_at DESC")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a domain.Alert
		var c, ack sql.NullString
		if err := rows.Scan(&a.ID, &a.LotID, &a.Kind, &a.Severity, &a.Message, &a.Status, &c, &ack); err != nil {
			return err
		}
		a.CreatedAt = nullableTime(c)
		a.AcknowledgedAt = nullableTime(ack)
		if err := visit(a); err != nil {
			return err
		}
	}
	return rows.Err()
}
func (r AlertRepository) Acknowledge(ctx context.Context, id string, at time.Time) error {
	res, err := r.DB.ExecContext(ctx, "UPDATE alerts SET status='acknowledged',acknowledged_at=? WHERE id=? AND status='open'", strTime(at), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}
