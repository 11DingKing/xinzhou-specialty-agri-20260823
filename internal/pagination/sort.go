package pagination

import "sort"

type StringRows []map[string]string

func SortRows(rows StringRows, field string, desc bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		left, right := rows[i][field], rows[j][field]
		if desc {
			return left > right
		}
		return left < right
	})
}
