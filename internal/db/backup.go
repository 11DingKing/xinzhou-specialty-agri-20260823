package db

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
)

func Export(ctx context.Context, database *sql.DB, w io.Writer) error {
	rows, err := database.QueryContext(ctx, "SELECT name,sql FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "-- %s\n%s;\n", name, ddl); err != nil {
			return err
		}
	}
	return rows.Err()
}
func CopyFile(ctx context.Context, src, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
