package domain

func IDs(lots []Lot) []string {
	out := make([]string, 0, len(lots))
	for _, lot := range lots {
		out = append(out, lot.ID)
	}
	return out
}
func Codes(lots []Lot) map[string]string {
	out := map[string]string{}
	for _, lot := range lots {
		out[lot.ID] = lot.Code
	}
	return out
}
func Unique(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
