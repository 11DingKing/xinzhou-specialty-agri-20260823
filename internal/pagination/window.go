package pagination

type Window struct{ Start, End int }

func NewWindow(start, end, total int) Window {
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	return Window{Start: start, End: end}
}
func (w Window) Size() int { return w.End - w.Start }
