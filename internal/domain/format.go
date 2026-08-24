package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

type ResourceRef struct{ Type, ID, Code string }

func (r ResourceRef) String() string { return fmt.Sprintf("%s/%s(%s)", r.Type, r.ID, r.Code) }
func MarshalMetadata(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
func UTC(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
func SameWindow(aStart, aEnd, bStart, bEnd time.Time) bool {
	return UTC(aStart) == UTC(bStart) && UTC(aEnd) == UTC(bEnd)
}
