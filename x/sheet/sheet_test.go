package sheet

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// grid evaluates the cells (rows of columns, | between them) of a table
// with a header, its values as shown.
func grid(t *testing.T, header bool, rows ...string) [][]string {
	t.Helper()
	tb := &Table{Header: header, Now: func() time.Time { return time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC) }}
	for _, r := range rows {
		tb.Cells = append(tb.Cells, strings.Split(r, "|"))
	}
	res := Evaluate(tb)
	out := make([][]string, len(res.Values))
	for i, r := range res.Values {
		for _, v := range r {
			out[i] = append(out[i], v.String())
		}
	}
	return out
}

func TestLiterals(t *testing.T) {
	for in, want := range map[string]Value{
		"":          {},
		"12":        NumberOf(12),
		"1234.5":    NumberOf(1234.5),
		"1,5":       NumberOf(1.5),
		"1.234,56":  NumberOf(1234.56),
		"1,234.56":  NumberOf(1234.56),
		"1,234":     NumberOf(1234),
		"1.234.567": NumberOf(1234567),
		"10%":       NumberOf(0.1),
		"-3":        NumberOf(-3),
		"abc":       TextOf("abc"),
		"R$ 10":     TextOf("R$ 10"),
	} {
		got := ParseLiteral(in)
		if got.Kind != want.Kind || got.Num != want.Num || got.Str != want.Str {
			t.Errorf("%q: %+v, want %+v", in, got, want)
		}
	}
	if s := NumberOf(0.1 + 0.2).String(); s != "0.3" {
		t.Errorf("0.1+0.2 shown %q", s)
	}
}

func TestA1(t *testing.T) {
	g := grid(t, false,
		"2|3|=A1+B1*2",
		"=A1^2|=SUM(A1:B1)|=C1/0",
		`="a"&A1|=$A$1-1|=-A2%`,
	)
	want := [][]string{
		{"2", "3", "8"},
		{"4", "5", ErrDiv0},
		{"a2", "1", "-0.04"},
	}
	for r := range want {
		for c := range want[r] {
			if g[r][c] != want[r][c] {
				t.Errorf("%s%d: %q, want %q", ColName(c), r+1, g[r][c], want[r][c])
			}
		}
	}
}

func TestStructured(t *testing.T) {
	g := grid(t, true,
		"item|valor|quantidade|total|resumo",
		"a|10|2|=[@valor]*[@quantidade]|=SUM(T[valor]*T[quantidade])",
		"b|5|4|=[@valor]*[@quantidade]|=SOMA(T[total])",
		"||||=COUNTA(T[[valor]:[quantidade]])",
		"||||=COUNT(T[[item]:[total]])",
	)
	if g[1][3] != "20" || g[2][3] != "20" {
		t.Errorf("the calculated column: %v", g)
	}
	// the sums; the cells of the columns counted (the empty ones not)
	for i, want := range []string{"40", "40", "4", "6"} {
		if g[i+1][4] != want {
			t.Errorf("resumo %d: %q, want %q", i+1, g[i+1][4], want)
		}
	}
	// a text in arithmetic: #VALUE!, the sum of the products too
	g = grid(t, true,
		"valor|quantidade|total|resumo",
		"10|2|=[@valor]*[@quantidade]|=SUM(T[valor]*T[quantidade])",
		"x|1|=T[@valor]*2|",
	)
	if g[2][2] != ErrValue || g[1][3] != ErrValue {
		t.Errorf("a text: %v", g)
	}
	// a formula over its own column: a cycle, every cell of it
	g = grid(t, true, "valor", "1", "=SUM(T[valor])")
	if g[2][0] != ErrCirc {
		t.Errorf("SUM of its own column: %q", g[2][0])
	}
}

