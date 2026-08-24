package imports

func Deduplicate(rows []LotRow) []LotRow {
	seen := map[string]bool{}
	out := make([]LotRow, 0, len(rows))
	for _, row := range rows {
		if seen[row.Code] {
			continue
		}
		seen[row.Code] = true
		out = append(out, row)
	}
	return out
}
func Missing(existing map[string]bool, rows []LotRow) []LotRow {
	out := []LotRow{}
	for _, row := range rows {
		if !existing[row.Code] {
			out = append(out, row)
		}
	}
	return out
}
