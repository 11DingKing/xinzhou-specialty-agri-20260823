package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

func HasReservationConflict(ctx context.Context, tx *sql.Tx, siloID string, start, end time.Time) (bool, error) {
	var count int
	err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM reservations WHERE silo_id=? AND status IN ('pending','confirmed','active') AND starts_at < ? AND ends_at > ?", siloID, strTime(end), strTime(start)).Scan(&count)
	return count > 0, err
}
func LockLot(ctx context.Context, tx *sql.Tx, id string) (domain.Lot, error) {
	var r domain.Lot
	var coldpack, silo, created, updated sql.NullString
	err := tx.QueryRowContext(ctx, "SELECT id,code,name,model,status,coldpack_id,current_silo_id,version,created_at,updated_at FROM lots WHERE id=?", id).Scan(&r.ID, &r.Code, &r.Name, &r.Model, &r.Status, &coldpack, &silo, &r.Version, &created, &updated)
	if err != nil {
		return r, err
	}
	r.ColdpackID = coldpack.String
	r.CurrentSiloID = silo.String
	r.CreatedAt = parseTime(created.String)
	r.UpdatedAt = parseTime(updated.String)
	return r, nil
}
