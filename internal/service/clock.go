package service

import "time"

type TimeSource interface{ Now() time.Time }

func Current(source TimeSource) time.Time {
	if source == nil {
		return time.Now().UTC()
	}
	return source.Now().UTC()
}
