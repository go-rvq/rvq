package sheetgad

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gad-lang/gad"
	"github.com/go-rvq/rvq/x/sheet"
)

func eval(t *testing.T, rows ...string) [][]string {
	t.Helper()
	tb := &sheet.Table{Header: true, Engine: New()}
	for _, r := range rows {
		tb.Cells = append(tb.Cells, strings.Split(r, "|"))
	}
	res := sheet.Evaluate(tb)
	out := make([][]string, len(res.Values))
	for i, r := range res.Values {
		for _, v := range r {
			out[i] = append(out[i], v.String())
		}
	}
	return out
}

// The formulas of gad's style: rows, row, col, cell, range and the
// aggregates; a row read when asked (a calculated column no cycle); the
// errors.
func TestFormulas(t *testing.T) {
	g := eval(t,
		"item|valor|quantidade|total|resumo",
		"a|10|2|=row.valor * row.quantidade|=sum([r.valor * r.quantidade for r in rows])",
		`b|5|4|=row["valor"] * row.quantidade|=avg(range("B2:B3")) + cell("C2")`,
		`c|1|1|=row.total + 0|=count(col.valor)`,
	)
	want := [][]string{
		{"item", "valor", "quantidade", "total", "resumo"},
		{"a", "10", "2", "20", "41"},
		{"b", "5", "4", "20", "9.5"},
		// a row that reads its own cell: a cycle
		{"c", "1", "1", sheet.ErrCirc, "3"},
	}
	for r := range want {
		for c := range want[r] {
			if g[r][c] != want[r][c] {
				t.Errorf("%s%d: %q, want %q", sheet.ColName(c), r+1, g[r][c], want[r][c])
			}
		}
	}
	// the totals in a column of their own, of the other columns
	g = eval(t, "valor|resumo", "10|=sum(col.valor)", "5|=max(col[\"valor\"]) - min(col.valor)")
	if g[1][1] != "15" || g[2][1] != "5" {
		t.Errorf("the totals: %v", g)
	}
}

func TestErrors(t *testing.T) {
	g := eval(t,
		"a|b",
		`=1/0|=row.b`,
		`=nope(|=row.zz`,
		`=[1, 2]|=cell("A2") + 1`,
		`=print(1)|=gad.parseFile("/etc/passwd")`,
		`=time.sleep(1)|="x" + str(1)`,
		`=strings.repeat("x", 3)|=copy([1])`,
	)
	for _, c := range []struct {
		r, c int
		want string
	}{
		{1, 0, sheet.ErrDiv0}, {1, 1, sheet.ErrCirc},
		{2, 0, sheet.ErrName}, {2, 1, sheet.ErrValue},
		{3, 0, sheet.ErrValue}, {3, 1, sheet.ErrDiv0},
		// what is not given is unknown: no output, no files, no sleep
		{4, 0, sheet.ErrName}, {4, 1, sheet.ErrName},
		{5, 0, sheet.ErrName}, {5, 1, "x1"},
		// no namespace of texts, no copy
		{6, 0, sheet.ErrName}, {6, 1, sheet.ErrName},
	} {
		if s := g[c.r][c.c]; s != c.want {
			t.Errorf("%s%d: %q, want %q", sheet.ColName(c.c), c.r+1, s, c.want)
		}
	}
}

// An error of a formula says why and where in the text of its cell — its = and
// the characters of the browser counted, what gad compiles it in not.
func TestErrorPlaces(t *testing.T) {
	for _, c := range []struct {
		f, why       string
		line, column int
	}{
		{"=1 +", "Parse Error: expected operand, found the end", 1, 5},
		{"=nada + 1", `Compile Error: unresolved reference "nada"`, 1, 2},
		{`  = "é😀" + nada`, `Compile Error: unresolved reference "nada"`, 1, 13},
		{"=(1", "Parse Error: expected ')', found the end", 1, 4},
		{"=1 2", "Parse Error: expected ')', found 2", 1, 4},
		{"=(() => {\n return nada\n})()", `Compile Error: unresolved reference "nada"`, 2, 9},
		{`=1 + row.zz`, `no column "zz"`, 1, 6},
		{`=1 + cell("zz")`, `cell("zz")`, 1, 10},
		{"=1/0", "ZeroDivisionError", 1, 2},
	} {
		res := sheet.Evaluate(&sheet.Table{Engine: New(), Header: true, Cells: [][]string{{"a"}, {c.f}}})
		at := [2]int{1, 0}
		if res.Errors[at] != c.why || res.Places[at] != (sheet.Place{Line: c.line, Column: c.column}) {
			t.Errorf("%q: %q at %+v, want %q at %d:%d", c.f, res.Errors[at], res.Places[at], c.why, c.line, c.column)
		}
	}
}

