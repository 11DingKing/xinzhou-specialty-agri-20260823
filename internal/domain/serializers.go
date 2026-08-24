package domain

import (
	"encoding/json"
	"time"
)

type APIError struct{ Code, Message, RequestID string }

func (e APIError) JSON() []byte { raw, _ := json.Marshal(e); return raw }

type TimeRange struct{ Start, End time.Time }

func (r TimeRange) Duration() time.Duration {
	if r.End.Before(r.Start) {
		return 0
	}
	return r.End.Sub(r.Start)
}
func (r TimeRange) Valid() bool { return !r.Start.IsZero() && r.End.After(r.Start) }

type PageInfo struct {
	Limit, Offset, Total int
	HasMore              bool
}

func (p PageInfo) JSON() []byte { raw, _ := json.Marshal(p); return raw }
