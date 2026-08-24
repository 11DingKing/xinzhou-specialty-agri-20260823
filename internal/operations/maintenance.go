package operations

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"strings"
)

type Diagnostic struct{ Code, Finding, Severity string }

func ValidateDiagnostic(d Diagnostic) error {
	if strings.TrimSpace(d.Code) == "" || strings.TrimSpace(d.Finding) == "" {
		return domain.ErrInvalid
	}
	switch d.Severity {
	case "low", "medium", "high", "critical":
		return nil
	default:
		return fmt.Errorf("invalid diagnostic severity")
	}
}
func RequiresQuarantine(d Diagnostic) bool { return d.Severity == "high" || d.Severity == "critical" }
