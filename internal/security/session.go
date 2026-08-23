package security

import "time"

func SessionValid(expires time.Time, revoked *time.Time, now time.Time) bool {
	return revoked == nil && expires.After(now)
}
