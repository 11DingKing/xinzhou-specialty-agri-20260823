package pagination_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/pagination"
	"net/url"
	"testing"
)

func TestPageQuery(t *testing.T) {
	page := pagination.FromQuery(url.Values{"limit": []string{"20"}, "offset": []string{"40"}, "sort": []string{"code"}, "order": []string{"desc"}})
	if page.Limit != 20 || page.Offset != 40 || !page.Descending {
		t.Fatalf("unexpected page %+v", page)
	}
	next := page.Next()
	if next.Offset != 60 {
		t.Fatalf("unexpected next %+v", next)
	}
	if !page.HasMore(100) {
		t.Fatal("expected more pages")
	}
}
func TestCursor(t *testing.T) {
	cursor := pagination.EncodeCursor(42)
	value, err := pagination.DecodeCursor(cursor)
	if err != nil || value != 42 {
		t.Fatalf("cursor=%d err=%v", value, err)
	}
	if _, err := pagination.DecodeCursor("!"); err == nil {
		t.Fatal("invalid cursor accepted")
	}
}
func TestFilters(t *testing.T) {
	filter, err := pagination.ParseFilter("status:active")
	if err != nil || !pagination.Apply([]pagination.Filter{filter}, "status", "active") {
		t.Fatalf("filter failed %+v %v", filter, err)
	}
	if _, err := pagination.ParseFilter("bad"); err == nil {
		t.Fatal("invalid filter accepted")
	}
}
func TestRows(t *testing.T) {
	rows := pagination.StringRows{{"code": "B"}, {"code": "A"}}
	pagination.SortRows(rows, "code", false)
	if rows[0]["code"] != "A" {
		t.Fatal("rows not sorted")
	}
	window := pagination.NewWindow(-1, 5, 3)
	if window.Size() != 3 {
		t.Fatalf("window=%+v", window)
	}
}
