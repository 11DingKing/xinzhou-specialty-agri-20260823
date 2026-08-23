package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/google/uuid"
	"time"
)

type ReservationService struct {
	DB        *db.DB
	Repo      repository.ReservationRepository
	Lots      repository.LotRepository
	Silos     repository.SiloRepository
	Coldpacks repository.ColdpackRepository
	Audit     repository.AuditRepository
	Outbox    repository.OutboxRepository
	Clock     domain.Clock
}

func (s ReservationService) Create(ctx context.Context, actor, requestID, lotID, siloID, coldpackID, kind, idempotency string, start, end time.Time) (domain.Reservation, error) {
	if idempotency == "" || lotID == "" || siloID == "" || end.Before(start) || !end.After(start) {
		return domain.Reservation{}, domain.ErrInvalid
	}
	if actor == "" {
		existing, lookupErr := s.Repo.GetByIdempotency(ctx, idempotency)
		if lookupErr == nil {
			if existing.LotID != lotID || existing.SiloID != siloID || existing.ColdpackID != coldpackID || existing.Kind != kind || !existing.StartsAt.Equal(start.UTC()) || !existing.EndsAt.Equal(end.UTC()) {
				return domain.Reservation{}, domain.WrapError("idempotency_conflict", "idempotency key was already used for another reservation", domain.ErrConflict)
			}
			return existing, nil
		}
		if !errors.Is(lookupErr, domain.ErrNotFound) {
			return domain.Reservation{}, lookupErr
		}
	}
	now := s.Clock.Now()
	x := domain.Reservation{ID: uuid.NewString(), LotID: lotID, SiloID: siloID, ColdpackID: coldpackID, Kind: kind, StartsAt: start.UTC(), EndsAt: end.UTC(), Status: domain.ReservationPending, IdempotencyKey: idempotency, Version: 1, CreatedAt: now, UpdatedAt: now}
	result := x
	var deferredErr error
	var err error
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		var lotStatus string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM lots WHERE id=?", lotID).Scan(&lotStatus); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.ErrNotFound
			}
			return err
		}
		if lotStatus != string(domain.LotActive) {
			return domain.WrapError("lot_not_ready", "lot is not active", domain.ErrConflict)
		}
		var overlap int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM reservations WHERE silo_id=? AND status IN ('pending','confirmed','active') AND starts_at < ? AND ends_at > ?", siloID, end.UTC().Format(time.RFC3339Nano), start.UTC().Format(time.RFC3339Nano)).Scan(&overlap); err != nil {
			return err
		}
		if overlap > 0 {
			return domain.WrapError("silo_conflict", "silo has an overlapping reservation", domain.ErrConflict)
		}
		execResult, err := tx.ExecContext(ctx, "UPDATE silos SET status='held',version=version+1,updated_at=? WHERE id=? AND kind=? AND status='available'", now.Format(time.RFC3339Nano), siloID, kind)
		if err != nil {
			return err
		}
		rows, err := execResult.RowsAffected()
		if err != nil {
			return err
		}
		if rows != 1 {
			return domain.WrapError("silo_conflict", "silo is not available", domain.ErrConflict)
		}
		if coldpackID != "" {
			execResult, err = tx.ExecContext(ctx, "UPDATE coldpacks SET status='reserved',version=version+1,updated_at=? WHERE id=? AND status='available' AND health_percent>=70", now.Format(time.RFC3339Nano), coldpackID)
			if err != nil {
				return err
			}
			rows, err = execResult.RowsAffected()
			if err != nil {
				return err
			}
			if rows != 1 {
				return domain.WrapError("coldpack_conflict", "coldpack is not available or healthy", domain.ErrConflict)
			}
		}
		existing, lookupErr := s.Repo.GetByIdempotencyTx(ctx, tx, idempotency)
		if lookupErr == nil {
			if existing.LotID != lotID || existing.SiloID != siloID || existing.ColdpackID != coldpackID || existing.Kind != kind || !existing.StartsAt.Equal(start.UTC()) || !existing.EndsAt.Equal(end.UTC()) {
				result = existing
				deferredErr = domain.WrapError("idempotency_conflict", "idempotency key was already used for another reservation", domain.ErrConflict)
				return nil
			}
			result = existing
			return nil
		}
		if !errors.Is(lookupErr, domain.ErrNotFound) {
			return lookupErr
		}
		if err := s.Repo.Insert(ctx, tx, x); err != nil {
			return err
		}
		if err := s.Audit.Append(ctx, tx, domain.AuditEvent{ID: uuid.NewString(), ActorID: actor, RequestID: requestID, ObjectType: "reservation", ObjectID: x.ID, Action: "create", Result: "success", Metadata: fmt.Sprintf(`{"kind":%q}`, kind), CreatedAt: now}); err != nil {
			return err
		}
		return s.Outbox.Enqueue(ctx, tx, domain.OutboxJob{ID: uuid.NewString(), Topic: "reservation.created", Payload: x.ID, AvailableAt: now, CreatedAt: now})
	})
	if err != nil {
		return domain.Reservation{}, err
	}
	if deferredErr != nil {
		return domain.Reservation{}, deferredErr
	}
	return result, nil
}

