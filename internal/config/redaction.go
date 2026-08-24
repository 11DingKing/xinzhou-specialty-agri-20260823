package config

import "strings"

func RedactedDatabasePath(path string) string {
	if strings.Contains(path, "://") {
		return "[configured-dsn]"
	}
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return "..." + path[i:]
	}
	return path
}
func IsProduction(c Config) bool {
	return c.DatabasePath != "./lot-cooperative.db" && c.HTTPAddr != "127.0.0.1:8080"
}