func TestStructuredSum(t *testing.T) {
	g := grid(t, true,
		"valor|quantidade",
		"10|2",
		"5|4",
	)
	_ = g
	tb := &Table{Name: "Vendas", Header: true, Cells: [][]string{
		{"valor", "quantidade", ""},
		{"10", "2", "=SUM(Vendas[valor]*Vendas[quantidade])"},
		{"5", "4", "=T[valor]"},
		{"", "", "=Outra[valor]"},
	}}
	res := Evaluate(tb)
	if s := res.Values[1][2].String(); s != "40" {
		t.Errorf("SUM of the products: %q", s)
	}
	// T is not its name: #REF!; another table: #REF!
	if s := res.Values[2][2].String(); s != ErrRef {
		t.Errorf("T of a table named Vendas: %q", s)
	}
	if s := res.Values[3][2].String(); s != ErrRef {
		t.Errorf("another table: %q", s)
	}
	// internal names over the header's
	tb = &Table{Header: true, Columns: []string{"v", "q"}, Cells: [][]string{{"Valor (R$)", "Qtd."}, {"3", "4"}, {"=SUM(T[v]*T[q])", ""}}}
	if s := Evaluate(tb).Values[2][0].String(); s != ErrCirc {
		// the formula is in the column v: it depends on itself
		t.Errorf("a formula over its own column: %q", s)
	}
}

func TestFunctions(t *testing.T) {
	g := grid(t, false,
		`1|2|3|abc|`,
		`=AVERAGE(A1:C1)|=MÉDIA(A1:C1)|=MIN(A1:D1)|=MAX(A1:C1)|=COUNT(A1:E1)`,
		`=COUNTA(A1:E1)|=COUNTIF(A1:D1;">1")|=SUMIF(A1:C1,"<>2")|=CONT.SE(A1:D1,"a*")|=ROUND(2.345,2)`,
		`=ARRED(-2.5)|=ABS(-3)|=IF(A1>0,"pos","neg")|=SE(A1>5;"pos";1/0)|=AND(TRUE,A1)`,
		`=OR(FALSE,0)|=NOT(A1)|=CONCAT("x",A1:B1,"y")|=TEXT(1234.5,"#,##0.00")|=TEXTO(1234,5;"#.##0,00")`,
		`=TEXT(0.256,"0.0%")|=TEXT(TODAY(),"dd/mm/yyyy")|=HOJE()|=NOPE(1)|=AVERAGE(E1)`,
		`=SUM(1,"2",TRUE)|=SUM(A1:D1)|=1/0+1|=SOMA(1;2,5)|=IF(1)`,
	)
	want := [][]string{
		{"1", "2", "3", "abc", ""},
		{"2", "2", "1", "3", "3"},
		{"4", "2", "4", "1", "2.35"},
		{"-3", "3", "pos", ErrDiv0, "TRUE"},
		{"FALSE", "FALSE", "x12y", "1,234.50", "1.234,50"},
		{"25.6%", "18/12/2026", "46374", ErrName, ErrDiv0},
		{"4", "6", ErrDiv0, "3.5", ErrValue},
	}
	for r := range want {
		for c := range want[r] {
			if g[r][c] != want[r][c] {
				t.Errorf("%s%d: %q, want %q", ColName(c), r+1, g[r][c], want[r][c])
			}
		}
	}
}

func TestErrors(t *testing.T) {
	tb := &Table{Cells: [][]string{
		{"=B1", "=A1", "=C1+1"},
		{"=SUM(", `="open`, "=A1:"},
		{"=Z99", "=#REF!+1", "=foo"},
	}}
	res := Evaluate(tb)
	for _, c := range []struct {
		r, c int
		want string
	}{
		{0, 0, ErrCirc}, {0, 1, ErrCirc}, {0, 2, ErrCirc},
		{1, 0, ErrName}, {1, 1, ErrName}, {1, 2, ErrName},
		{2, 0, "0"}, {2, 1, ErrRef}, {2, 2, ErrName},
	} {
		if s := res.Values[c.r][c.c].String(); s != c.want {
			t.Errorf("%s%d: %q, want %q", ColName(c.c), c.r+1, s, c.want)
		}
	}
	// why a formula was not understood
	if res.Errors[[2]int{1, 0}] == "" {
		t.Errorf("no reason for =SUM(")
	}
}

