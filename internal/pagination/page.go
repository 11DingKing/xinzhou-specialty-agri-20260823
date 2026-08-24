package pagination

import (
	"net/url"
	"strconv"
)

type Page struct {
	Limit      int
	Offset     int
	Sort       string
	Descending bool
}

func FromQuery(q url.Values) Page {
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return Page{Limit: limit, Offset: offset, Sort: q.Get("sort"), Descending: q.Get("order") == "desc"}
}
func (p Page) Next() Page {
	return Page{Limit: p.Limit, Offset: p.Offset + p.Limit, Sort: p.Sort, Descending: p.Descending}
}
func (p Page) HasMore(total int) bool { return p.Offset+p.Limit < total }
