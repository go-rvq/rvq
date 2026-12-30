package dynamic

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/x/sheet/sheetjs"
)

func sample() *Export {
	return &Export{
		Columns: []Column{{Name: "item", Title: "Item"}, {Name: "valor", Title: "Valor", Align: "right"}, {Name: "qtd", Title: "Qtd."}, {Name: "nota"}},
		Rows:    [][]string{{"a", "10.0", "2", "x"}, {"b", "5", "4", "=1+1"}},
	}
}

// No overrides: the export as it is (its columns, its rows); a text of =
// never calculated.
func TestBuildPlain(t *testing.T) {
	tb := Build(sample(), nil)
	if len(tb.Head) != 1 || len(tb.Head[0]) != 4 || tb.Head[0][1].Text != "Valor" || tb.Rows[0][1] != "10.0" || tb.Rows[1][3] != "=1+1" || tb.Formulas != nil {
		t.Fatalf("plain: %+v", tb)
	}
}

// The header rewritten (a group, a title, a column hidden), a calculated
// column, rows before and after with structured references — T[col] never
// reaching them —, a column missing told.
func TestBuildOverrides(t *testing.T) {
	o, err := Parse(`{
		"header": [
			{"column": "item", "title": "Produto"},
			{"title": "Vendas", "hint": "do mês", "children": [{"column": "valor"}, {"column": "qtd"}, {"column": "total", "title": "Total"}]},
			{"column": "sumiu"}
		],
		"computed": [{"name": "total", "formula": "[@valor]*[@qtd]"}],
		"before": [{"item": "Tabela de vendas"}],
		"after": [{"item": "Soma", "valor": "=SUM(T[valor])", "qtd": "=SUM(T[qtd])", "total": "=SUM(T[valor]*T[qtd])"}, {"item": "Linhas", "valor": "=COUNT(T[valor])"}]
	}`)
	if err != nil {
		t.Fatal(err)
	}
	tb := Build(sample(), o)
	if got := strings.Join(tb.Columns, ","); got != "item,valor,qtd,total" {
		t.Fatalf("columns: %s", got)
	}
	if len(tb.Head) != 2 || tb.Head[0][0].Text != "Produto" || tb.Head[0][0].Rowspan != 2 || tb.Head[0][1].Colspan != 3 ||
		tb.Head[1][2].Text != "Total" {
		t.Fatalf("head: %+v", tb.Head)
	}
	if tb.Rows[0][0] != "Tabela de vendas" || tb.Rows[1][3] != "20" || tb.Rows[2][3] != "20" {
		t.Fatalf("rows: %v", tb.Rows)
	}
	if r := tb.Rows[3]; r[1] != "15" || r[2] != "6" || r[3] != "40" || tb.Rows[4][1] != "2" {
		t.Fatalf("after: %v (%+v)", tb.Rows, tb.Problems)
	}
	if len(tb.Problems) != 1 || tb.Problems[0].Kind != ProblemMissing || tb.Problems[0].Column != "sumiu" {
		t.Fatalf("problems: %+v", tb.Problems)
	}
	h := tb.HTML(true)
	for _, want := range []string{`colspan="3"`, `rowspan="2"`, `title="do mês"`, `class="sheet-after"`, `data-formula="=SUM(B4:B5)"`, `data-formula="=&#91;@valor&#93;*&#91;@qtd&#93;"`, `data-cols="item,valor,qtd,total"`} {
		if !strings.Contains(h, want) {
			t.Errorf("html lacks %s: %s", want, h)
		}
	}
	if strings.Contains(tb.HTML(false), "data-formula") {
		t.Error("formulas drawn")
	}
}

