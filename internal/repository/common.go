package repository

import (
	"database/sql"
	"time"
)

func strTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }
func nullableTime(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return nil
	}
	return &t
}
func parseTime(value string) time.Time { t, _ := time.Parse(time.RFC3339Nano, value); return t }
