package imports_test

import (
	"bytes"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/imports"
	"testing"
)

func TestCSVPlan(t *testing.T) {
	rows, err := imports.ReadLots(bytes.NewBufferString("code,name,model\nROBOT-1,Runner,M1\nROBOT-2,Walker,M2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err = imports.ValidateRows(rows); err != nil {
		t.Fatal(err)
	}
	plan := imports.BuildPlan(rows)
	commands := imports.AsCommands(plan)
	if len(commands) != 2 || commands[0].Code != "ROBOT-1" {
		t.Fatalf("commands=%v", commands)
	}
}
func TestCSVRejectsInvalid(t *testing.T) {
	if _, err := imports.ReadLots(bytes.NewBufferString("wrong,header,format\n")); err == nil {
		t.Fatal("bad header accepted")
	}
	rows := []imports.LotRow{{Code: "BAD CODE"}}
	if err := imports.ValidateRows(rows); err == nil {
		t.Fatal("bad code accepted")
	}
	if _, err := imports.Limit([]imports.LotRow{{}}, 0); err == nil {
		t.Fatal("invalid limit accepted")
	}
}
func TestJSONAndDeduplicate(t *testing.T) {
	rows := imports.Deduplicate([]imports.LotRow{{Code: "A"}, {Code: "A"}, {Code: "B"}})
	if len(rows) != 2 {
		t.Fatalf("rows=%v", rows)
	}
	var buf bytes.Buffer
	if err := imports.EncodeJSON(&buf, rows); err != nil {
		t.Fatal(err)
	}
	decoded, err := imports.DecodeJSON(&buf)
	if err != nil || len(decoded) != 2 {
		t.Fatalf("decoded=%v err=%v", decoded, err)
	}
}
