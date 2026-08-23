package reporting

import "strings"

func JoinLabels(values []string) string { return strings.Join(values, "、") }
func NonEmpty(values []string) []string {
	out := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, value)
		}
	}
	return out
}
