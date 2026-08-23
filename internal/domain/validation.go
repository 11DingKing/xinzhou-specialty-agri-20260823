package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateIdentity(code, name, model string) error {
	for label, value := range map[string]string{"code": code, "name": name, "model": model} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", label)
		}
		if len(value) > 128 {
			return fmt.Errorf("%s is too long", label)
		}
	}
	return nil
}
func ValidatePercent(value int) error {
	if value < 0 || value > 100 {
		return fmt.Errorf("percentage outside 0..100")
	}
	return nil
}
func ValidateCapacity(value int) error {
	if value < 1 || value > 10000 {
		return fmt.Errorf("capacity outside supported range")
	}
	return nil
}
func ValidateWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("window timestamps are required")
	}
	if !end.After(start) {
		return fmt.Errorf("window end must follow start")
	}
	return nil
}
