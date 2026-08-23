package repository

import (
	"context"
	"database/sql"
	"time"
)

func DeleteExpiredSessions(ctx context.Context, database *sql.DB, now time.Time) (int64, error) {
	result, err := database.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at < ? OR revoked_at IS NOT NULL", strTime(now))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
func CountActiveSessions(ctx context.Context, database *sql.DB, now time.Time) (int, error) {
	var count int
	err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM sessions WHERE revoked_at IS NULL AND expires_at > ?", strTime(now)).Scan(&count)
	return count, err
}