func TestRewrite(t *testing.T) {
	for _, c := range []struct {
		src  string
		ed   Edit
		want string
	}{
		{"=A1+B2", Edit{Rows, 1, 1}, "=A1+B3"},
		{"=A1+$B$2", Edit{Rows, 0, 2}, "=A3+$B$4"},
		{"=SUM(A1:A3)", Edit{Rows, 1, 1}, "=SUM(A1:A4)"},
		{"=C1*2", Edit{Cols, 1, 1}, "=D1*2"},
		{"=A2+B1", Edit{Rows, 1, -1}, "=#REF!+B1"},
		{"=SUM(A1:A5)", Edit{Rows, 1, -2}, "=SUM(A1:A3)"},
		{"=SUM(A2:A3)", Edit{Rows, 1, -2}, "=SUM(#REF!)"},
		{"=SUM(A3:A5)", Edit{Rows, 1, -1}, "=SUM(A2:A4)"},
		{"=SUM(A1:A2)", Edit{Rows, 1, -3}, "=SUM(A1:A1)"},
		{"=SUM(A2:A6)", Edit{Rows, 0, -3}, "=SUM(A1:A3)"},
		{`="A1"&A1&T[valor]&SUM(1)`, Edit{Rows, 0, 1}, `="A1"&A2&T[valor]&SUM(1)`},
		{"literal A1", Edit{Rows, 0, 1}, "literal A1"},
	} {
		if got := Rewrite(c.src, c.ed); got != c.want {
			t.Errorf("Rewrite(%q, %+v) = %q, want %q", c.src, c.ed, got, c.want)
		}
	}
}

func TestRenameColumn(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"=SUM(T[valor])+[@valor]", "=SUM(T[preço])+[@preço]"},
		{"=SUM(T[[valor]:[qtd]])", "=SUM(T[[preço]:[qtd]])"},
		{"=T[[#This Row],[Valor]]", "=T[[#This Row],[preço]]"},
		{"=T[outro]", "=T[outro]"},
	} {
		if got := RenameColumn(c.src, "valor", "preço"); got != c.want {
			t.Errorf("RenameColumn(%q) = %q, want %q", c.src, got, c.want)
		}
	}
	if got := RenameColumn("=T[a]", "a", "x[1]"); got != "=T[x'[1']]" {
		t.Errorf("escaped: %q", got)
	}
}

func TestStructuredForms(t *testing.T) {
	tb := &Table{Header: true, Cells: [][]string{
		{"a", "b"},
		{"1", "2"},
		{"3", "=T[[#This Row],[a]]*10"},
		{"=COUNTA(T[#All])", "=COUNTA(T[#Headers])"},
	}}
	res := Evaluate(tb)
	if s := res.Values[2][1].String(); s != "30" {
		t.Errorf("[#This Row],[a]: %q", s)
	}
	// #All counts itself: a cycle
	if s := res.Values[3][0].String(); s != ErrCirc {
		t.Errorf("#All in itself: %q", s)
	}
	if s := res.Values[3][1].String(); s != "2" {
		t.Errorf("#Headers: %q", s)
	}
}

