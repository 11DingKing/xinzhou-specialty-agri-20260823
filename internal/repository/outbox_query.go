package repository

import (
	"context"
	"database/sql"
)

func PendingOutbox(ctx context.Context, database *sql.DB) (int, error) {
	var count int
	err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox_jobs WHERE processed_at IS NULL AND terminal_at IS NULL").Scan(&count)
	return count, err
}
func PurgeOutbox(ctx context.Context, database *sql.DB, before string) (int64, error) {
	result, err := database.ExecContext(ctx, "DELETE FROM outbox_jobs WHERE processed_at IS NOT NULL AND processed_at < ?", before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
