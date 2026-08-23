package reporting

func CountBy(values []string) map[string]int {
	out := map[string]int{}
	for _, value := range values {
		out[value]++
	}
	return out
}
func Top(counts map[string]int, limit int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	if limit < 1 || limit > len(keys) {
		limit = len(keys)
	}
	return keys[:limit]
}