// The limits: what a table of a user may hold never exhausts the server —
// a range of the whole sheet is the table's cells, a formula nested or
// long refused, a wildcard linear, a chain of cells cut.
func TestLimits(t *testing.T) {
	tb := &Table{Cells: [][]string{{"1", "2", "=SUM(A1:XFD1048576)"}, {"=SUM(A1:ZZZ9999999)", "=COUNT(C1:C1048576)", ""}}}
	res := Evaluate(tb)
	if s := res.Values[0][2].String(); s != ErrCirc {
		// the range holds itself
		t.Errorf("SUM of the whole sheet: %q", s)
	}
	if s := res.Values[1][0].String(); s != ErrName {
		t.Errorf("a range beyond Excel's: %q", s)
	}
	deep := "=" + strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200)
	long := "=" + strings.Repeat("1+", MaxFormula) + "1"
	minus := "=" + strings.Repeat("-", 500) + "1"
	res = Evaluate(&Table{Cells: [][]string{{deep, long, minus, "=" + strings.Repeat("#", 5000)}}})
	for c := 0; c < 4; c++ {
		if s := res.Values[0][c].String(); s != ErrName {
			t.Errorf("column %d: %q", c, s)
		}
	}
	// a wildcard of many *: linear
	pat := strings.Repeat("*a", 30) + "b"
	start := time.Now()
	if wildcard(pat, strings.Repeat("a", 5000)) {
		t.Errorf("matched")
	}
	if !wildcard("a*b?d", "axxbcd") || wildcard("a*b?d", "axxbd") || !wildcard("*", "") {
		t.Errorf("wildcard")
	}
	if time.Since(start) > time.Second {
		t.Errorf("the wildcard took %v", time.Since(start))
	}
	// a chain of 20000 cells: cut, no crash
	chain := make([][]string, 20000)
	for i := range chain {
		chain[i] = []string{"=A" + strconv.Itoa(i+2) + "+1"}
	}
	chain[len(chain)-1] = []string{"1"}
	res = Evaluate(&Table{Cells: chain})
	// the first cells wait for more than the limit: #VALUE!; the last ones
	// are calculated
	if s := res.Values[0][0].String(); s != ErrValue {
		t.Errorf("the head of the chain: %q", s)
	}
	if s := res.Values[len(chain)-2][0].String(); s != "2" {
		t.Errorf("the tail of the chain: %q", s)
	}
}

// The work of a table is bounded: many formulas over large ranges stop
// at MaxWork (#VALUE!), in time.
func TestWork(t *testing.T) {
	const n = 400
	cells := make([][]string, n)
	for r := range cells {
		cells[r] = []string{"1", "=SUM(A1:A400*A1:A400)"}
	}
	start := time.Now()
	res := Evaluate(&Table{Cells: cells})
	if s := res.Values[0][1].String(); s != "400" {
		t.Errorf("the first: %q", s)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
	e := &evaluator{work: 10}
	if !e.spend(10) || e.spend(1) {
		t.Errorf("spend")
	}
}

// A ragged table whose rectangle is beyond MaxCells: each row only as wide
// as written, no formula calculated (nothing of the rectangle made).
func TestRagged(t *testing.T) {
	cells := [][]string{make([]string, MaxCells/2)}
	for i := 0; i < 100; i++ {
		cells = append(cells, []string{"=1+1"})
	}
	res := Evaluate(&Table{Cells: cells})
	if len(res.Values[1]) != 1 || res.Values[1][0].String() != ErrValue {
		t.Errorf("ragged: %d %q", len(res.Values[1]), res.Values[1][0].String())
	}
}

// A text made longer than MaxText: #VALUE!, by & and by CONCAT; the bytes
// of the texts spent of the work.
func TestTextBound(t *testing.T) {
	big := strings.Repeat("x", 20000)
	res := Evaluate(&Table{Cells: [][]string{{big, "=A1&A1", "=CONCAT(A1, A1)", `=A1&"y"`}}})
	if v := res.Values[0][1]; v.Kind != Error {
		t.Fatalf("&: %v", v.Kind)
	}
	if v := res.Values[0][2]; v.Kind != Error {
		t.Fatalf("CONCAT: %v", v.Kind)
	}
	if v := res.Values[0][3]; v.Kind != Text || len(v.Str) != 20001 {
		t.Fatalf("short: %v", v)
	}
}

// The structured references to the data as A1 over its rows: of the table,
// of no table, a range of columns, all of them; another table's and a row's
// as they are.
func TestDataToA1(t *testing.T) {
	cols := []string{"item", "valor", "qtd"}
	for src, want := range map[string]string{
		"=SUM(T[valor])":            "=SUM(B2:B4)",
		"=SUM([qtd])+1":             "=SUM(C2:C4)+1",
		"=SUM(T[[valor]:[qtd]])":    "=SUM(B2:C4)",
		"=COUNTA(T[#Data])":         "=COUNTA(A2:C4)",
		"=SUM(Outra[valor])+[@qtd]": "=SUM(Outra[valor])+[@qtd]",
		"texto":                     "texto",
	} {
		if got := DataToA1(src, "", cols, 1, 3); got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
	}
}
