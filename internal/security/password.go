package security

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPassword = errors.New("invalid password")

func HashPassword(value string) (string, error) {
	if len(value) < 8 {
		return "", ErrInvalidPassword
	}
	raw, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
	return string(raw), err
}
func CheckPassword(hash, value string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(value)) == nil
}
