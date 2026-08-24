package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
)

type ReorderRequest struct {
	SKU      string
	Quantity int
}

func Reorder(item domain.StockItem) (ReorderRequest, error) {
	if item.Quantity >= item.SafetyStock {
		return ReorderRequest{}, fmt.Errorf("item is above safety stock")
	}
	quantity := item.SafetyStock*2 - item.Quantity
	if quantity < 1 {
		quantity = 1
	}
	return ReorderRequest{SKU: item.SKU, Quantity: quantity}, nil
}
func CanConsume(item domain.StockItem, quantity int) bool {
	return quantity > 0 && item.Quantity >= quantity
}
