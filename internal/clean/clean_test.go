package clean

import (
	"testing"

	"dq-pipeline/internal/parse"
	"dq-pipeline/internal/quality"
)

func TestCleanDropsCriticalRows(t *testing.T) {
	tbl := &parse.Table{
		Header: []string{"name", "age"},
		Rows: [][]string{
			{"Alice", "30"},
			{"", "25"},
			{"Carol", "200"},
		},
	}
	rules := []quality.Rule{{Column: "name", Kind: "notnull", Critical: true}}
	rep, _ := quality.Evaluate(tbl, rules)
	cleaned := Clean(tbl, rules, rep, Options{DropCritical: true})
	if len(cleaned.Rows) != 2 {
		t.Fatalf("rows=%d want 2", len(cleaned.Rows))
	}
	if cleaned.Rows[0][0] != "Alice" || cleaned.Rows[1][0] != "Carol" {
		t.Fatalf("kept wrong rows: %v", cleaned.Rows)
	}
}

func TestCleanTrim(t *testing.T) {
	tbl := &parse.Table{
		Header: []string{"name", "age"},
		Rows:   [][]string{{"  Alice  ", "30"}},
	}
	rep, _ := quality.Evaluate(tbl, nil)
	cleaned := Clean(tbl, nil, rep, Options{TrimWhitespace: true})
	if cleaned.Rows[0][0] != "Alice" {
		t.Fatalf("trim failed: %q", cleaned.Rows[0][0])
	}
}

func TestCleanDoesNotMutateInput(t *testing.T) {
	tbl := &parse.Table{
		Header: []string{"name"},
		Rows:   [][]string{{"  Alice  "}},
	}
	rep, _ := quality.Evaluate(tbl, nil)
	_ = Clean(tbl, nil, rep, Options{TrimWhitespace: true})
	if tbl.Rows[0][0] != "  Alice  " {
		t.Fatalf("Clean mutated input row: %q", tbl.Rows[0][0])
	}
}
