package operations

func Difference(left, right []string) []string {
	seen := map[string]bool{}
	for _, value := range right {
		seen[value] = true
	}
	out := []string{}
	for _, value := range left {
		if !seen[value] {
			out = append(out, value)
		}
	}
	return out
}
func Intersection(left, right []string) []string {
	seen := map[string]bool{}
	for _, value := range right {
		seen[value] = true
	}
	out := []string{}
	for _, value := range left {
		if seen[value] {
			out = append(out, value)
		}
	}
	return out
}