func (s ReservationService) AutoAllocate(ctx context.Context, actor, requestID, lotID, kind, idempotency string, start, end time.Time) (domain.Reservation, error) {
	if kind != "storage" && kind != "charging" && kind != "inspection" {
		return domain.Reservation{}, domain.ErrInvalid
	}
	existing, err := s.Repo.GetByIdempotency(ctx, idempotency)
	if err == nil {
		if existing.LotID != lotID || existing.Kind != kind || !existing.StartsAt.Equal(start.UTC()) || !existing.EndsAt.Equal(end.UTC()) {
			return domain.Reservation{}, domain.WrapError("idempotency_conflict", "idempotency key was already used for another allocation", domain.ErrConflict)
		}
		return existing, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.Reservation{}, err
	}
	silos, err := s.Silos.ListAvailable(ctx, kind)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("list compatible silos: %w", err)
	}
	if len(silos) == 0 {
		return domain.Reservation{}, domain.WrapError("no_compatible_silo", "no compatible silo is available", domain.ErrUnavailable)
	}
	coldpackIDs := []string{""}
	if kind == "charging" {
		coldpacks, err := s.Coldpacks.ListAvailable(ctx, 70)
		if err != nil {
			return domain.Reservation{}, fmt.Errorf("list healthy coldpacks: %w", err)
		}
		if len(coldpacks) == 0 {
			return domain.Reservation{}, domain.WrapError("no_healthy_coldpack", "no healthy coldpack is available", domain.ErrUnavailable)
		}
		coldpackIDs = coldpackIDs[:0]
		for _, coldpack := range coldpacks {
			coldpackIDs = append(coldpackIDs, coldpack.ID)
		}
	}
	var conflict error
	for _, silo := range silos {
		for _, coldpackID := range coldpackIDs {
			reservation, err := s.Create(ctx, actor, requestID, lotID, silo.ID, coldpackID, kind, idempotency, start, end)
			if err == nil {
				return reservation, nil
			}
			if !errors.Is(err, domain.ErrConflict) {
				return domain.Reservation{}, err
			}
			conflict = err
		}
	}
	return domain.Reservation{}, domain.WrapError("allocation_conflict", "compatible resources were claimed concurrently", conflict)
}
func (s ReservationService) Transition(ctx context.Context, id string, to domain.ReservationStatus) (domain.Reservation, error) {
	x, err := s.find(ctx, id)
	if err != nil {
		return x, err
	}
	if !x.Status.CanTransition(to) {
		return x, domain.ErrConflict
	}
	if err := s.Repo.UpdateStatus(ctx, id, x.Status, to, x.Version, s.Clock.Now().Format(time.RFC3339Nano)); err != nil {
		return x, err
	}
	x.Status = to
	return x, nil
}
func (s ReservationService) find(ctx context.Context, id string) (domain.Reservation, error) {
	list, err := s.Repo.List(ctx, "", "")
	if err != nil {
		return domain.Reservation{}, err
	}
	for _, x := range list {
		if x.ID == id {
			return x, nil
		}
	}
	return domain.Reservation{}, domain.ErrNotFound
}
