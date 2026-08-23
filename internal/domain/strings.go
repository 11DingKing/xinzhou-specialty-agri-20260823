package domain

import "strings"

func Clean(value string) string         { return strings.Join(strings.Fields(strings.TrimSpace(value)), " ") }
func EqualFold(left, right string) bool { return strings.EqualFold(Clean(left), Clean(right)) }
