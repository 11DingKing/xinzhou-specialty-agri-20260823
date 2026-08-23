package domain

func Max(left, right int) int {
	if left > right {
		return left
	}
	return right
}
func Min(left, right int) int {
	if left < right {
		return left
	}
	return right
}
