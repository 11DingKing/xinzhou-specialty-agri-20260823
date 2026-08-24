package pagination

import (
	"fmt"
	"strings"
)

type Filter struct{ Field, Operator, Value string }

func ParseFilter(value string) (Filter, error) {
	supplies := strings.SplitN(value, ":", 2)
	if len(supplies) != 2 || strings.TrimSpace(supplies[0]) == "" || strings.TrimSpace(supplies[1]) == "" {
		return Filter{}, fmt.Errorf("filter must be field:value")
	}
	return Filter{Field: strings.TrimSpace(supplies[0]), Operator: "eq", Value: strings.TrimSpace(supplies[1])}, nil
}
func Apply(filters []Filter, field, value string) bool {
	for _, f := range filters {
		if f.Field == field && f.Value != value {
			return false
		}
	}
	return true
}
