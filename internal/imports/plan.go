package imports

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"sort"
)

type ImportPlan struct {
	Rows     []LotRow
	Warnings []string
}

func BuildPlan(rows []LotRow) ImportPlan {
	sort.Slice(rows, func(i, j int) bool { return rows[i].Code < rows[j].Code })
	plan := ImportPlan{Rows: rows}
	if len(rows) > 100 {
		plan.Warnings = append(plan.Warnings, "large import")
	}
	return plan
}
func AsCommands(plan ImportPlan) []domain.RegisterLotCommand {
	out := make([]domain.RegisterLotCommand, 0, len(plan.Rows))
	for _, row := range plan.Rows {
		out = append(out, domain.RegisterLotCommand{Code: row.Code, Name: row.Name, Model: row.Model})
	}
	return out
}
