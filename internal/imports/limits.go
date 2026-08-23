package imports

import "fmt"

func Limit(rows []LotRow, max int) ([]LotRow, error) {
	if max < 1 {
		return nil, fmt.Errorf("max must be positive")
	}
	if len(rows) > max {
		return nil, fmt.Errorf("import contains %d rows, limit is %d", len(rows), max)
	}
	return rows, nil
}
