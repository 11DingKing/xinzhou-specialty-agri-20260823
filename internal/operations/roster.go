package operations

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
)

type Roster struct{ Lots []domain.Lot }

func (r Roster) Active() []domain.Lot {
	out := []domain.Lot{}
	for _, lot := range r.Lots {
		if lot.Status == domain.LotActive {
			out = append(out, lot)
		}
	}
	return out
}
func (r Roster) SortByCode() {
	sort.SliceStable(r.Lots, func(i, j int) bool { return r.Lots[i].Code < r.Lots[j].Code })
}
