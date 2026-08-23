package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type StockRepository struct{ DB *sql.DB }

func (r StockRepository) GetBySKU(ctx context.Context, sku string) (domain.StockItem, error) {
	var x domain.StockItem
	var at string
	err := r.DB.QueryRowContext(ctx, "SELECT id,sku,description,quantity,safety_stock,version,updated_at FROM stock_items WHERE sku=?", sku).Scan(&x.ID, &x.SKU, &x.Description, &x.Quantity, &x.SafetyStock, &x.Version, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.ErrNotFound
	}
	x.UpdatedAt = parseTime(at)
	return x, err
}
func (r StockRepository) List(ctx context.Context, belowSafety bool) ([]domain.StockItem, error) {
	q := "SELECT id,sku,description,quantity,safety_stock,version,updated_at FROM stock_items"
	if belowSafety {
		q += " WHERE quantity < safety_stock"
	}
	q += " ORDER BY sku"
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.StockItem{}
	for rows.Next() {
		var x domain.StockItem
		var at string
		if err := rows.Scan(&x.ID, &x.SKU, &x.Description, &x.Quantity, &x.SafetyStock, &x.Version, &at); err != nil {
			return nil, err
		}
		x.UpdatedAt = parseTime(at)
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r StockRepository) Consume(ctx context.Context, tx *sql.Tx, itemID string, quantity, version int, at string) (domain.StockItem, error) {
	res, err := tx.ExecContext(ctx, "UPDATE stock_items SET quantity=quantity-?,version=version+1,updated_at=? WHERE id=? AND quantity>=? AND version=?", quantity, at, itemID, quantity, version)
	if err != nil {
		return domain.StockItem{}, err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.StockItem{}, domain.ErrConflict
	}
	var x domain.StockItem
	var updated string
	err = tx.QueryRowContext(ctx, "SELECT id,sku,description,quantity,safety_stock,version,updated_at FROM stock_items WHERE id=?", itemID).Scan(&x.ID, &x.SKU, &x.Description, &x.Quantity, &x.SafetyStock, &x.Version, &updated)
	x.UpdatedAt = parseTime(updated)
	return x, err
}
func (r StockRepository) AddMovement(ctx context.Context, tx *sql.Tx, m domain.StockMovement) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO stock_movements(id,item_id,order_id,actor_id,delta,reason,created_at) VALUES(?,?,?,?,?,?,?)", m.ID, m.ItemID, nullableString(m.OrderID), m.ActorID, m.Delta, m.Reason, strTime(m.CreatedAt))
	return err
}
