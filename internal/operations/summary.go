package operations

import "github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"

type Summary struct{ Total, Active, Quarantined, Retired int }

func Summarize(lots []domain.Lot) Summary {
	s := Summary{Total: len(lots)}
	for _, lot := range lots {
		switch lot.Status {
		case domain.LotActive:
			s.Active++
		case domain.LotQuarantined:
			s.Quarantined++
		case domain.LotRetired:
			s.Retired++
		}
	}
	return s
}
