package domain

import "fmt"

type AppError struct {
	Code    string
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause == nil {
		return e.Code + ": " + e.Message
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
}
func (e *AppError) Unwrap() error             { return e.Cause }
func NewError(code, message string) *AppError { return &AppError{Code: code, Message: message} }
func WrapError(code, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, Cause: cause}
}

var (
	ErrNotFound     = NewError("not_found", "resource not found")
	ErrConflict     = NewError("conflict", "resource state conflict")
	ErrForbidden    = NewError("forbidden", "operation is not allowed for this role")
	ErrUnauthorized = NewError("unauthorized", "authentication is required")
	ErrInvalid      = NewError("invalid_request", "request is invalid")
	ErrUnavailable  = NewError("unavailable", "required resource is unavailable")
)
