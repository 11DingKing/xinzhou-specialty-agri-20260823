package service

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
	"strings"
)

func FilterStock(items []domain.StockItem, query string) []domain.StockItem {
	query = strings.ToLower(strings.TrimSpace(query))
	out := []domain.StockItem{}
	for _, item := range items {
		if query == "" || strings.Contains(strings.ToLower(item.SKU), query) || strings.Contains(strings.ToLower(item.Description), query) {
			out = append(out, item)
		}
	}
	return out
}
func SortStock(items []domain.StockItem, ascending bool) {
	sort.SliceStable(items, func(i, j int) bool {
		if ascending {
			return items[i].SKU < items[j].SKU
		}
		return items[i].SKU > items[j].SKU
	})
}
