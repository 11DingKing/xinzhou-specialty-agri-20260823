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

type StockService struct {
	DB     *db.DB
	Repo   repository.StockRepository
	Audit  repository.AuditRepository
	Alerts repository.AlertRepository
	Clock  domain.Clock
}

func (s StockService) Consume(ctx context.Context, actor, requestID, sku, orderID string, qty int) (domain.StockItem, error) {
	if qty <= 0 {
		return domain.StockItem{}, domain.ErrInvalid
	}
	item, err := s.Repo.GetBySKU(ctx, sku)
	if err != nil {
		return item, err
	}
	now := s.Clock.Now()
	var updated domain.StockItem
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		updated, err = s.Repo.Consume(ctx, tx, item.ID, qty, item.Version, now.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		return nil
	})
	if err == nil {
		err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
			if err = s.Repo.AddMovement(ctx, tx, domain.StockMovement{ID: uuid.NewString(), ItemID: item.ID, OrderID: orderID, ActorID: actor, Delta: -qty, Reason: "inspection consumption", CreatedAt: now}); err != nil {
				return err
			}
			return s.Audit.Append(ctx, tx, domain.AuditEvent{ID: uuid.NewString(), ActorID: actor, RequestID: requestID, ObjectType: "stock", ObjectID: item.ID, Action: "consume", Result: "success", Metadata: fmt.Sprintf(`{"sku":%q,"quantity":%d}`, sku, qty), CreatedAt: now})
		})
	}
	if err == nil && updated.Quantity < updated.SafetyStock {
		_ = s.Alerts.Create(ctx, domain.Alert{ID: uuid.NewString(), Kind: "stock_low", Severity: "warning", Message: "stock below safety stock", Status: "open", CreatedAt: &now})
	}
	return updated, err
}
