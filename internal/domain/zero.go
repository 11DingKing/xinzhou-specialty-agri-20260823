package domain

func Zero[T comparable](value T) bool { var zero T; return value == zero }
