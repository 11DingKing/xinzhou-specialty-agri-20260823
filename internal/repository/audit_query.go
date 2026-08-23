package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

func RecentAudits(ctx context.Context, database *sql.DB, limit int) ([]domain.AuditEvent, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := database.QueryContext(ctx, "SELECT id,COALESCE(actor_id,''),request_id,object_type,object_id,action,result,metadata,created_at FROM audit_events ORDER BY created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditEvent{}
	for rows.Next() {
		var a domain.AuditEvent
		var at string
		if err := rows.Scan(&a.ID, &a.ActorID, &a.RequestID, &a.ObjectType, &a.ObjectID, &a.Action, &a.Result, &a.Metadata, &at); err != nil {
			return nil, err
		}
		a.CreatedAt = parseTime(at)
		out = append(out, a)
	}
	return out, rows.Err()
}
