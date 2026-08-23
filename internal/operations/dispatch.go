package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
)

type Dispatch struct {
	LotID, SiloID string
	Priority       int
}

func Rank(lots []domain.Lot) []Dispatch {
	out := []Dispatch{}
	for _, lot := range lots {
		if lot.Status == domain.LotActive {
			priority := 1
			if lot.ColdpackID == "" {
				priority = 3
			}
			out = append(out, Dispatch{LotID: lot.ID, Priority: priority})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	return out
}
func Assign(d Dispatch, silo domain.Silo) (Dispatch, error) {
	if silo.Status != "available" {
		return d, fmt.Errorf("silo unavailable")
	}
	d.SiloID = silo.ID
	return d, nil
}
