package reporting

func Truncate[T any](values []T, limit int) []T {
	if limit < 0 {
		return nil
	}
	if limit >= len(values) {
		return values
	}
	return values[:limit]
}
