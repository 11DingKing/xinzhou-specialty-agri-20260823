package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type AuditRepository struct{ DB *sql.DB }

func (r AuditRepository) Append(ctx context.Context, tx *sql.Tx, a domain.AuditEvent) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,request_id,object_type,object_id,action,result,metadata,created_at) VALUES(?,?,?,?,?,?,?,?,?)", a.ID, nullableString(a.ActorID), a.RequestID, a.ObjectType, a.ObjectID, a.Action, a.Result, a.Metadata, strTime(a.CreatedAt))
	return err
}

func (r AuditRepository) AppendDirect(ctx context.Context, a domain.AuditEvent) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,request_id,object_type,object_id,action,result,metadata,created_at) VALUES(?,?,?,?,?,?,?,?,?)", a.ID, nullableString(a.ActorID), a.RequestID, a.ObjectType, a.ObjectID, a.Action, a.Result, a.Metadata, strTime(a.CreatedAt))
	return err
}
func (r AuditRepository) ListForObject(ctx context.Context, typ, id string) ([]domain.AuditEvent, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,COALESCE(actor_id,''),request_id,object_type,object_id,action,result,metadata,created_at FROM audit_events WHERE object_type=? AND object_id=? ORDER BY created_at", typ, id)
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
