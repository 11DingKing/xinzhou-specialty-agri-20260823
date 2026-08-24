package db

import (
	"context"
	"database/sql"
	"fmt"
)

type TableStat struct {
	Name string
	Rows int
}

func TableStats(ctx context.Context, database *sql.DB) ([]TableStat, error) {
	rows, err := database.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TableStat{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		var count int
		if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM \""+name+"\"").Scan(&count); err != nil {
			return nil, fmt.Errorf("count %s: %w", name, err)
		}
		out = append(out, TableStat{Name: name, Rows: count})
	}
	return out, rows.Err()
}
func ForeignKeys(ctx context.Context, database *sql.DB) error {
	var enabled int
	if err := database.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled); err != nil {
		return err
	}
	if enabled != 1 {
		return fmt.Errorf("foreign keys are disabled")
	}
	return nil
}