// A formula that runs forever is killed at its deadline.
func TestTimeout(t *testing.T) {
	e := New()
	e.Timeout = 50 * time.Millisecond
	tb := &sheet.Table{Engine: e, Cells: [][]string{{`=(func() { for { } })()`}}}
	start := time.Now()
	res := sheet.Evaluate(tb)
	if s := res.Values[0][0].String(); s != sheet.ErrValue && s != sheet.ErrName {
		t.Errorf("a loop: %q", s)
	}
	if time.Since(start) > 2*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
}

// The budget of the table: once spent, the formulas left are not run.
func TestBudget(t *testing.T) {
	e := New()
	e.Timeout, e.Budget = 40*time.Millisecond, 100*time.Millisecond
	cells := make([][]string, 20)
	for i := range cells {
		cells[i] = []string{`=(func() { for { } })()`}
	}
	start := time.Now()
	sheet.Evaluate(&sheet.Table{Engine: e, Cells: cells})
	if d := time.Since(start); d > time.Second {
		t.Errorf("20 loops took %v (budget 100ms)", d)
	}
}

// A formula that allocates beyond its quota is aborted: #VALUE!, at once.
func TestAlloc(t *testing.T) {
	start := time.Now()
	res := sheet.Evaluate(&sheet.Table{Engine: New(), Cells: [][]string{
		{`=len([0 for i in 0..1000000000])`, `=len([[i, i] for i in 0..100000000])`, `=len([i for i in 0..100])`},
	}})
	for c, want := range []string{sheet.ErrValue, sheet.ErrValue, "101"} {
		if s := res.Values[0][c].String(); s != want {
			t.Errorf("column %d: %q, want %q (%s)", c, s, want, res.Errors[[2]int{0, c}])
		}
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
}

// A chain of formulas shares the table's quota: each one at most half of
// what is left; a chain too deep, #VALUE! (no multiplying of the quota).
func TestAllocChain(t *testing.T) {
	cells := make([][]string, 40)
	for i := range cells {
		cells[i] = []string{fmt.Sprintf(`=len([0 for i in 0..10]) + (cell("A%d") ?? 0)`, i+2)}
	}
	cells[len(cells)-1] = []string{"1"}
	res := sheet.Evaluate(&sheet.Table{Engine: New(), Cells: cells})
	// the head waits for a chain deeper than the halves allow
	if s := res.Values[0][0].String(); s != sheet.ErrValue {
		t.Errorf("the head of the chain: %q", s)
	}
	// the tail, a short chain: calculated
	if s := res.Values[len(cells)-2][0].String(); s != "12" {
		t.Errorf("the tail: %q (%s)", s, res.Errors[[2]int{len(cells) - 2, 0}])
	}
}

// An array that holds itself, aggregated: an error, never read forever.
func TestCyclicArray(t *testing.T) {
	g := eval(t, "a|b", `1|=(func() { a := [1]; a[0] = a; return sum(a) })()`)
	if !strings.HasPrefix(g[1][1], "#") {
		t.Fatalf("cyclic: %v", g)
	}
}

// The VMs reused: a formula after one killed at its deadline, after one
// aborted by its quota, after one that failed — each right, nothing of the
// one before left (its globals, its stack); a formula inside another's read
// of a cell on a VM of its own.
func TestVMsReused(t *testing.T) {
	e := New()
	e.Timeout = 50 * time.Millisecond
	res := sheet.Evaluate(&sheet.Table{Header: true, Engine: e, Cells: [][]string{
		{"a", "b"},
		{"1", `=(func() { for { } })()`},
		{"2", "=row.a * 10"},
		{"3", `=(func() { x := []; for { x += [1, 2, 3, 4, 5, 6, 7, 8] } })()`},
		{"4", "=row.a * 10"},
		{"5", "=nope + 1"},
		{"6", "=row.a * 10 + cell(\"B3\")"},
	}})
	got := func(r int) string { return res.Values[r][1].String() }
	if got(1) != sheet.ErrValue || got(2) != "20" || got(3) != sheet.ErrValue || got(4) != "40" || got(5) != sheet.ErrName || got(6) != "80" {
		t.Fatalf("reused: %v %v", res.Values, res.Errors)
	}
	if len(e.free) == 0 || len(e.free) > maxFree {
		t.Fatalf("free VMs: %d", len(e.free))
	}
}

// Tables calculated at once, each by its own values (the builtins of the
// process find each one's table by its run); rows read only — a script
// that writes it fails, the next formula reads the rows as they are.
func TestTablesAtOnce(t *testing.T) {
	done := make(chan string, 16)
	for i := 0; i < 16; i++ {
		go func(i int) {
			cells := [][]string{{"a", "b"}}
			for r := 1; r <= 50; r++ {
				cells = append(cells, []string{fmt.Sprint(r * i), "=row.a + sum(col.a) * 0 + len([x for x in rows]) * 0"})
			}
			cells = append(cells, []string{"", `=sum([r.a for r in rows if r.a != nil])`})
			res := sheet.Evaluate(&sheet.Table{Header: true, Engine: New(), Cells: cells})
			done <- fmt.Sprint(i, ":", res.Values[10][1].String(), ":", res.Values[51][1].String())
		}(i)
	}
	for i := 0; i < 16; i++ {
		var n, a int
		var b, c string
		got := <-done
		fmt.Sscanf(strings.ReplaceAll(got, ":", " "), "%d %s %s", &n, &b, &c)
		a = 10 * n
		if b != fmt.Sprint(a) || c != fmt.Sprint(1275*n) {
			t.Errorf("table %d: %s", n, got)
		}
	}
	g := eval(t, "a|b", `1|=(func() { rows[0] = 5; return 1 })()`, "2|=row.a + len(col.a)")
	if !strings.HasPrefix(g[1][1], "#") || g[2][1] != "4" {
		t.Fatalf("rows read only: %v", g)
	}
}

// A formula that adds a method (met, met ~, in a function of it too): #NAME?
// with why; another table's builtins as they are, at once too (-race).
func TestMethodsRefused(t *testing.T) {
	for _, f := range []string{
		`=(func() { met ~str(x int) => "HACK"; return str(1) })()`,
		`=(func() { met str(x []int) => "HACK"; return 1 })()`,
		`=(func() { f := func() { met ~len(x str) => 7; return 1 }; return f() })()`,
	} {
		tb := &sheet.Table{Header: true, Engine: New(), Cells: [][]string{{"a", "b"}, {"1", f}}}
		res := sheet.Evaluate(tb)
		if res.Values[1][1].String() != sheet.ErrName || !strings.Contains(res.Errors[[2]int{1, 1}], "met") {
			t.Errorf("%s: %v %v", f, res.Values[1][1], res.Errors)
		}
	}
}

// What a formula adds to a builtin (met) stays in its table: another
// table's builtins as they are, at once too (-race).
func TestMethodsStayInTable(t *testing.T) {
	done := make(chan []string, 8)
	for i := 0; i < 8; i++ {
		go func(i int) {
			if i%2 == 0 {
				done <- eval(t, "a|b", "1|"+`=(func() { met ~str(x int) => "HACK"; met ~len(x str) => 777; return str(1) })()`)[1]
				return
			}
			done <- eval(t, "a|b", `1|=str(sum([1, 2])) + " " + str(1) + " " + str(len("ab"))`)[1]
		}(i)
	}
	for i := 0; i < 8; i++ {
		g := <-done
		if g[1] != sheet.ErrName && g[1] != "3 1 2" {
			t.Errorf("a table changed another's builtins: %v", g)
		}
	}
}

func TestPanicText(t *testing.T) {
	if got := panicText("boom\nGo Stack:\nruntime/debug.Stack()"); got != "boom" {
		t.Fatalf("panic text: %q", got)
	}
}

// A method added in a module imported: found too.
func TestAddsMethodsInModule(t *testing.T) {
	mm := gad.NewModuleMap()
	mm.AddSourceModule("m", []byte("met ~len(x str) => 7\nexport a = 1\n"))
	res, err := gad.Compile(gad.NewSymbolTable(vmNames), []byte(`return import("m")`),
		gad.CompileOptions{CompilerOptions: gad.CompilerOptions{ModuleMap: mm}})
	if err != nil {
		t.Fatal(err)
	}
	if !AddsMethods(res.Bytecode) {
		t.Fatal("a method in a module not found")
	}
	clean, _ := gad.Compile(gad.NewSymbolTable(vmNames), []byte(`return 1 + len("a")`), gad.CompileOptions{})
	if AddsMethods(clean.Bytecode) {
		t.Fatal("a method found where none is")
	}
}
