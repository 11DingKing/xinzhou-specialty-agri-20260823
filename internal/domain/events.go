package domain

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID, Topic, AggregateID, ActorID, RequestID string
	OccurredAt                                 time.Time
	Payload                                    map[string]any
}

func (e Event) Marshal() string { raw, _ := json.Marshal(e); return string(raw) }
func NewEvent(topic, aggregate, actor, request string, at time.Time, payload map[string]any) Event {
	return Event{ID: at.Format("20060102T150405.000000000Z07:00") + topic, Topic: topic, AggregateID: aggregate, ActorID: actor, RequestID: request, OccurredAt: at.UTC(), Payload: payload}
}
func DecodeEvent(raw string) (Event, error) {
	var e Event
	err := json.Unmarshal([]byte(raw), &e)
	return e, err
}
