package repository

import (
	"fmt"
	"strings"
)

type QueryBuilder struct {
	selectSQL     string
	where         []string
	args          []any
	order         string
	limit, offset int
}

func Select(columns, table string) QueryBuilder {
	return QueryBuilder{selectSQL: fmt.Sprintf("SELECT %s FROM %s", columns, table), limit: 50}
}
func (q QueryBuilder) Where(clause string, args ...any) QueryBuilder {
	q.where = append(q.where, clause)
	q.args = append(q.args, args...)
	return q
}
func (q QueryBuilder) OrderBy(column string, descending bool) QueryBuilder {
	direction := "ASC"
	if descending {
		direction = "DESC"
	}
	q.order = column + " " + direction
	return q
}
func (q QueryBuilder) Page(limit, offset int) QueryBuilder {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	q.limit, q.offset = limit, offset
	return q
}
func (q QueryBuilder) Build() (string, []any) {
	sql := q.selectSQL
	if len(q.where) > 0 {
		sql += " WHERE " + strings.Join(q.where, " AND ")
	}
	if q.order != "" {
		sql += " ORDER BY " + q.order
	}
	sql += fmt.Sprintf(" LIMIT %d OFFSET %d", q.limit, q.offset)
	return sql, q.args
}
