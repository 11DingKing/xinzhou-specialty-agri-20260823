package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/google/uuid"
	"time"
)

type InspectionService struct {
	DB     *db.DB
	Repo   repository.InspectionRepository
	Lots repository.LotRepository
	Audit  repository.AuditRepository
	Clock  domain.Clock
}

func (s InspectionService) Open(ctx context.Context, actor, requestID, lotID, siloID, summary string) (domain.InspectionOrder, error) {
	if lotID == "" || siloID == "" || summary == "" {
		return domain.InspectionOrder{}, domain.ErrInvalid
	}
	now := s.Clock.Now()
	x := domain.InspectionOrder{ID: uuid.NewString(), LotID: lotID, TechnicianID: actor, SiloID: siloID, Summary: summary, Status: domain.InspectionOpen, Version: 1, OpenedAt: &now, UpdatedAt: &now}
	err := s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE silos SET status='occupied',version=version+1,updated_at=? WHERE id=? AND status='available'", now.Format(time.RFC3339Nano), siloID)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows != 1 {
			return domain.WrapError("silo_conflict", "inspection silo is not available", domain.ErrConflict)
		}
		if err := s.Repo.Insert(ctx, x); err != nil {
			return err
		}
		if err := s.Audit.Append(ctx, tx, domain.AuditEvent{ID: uuid.NewString(), ActorID: actor, RequestID: requestID, ObjectType: "inspection", ObjectID: x.ID, Action: "open", Result: "success", Metadata: fmt.Sprintf(`{"lot_id":%q}`, lotID), CreatedAt: now}); err != nil {
			return err
		}
		return nil
	})
	return x, err
}
func (s InspectionService) Transition(ctx context.Context, id string, to domain.InspectionStatus) (domain.InspectionOrder, error) {
	x, err := s.Repo.Get(ctx, id)
	if err != nil {
		return x, err
	}
	if !x.Status.CanTransition(to) {
		return x, domain.ErrConflict
	}
	if err := s.Repo.Transition(ctx, id, x.Status, to, x.Version, s.Clock.Now().Format(time.RFC3339Nano)); err != nil {
		return x, err
	}
	x.Status = to
	return x, nil
}
