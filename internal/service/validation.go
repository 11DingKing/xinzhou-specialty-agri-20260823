package service

import (
	"fmt"
	"strings"
)

func validateID(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("id is required")
	}
	return nil
}
func validateRole(value string) error {
	if value != "operator" && value != "technician" {
		return fmt.Errorf("role is unsupported")
	}
	return nil
}
func validateStatus(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("status is required")
	}
	return nil
}
