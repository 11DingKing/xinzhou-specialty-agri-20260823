package policy

import (
	"fmt"
	"time"
)

type Window struct{ Start, End time.Time }

func NewWindow(start, end time.Time) (Window, error) {
	start = start.UTC()
	end = end.UTC()
	if end.Before(start) || end.Equal(start) {
		return Window{}, fmt.Errorf("end must be after start")
	}
	if end.Sub(start) > 24*time.Hour {
		return Window{}, fmt.Errorf("window exceeds one day")
	}
	return Window{Start: start, End: end}, nil
}
func (w Window) Overlaps(other Window) bool {
	return w.Start.Before(other.End) && other.Start.Before(w.End)
}
func (w Window) Contains(t time.Time) bool { return !t.Before(w.Start) && t.Before(w.End) }
