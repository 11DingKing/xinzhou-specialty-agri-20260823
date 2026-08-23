package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
	"time"
)

type TimelineEvent struct {
	At             time.Time
	Action, Object string
}

func Timeline(events []domain.AuditEvent) []TimelineEvent {
	out := make([]TimelineEvent, 0, len(events))
	for _, event := range events {
		out = append(out, TimelineEvent{At: event.CreatedAt, Action: event.Action, Object: event.ObjectType + ":" + event.ObjectID})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
