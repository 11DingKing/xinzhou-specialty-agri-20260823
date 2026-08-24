package reporting

import "github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"

type Occupancy struct{ Total, Occupied, Available, Isolated int }

func SilosOccupancy(silos []domain.Silo) Occupancy {
	o := Occupancy{Total: len(silos)}
	for _, silo := range silos {
		switch silo.Status {
		case "occupied":
			o.Occupied++
		case "available":
			o.Available++
		case "isolated":
			o.Isolated++
		}
	}
	return o
}
func (o Occupancy) Rate() float64 {
	if o.Total == 0 {
		return 0
	}
	return float64(o.Occupied) / float64(o.Total)
}
