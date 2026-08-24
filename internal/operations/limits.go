package operations

import "fmt"

type Limits struct{ MaxLots, MaxColdpacks int }

func (l Limits) Validate(lots, coldpacks int) error {
	if l.MaxLots > 0 && lots > l.MaxLots {
		return fmt.Errorf("lot limit exceeded")
	}
	if l.MaxColdpacks > 0 && coldpacks > l.MaxColdpacks {
		return fmt.Errorf("coldpack limit exceeded")
	}
	return nil
}
func DefaultLimits() Limits { return Limits{MaxLots: 200, MaxColdpacks: 400} }
