package repository_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"testing"
)

func TestQueryBuilder(t *testing.T) {
	query, args := repository.Select("id,code", "lots").Where("status=?", "active").OrderBy("code", true).Page(20, 40).Build()
	want := "SELECT id,code FROM lots WHERE status=? ORDER BY code DESC LIMIT 20 OFFSET 40"
	if query != want || len(args) != 1 || args[0] != "active" {
		t.Fatalf("query=%q args=%v", query, args)
	}
}
