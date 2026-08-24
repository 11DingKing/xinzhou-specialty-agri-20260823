package policy

import (
	"fmt"
	"strings"
)

func Required(fields ...string) error {
	for _, field := range fields {
		if strings.TrimSpace(field) == "" {
			return fmt.Errorf("required field is empty")
		}
	}
	return nil
}
func Code(value string) error {
	value = strings.TrimSpace(value)
	if len(value) < 3 || len(value) > 64 {
		return fmt.Errorf("code length out of range")
	}
	for _, r := range value {
		if !(r == '-' || r == '_' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return fmt.Errorf("code contains unsupported character")
		}
	}
	return nil
}
