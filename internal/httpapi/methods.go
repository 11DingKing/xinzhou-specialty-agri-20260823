package httpapi

import "net/http"

func methodNotAllowed(w http.ResponseWriter, methods ...string) {
	allowMethods(w, methods...)
	writeError(w, ErrMethodNotAllowed)
}

var ErrMethodNotAllowed = errorString("method not allowed")

type errorString string

func (e errorString) Error() string { return string(e) }