// The texts escaped; a calculated column of a name taken told.
func TestBuildEscapeAndTaken(t *testing.T) {
	ex := sample()
	ex.Rows[0][0] = `<b>{{x}}</b> R$ 2 e R$ 3 [[data:x]]`
	tb := Build(ex, &Overrides{Computed: []Computed{{Name: "valor", Formula: "1"}}})
	if h := tb.HTML(false); strings.Contains(h, "<b>") || strings.ContainsAny(h, "$[") || !strings.HasPrefix(h, `<table v-pre=""`) {
		t.Fatalf("not escaped: %s", h)
	}
	if len(tb.Problems) != 1 || tb.Problems[0].Kind != ProblemTaken {
		t.Fatalf("taken: %+v", tb.Problems)
	}
}

// A structure of gad's formulas: the row by its names, the column summed.
func TestBuildGad(t *testing.T) {
	tb := Build(sample(), &Overrides{Formulas: "gad", Computed: []Computed{{Name: "total", Formula: "=row.valor * row.qtd"}},
		After: []Row{{"item": "Soma", "valor": `=sum(col.valor)`}}})
	if len(tb.Problems) != 0 || tb.Rows[0][4] != "20" || tb.Rows[2][1] != "15" {
		t.Fatalf("gad: %v %+v", tb.Rows, tb.Problems)
	}
}

// A row after the data follows its columns: reordered, its cells under
// them still.
func TestRowsByName(t *testing.T) {
	o := &Overrides{Header: []Node{{Column: "qtd"}, {Column: "item"}, {Column: "valor"}},
		After: []Row{{"item": "Soma", "qtd": "=SUM(T[qtd])"}}}
	tb := Build(sample(), o)
	if r := tb.Rows[2]; r[0] != "6" || r[1] != "Soma" || r[2] != "" {
		t.Fatalf("after: %v", tb.Rows)
	}
}

// Unlinked, a row of gad's formulas out of the data reads the data by
// range("…"), its col.x never reaching it.
func TestGadUnlinked(t *testing.T) {
	tb := Build(sample(), &Overrides{Formulas: "gad", After: []Row{{"item": "Soma", "valor": `=sum(col.valor)`, "qtd": `=sum(col["valor"]) + sum(col.outra)`}}})
	h := tb.HTML(true)
	if !strings.Contains(h, `data-formula="=sum(range(&#34;B2:B3&#34;))"`) || !strings.Contains(h, `data-formula="=sum(range(&#34;B2:B3&#34;)) + sum(col.outra)"`) {
		t.Fatalf("gad unlinked: %s", h)
	}
	// the static table calculates it: the data's sum, no cycle
	res := sheetjs.Calculate(sheetjs.Request{Style: "gad", Header: true, Cells: [][]string{
		{"item", "valor"}, {"a", "10"}, {"b", "5"}, {"Soma", `=sum(range("B2:B3"))`}}})
	if res.Values[3][1] != "15" {
		t.Fatalf("static: %v %v", res.Values, res.Errors)
	}
}

// A formula that failed is a problem of what is written: a calculated column
// once, whatever its rows; a cell of the rows before or after; where in it.
func TestFormulaProblems(t *testing.T) {
	ex := &Export{Columns: []Column{{Name: "a"}}, Rows: [][]string{{"1"}, {"2"}, {"3"}}}
	tb := Build(ex, &Overrides{Formulas: "gad",
		Computed: []Computed{{Name: "x", Formula: "=row.a + nada"}, {Name: "y", Formula: "nada"}, {Name: "ok", Formula: "=row.a"}},
		Before:   []Row{{"a": "Title"}, {"a": "=1 +"}},
		After:    []Row{{"a": "=zz"}},
	})
	got := []string{}
	for _, p := range tb.Problems {
		if p.At == nil {
			t.Fatalf("no place: %+v", p)
		}
		got = append(got, fmt.Sprintf("%s %s%d %d:%d", p.Column, p.Side, p.Row, p.At.Line, p.At.Column))
	}
	want := []string{"a before1 1:5", "x 0 1:10", "y 0 1:1", "a after0 1:2"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
