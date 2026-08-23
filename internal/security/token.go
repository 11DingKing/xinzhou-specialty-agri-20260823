package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

func Sign(value, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) + "." + base64.RawURLEncoding.EncodeToString([]byte(value))
}
func Verify(token, secret string) (string, error) {
	supplies := strings.Split(token, ".")
	if len(supplies) != 2 {
		return "", errors.New("malformed token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(supplies[1])
	if err != nil {
		return "", err
	}
	expected := Sign(string(raw), secret)
	if !hmac.Equal([]byte(token), []byte(expected)) {
		return "", errors.New("invalid token")
	}
	return string(raw), nil
}
