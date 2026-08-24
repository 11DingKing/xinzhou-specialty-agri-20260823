package operations

import "strings"

func NormalizeCode(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }
func NormalizeName(value string) string { return strings.Join(strings.Fields(value), " ") }
