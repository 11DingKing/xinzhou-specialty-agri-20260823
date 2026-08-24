package repository

import (
	"context"
	"database/sql"
	"time"
)

func CountOpenAlerts(ctx context.Context, database *sql.DB, lotID string) (int, error) {
	q := "SELECT COUNT(*) FROM alerts WHERE status='open'"
	args := []any{}
	if lotID != "" {
		q += " AND lot_id=?"
		args = append(args, lotID)
	}
	var count int
	err := database.QueryRowContext(ctx, q, args...).Scan(&count)
	return count, err
}
func ResolveLotAlerts(ctx context.Context, database *sql.DB, lotID string, at time.Time) error {
	_, err := database.ExecContext(ctx, "UPDATE alerts SET status='resolved',acknowledged_at=? WHERE lot_id=? AND status='open'", strTime(at), lotID)
	return err
}
