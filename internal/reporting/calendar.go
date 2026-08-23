package reporting

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
	"time"
)

type CalendarSlot struct {
	Start, End                time.Time
	ReservationID, ResourceID string
}

func FreeSlots(start, end time.Time, reservations []domain.Reservation) []CalendarSlot {
	if !end.After(start) {
		return nil
	}
	sort.Slice(reservations, func(i, j int) bool { return reservations[i].StartsAt.Before(reservations[j].StartsAt) })
	cursor := start
	out := []CalendarSlot{}
	for _, reservation := range reservations {
		if reservation.EndsAt.Before(start) || reservation.StartsAt.After(end) {
			continue
		}
		if reservation.StartsAt.After(cursor) {
			slotEnd := reservation.StartsAt
			if slotEnd.After(end) {
				slotEnd = end
			}
			out = append(out, CalendarSlot{Start: cursor, End: slotEnd, ResourceID: reservation.SiloID})
		}
		if reservation.EndsAt.After(cursor) {
			cursor = reservation.EndsAt
		}
	}
	if cursor.Before(end) {
		out = append(out, CalendarSlot{Start: cursor, End: end})
	}
	return out
}
