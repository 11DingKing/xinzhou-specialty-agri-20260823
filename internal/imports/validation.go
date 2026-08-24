package imports

import (
	"fmt"
	"regexp"
)

var codePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,63}$`)

func ValidateCode(value string) error {
	if !codePattern.MatchString(value) {
		return fmt.Errorf("invalid code %q", value)
	}
	return nil
}
func ValidateRows(rows []LotRow) error {
	seen := map[string]struct{}{}
	for _, row := range rows {
		if err := ValidateCode(row.Code); err != nil {
			return err
		}
		if _, ok := seen[row.Code]; ok {
			return fmt.Errorf("duplicate code %s", row.Code)
		}
		seen[row.Code] = struct{}{}
	}
	return nil
}
