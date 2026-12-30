// Package sheetgad calculates the formulas of a table in gad's style
// (go-rvq/rvq#37): each formula a gad expression, run in a VM of its own,
// with what the table gives it —
//
//	rows          the rows of the data, each by the names of its columns
//	              (r.valor, r["valor"])
//	row           the row of the cell (in the data)
//	col.x         the values of the column x (of the data); col["x y"]
//	cell("B2")    the value of a cell
//	range("B2:C9") the values of a range (one row or one column: an array
//	              of them; else an array of its rows)
//	sum, avg, min, max, count   over arrays (gad has no sum of its own)
//
// e.g. =sum([r.valor * r.quantidade for r in rows]). A number is a float,
// an empty cell nil. The builtins of gad given are a few — no files, no
// standard input or output, no eval, no sleep —, and a formula is killed at
// its deadline (Timeout), all of a table's at theirs (Budget), and aborted
// when it allocates more than its quota (MaxAlloc: gad's RunOpts.MaxAlloc,
// gad-lang/gad#33).
package sheetgad

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gad-lang/gad"
	"github.com/go-rvq/rvq/x/sheet"
)

// Timeout is how long a formula runs at most (killed after it: #VALUE!).
const Timeout = 250 * time.Millisecond

// MaxAlloc is the bytes a formula may allocate at most (gad's quota of
// allocation): more, the formula aborted, #VALUE!.
const MaxAlloc = 32 << 20

// TableAlloc is the bytes the formulas of a table allocate, all of them: a
// formula takes at most half of what is left (a formula that reads the cell
// of another runs it inside: a chain shares the table's, never multiplies
// it), and gives back what it did not use. Less than MinAlloc left: #VALUE!.
const (
	TableAlloc = 128 << 20
	MinAlloc   = 64 << 10
)

// Budget is how long the formulas of a table run, all of them: once it is
// spent, the formulas left are #VALUE!, not run.
const Budget = 2 * time.Second

// given are the names the table gives a formula: builtins of its VM
// (Engine.builtinsOf), made once for the table — none made for each
// formula.
var given = []string{"rows", "row", "col", "cell", "range", "sum", "avg", "min", "max", "count"}

// allowed are the builtins of gad a formula may use: none that makes a
// result larger than its arguments without charging the quota (no
// namespace of texts: strings.replace, strings.join…; no copy).
var allowed = []string{
	"len", "int", "float", "str", "bool", "decimal", "number", "nil", "isNil", "isInt", "isFloat", "isStr",
	"isBool", "isArray", "isDict", "isError", "contains", "keys", "values", "items", "map", "filter", "reduce",
	"each", "sort", "sortReverse", "enumerate", "zip", "toArray", "typeName", "array", "dict",
	// the ranges (0..n): their steps charged by the quota
	"Range",
}

// Engine is the gad style of a table's formulas (sheet.Table.Engine): one
// for each calculation of a table (its Budget counted from its first
// formula).
type Engine struct {
	// Timeout of each formula; 0, Timeout.
	Timeout time.Duration
	// Budget of all of them; 0, Budget.
	Budget time.Duration
	// compiled, by source
	cache map[string]*gad.Bytecode
	errs  map[string]error
	// deadline of the budget (set at the first formula)
	deadline time.Time
	// rows of the data, made once (their reads by cur, the formula running);
	// rowOfData, the same, for row (never read back from what a script sees)
	rows      gad.Array
	rowOfData []*gad.IndexGetProxy
	cur       *host
	// the table's quota of allocation left (TableAlloc), set at the first
	// formula
	allocLeft int64
	allocSet  bool
	// free are VMs that ran a formula, cleared, for the next ones (a VM is
	// large: made once, not once a formula; one in each formula running at
	// once — a formula runs inside another's read of a cell —; a VM killed
	// at its deadline never again)
	free []*gad.VM
	// static is its copy of the builtins (builtinsOf)
	static *gad.StaticBuiltins
}

// New is an Engine.
func New() *Engine { return &Engine{} }

// current is the formula g runs (its cell), or an error out of one.
func (g *Engine) current() (*host, error) {
	if g.cur == nil {
		return nil, errors.New("sheetgad: out of a formula of a table")
	}
	return g.cur, nil
}

// ensureRows makes the rows of the data of the table of cx, once.
func (g *Engine) ensureRows(cx *sheet.Context) {
	if g.rows != nil {
		return
	}
	first, last := cx.DataRows()
	g.rows = make(gad.Array, 0, max(last-first+1, 0))
	for r := first; r <= last; r++ {
		p := g.rowOf(r)
		g.rows = append(g.rows, p)
		g.rowOfData = append(g.rowOfData, p)
	}
}

// The builtins of the VMs of the formulas — the table of them made once for
// the process (gad's ids are of the process: never made again for a table) —:
// gad's allowed, the aggregates (sum, avg, min, max, count: pure), and what
// the table gives each VM, reserved (gad's Builtins.Reserve) — its objects
// the Engine's, given to its VMs (StaticBuiltins.With, contextObjects):
//
//	rows   the rows of the data (rows[i], for r in rows), read only
//	row    the row of the formula running (out of the data: an error read)
//	col    the columns by their names (col.valor, col["valor"]), each the
//	       array of its values, made when asked
//	cell, range   of the formula running's table
var vmTable, vmNames = makeBuiltins()

// vmStatic is the table built once: each Engine's copy of it, its context's
// (With: a deep copy of its own).
var vmStatic = vmTable.Build()

// contextual are the builtins each Engine gives its VMs.
var contextual = []string{"rows", "row", "col", "cell", "range"}

// builtinsOf is g's copy of the builtins (made once): with g's objects of
// context (With copies the natives deep: a method added — refused,
// AddsMethods — never another table's).
func (g *Engine) builtinsOf() *gad.StaticBuiltins {
	if g.static == nil {
		s, err := vmStatic.WithNames(g.contextObjects())
		if err != nil {
			panic(err) // the reserved ones are the table's: never
		}
		g.static = s
	}
	return g.static
}

func makeBuiltins() (*gad.Builtins, gad.BuiltinsNameSet) {
	bb := gad.NewBuiltins()
	for _, n := range contextual {
		bb.Reserve(n)
	}
	for _, n := range []string{"sum", "avg", "min", "max", "count"} {
		bb = bb.Set(n, aggregate(n))
	}
	names := make(gad.BuiltinsNameSet, len(allowed)+len(given))
	for _, n := range append(append([]string{}, allowed...), given...) {
		if t, ok := bb.NameSet[n]; ok {
			names[n] = t
		}
	}
	return bb, names
}

// contextObjects are the objects of the builtins of context of g's VMs:
// each of g (its rows; the formula running, g.cur).
func (g *Engine) contextObjects() map[string]gad.Object {
	rows := &gad.IndexGetProxy{
		GetIndexFunc: func(_ *gad.VM, index gad.Object) (gad.Object, error) {
			i, ok := index.(gad.Int)
			if !ok || i < 0 || int(i) >= len(g.rows) {
				return nil, fmt.Errorf("sheetgad: rows[%s]: no such row", index.ToString())
			}
			return g.rows[i], nil
		},
		IterateFunc: func(vm *gad.VM, na *gad.NamedArgs) gad.Iterator { return g.rows.Iterate(vm, na) },
		ToStrFunc:   func() string { return "rows" },
	}
	row := &gad.IndexGetProxy{
		GetIndexFunc: func(vm *gad.VM, index gad.Object) (gad.Object, error) {
			h, err := g.current()
			if err != nil {
				return nil, err
			}
			first, _ := h.cx.DataRows()
			i := h.cx.Row - first
			if i < 0 || i >= len(g.rowOfData) {
				return nil, errors.New("sheetgad: row: the cell is out of the data")
			}
			return g.rowOfData[i].GetIndexFunc(vm, index)
		},
		ToStrFunc: func() string { return "row" },
	}
	col := &gad.IndexGetProxy{
		GetIndexFunc: func(vm *gad.VM, index gad.Object) (gad.Object, error) {
			h, err := g.current()
			if err != nil {
				return nil, err
			}
			ci, ok := h.cx.Column(index.ToString())
			if !ok {
				return nil, fmt.Errorf("sheetgad: no column %q", index.ToString())
			}
			first, last := h.cx.DataRows()
			// the array of the column, charged before it is made
			if !vm.Charge(int64(max(last-first+1, 0)) * 16) {
				return nil, gad.ErrAllocLimit
			}
			out := make(gad.Array, 0, max(last-first+1, 0))
			for r := first; r <= last; r++ {
				out = append(out, h.object(h.cx.Cell(r, ci)))
			}
			return out, nil
		},
		ToStrFunc: func() string { return "col" },
	}
	ref := func(name string) gad.Object {
		return gad.NewFunction(name, func(c gad.Call) (gad.Object, error) {
			h, err := g.current()
			if err != nil {
				return nil, err
			}
			if c.Args.Length() != 1 {
				return nil, fmt.Errorf("sheetgad: %s(ref)", name)
			}
			v, ok := h.cx.Ref(c.Args.Get(0).ToString())
			if ok && v.Kind == sheet.Array && len(v.Rows) > 0 && !c.VM.Charge(int64(len(v.Rows)*len(v.Rows[0]))*16) {
				return nil, gad.ErrAllocLimit
			}
			if !ok || name == "cell" && v.Kind == sheet.Array || name == "range" && v.Kind != sheet.Array {
				return nil, fmt.Errorf("sheetgad: %s(%q)", name, c.Args.Get(0).ToString())
			}
			return h.object(v), nil
		})
	}
	return map[string]gad.Object{"rows": rows, "row": row, "col": col, "cell": ref("cell"), "range": ref("range")}
}

// compile is the bytecode of the formula src (cached).
func (g *Engine) compile(src string) (*gad.Bytecode, error) {
	if g.cache == nil {
		g.cache, g.errs = map[string]*gad.Bytecode{}, map[string]error{}
	}
	if bc, ok := g.cache[src]; ok {
		return bc, nil
	}
	if err, ok := g.errs[src]; ok {
		return nil, err
	}
	if len(src) > sheet.MaxFormula {
		err := fmt.Errorf("sheetgad: a formula longer than %d bytes", sheet.MaxFormula)
		g.errs[src] = err
		return nil, err
	}
	code := before + src + "\n)"
	res, err := gad.Compile(gad.NewSymbolTable(vmNames), []byte(code), gad.CompileOptions{})
	if err != nil {
		err = formulaError(src, err)
		g.errs[src] = err
		return nil, err
	}
	if AddsMethods(res.Bytecode) {
		err := errors.New("sheetgad: a formula adds no method (met): the builtins are of every table")
		g.errs[src] = err
		return nil, err
	}
	g.cache[src] = res.Bytecode
	return res.Bytecode, nil
}

// AddsMethods says the code of bc adds a method to a function (met, met ~):
// what a script running among others' never does — gad's copies of the
// builtins share their tables of methods (a method added to str is every
// run's).
func AddsMethods(bc *gad.Bytecode) bool {
	adds := func(cf *gad.CompiledFunction) (found bool) {
		if cf == nil {
			return false
		}
		gad.IterateInstructions(cf.Instructions, func(_ int, op gad.Opcode, _ []int, _ int) bool {
			if op == gad.OpAddMethod || op == gad.OpAddMethodOverride {
				found = true
			}
			return !found
		})
		return found
	}
	if adds(bc.Main) {
		return true
	}
	// the modules it imports (their code), and every function of it
	for _, m := range bc.Modules {
		if m != nil && adds(m.InitCompiledFunc) {
			return true
		}
	}
	for _, c := range bc.Constants {
		if cf, ok := c.(*gad.CompiledFunction); ok && adds(cf) {
			return true
		}
	}
	return false
}

// Formula is the value of the formula src in the cell of cx: a compile
// error #NAME? (its reason told), a division by zero #DIV/0!, another
// error or its deadline #VALUE!; an error of a cell it read, that error.
func (g *Engine) Formula(src string, cx *sheet.Context) sheet.Value {
	bc, err := g.compile(src)
	if err != nil {
		var at At
		if errors.As(err, &at) && at.Line > 0 {
			cx.FailAt(at.Message, at.Line, at.Column)
		} else {
			cx.Fail(strings.TrimPrefix(err.Error(), "sheetgad: "))
		}
		return sheet.ErrorOf(sheet.ErrName)
	}
	now := time.Now()
	if g.deadline.IsZero() {
		budget := g.Budget
		if budget <= 0 {
			budget = Budget
		}
		g.deadline = now.Add(budget)
	}
	timeout := g.Timeout
	if timeout <= 0 {
		timeout = Timeout
	}
	left := g.deadline.Sub(now)
	if left <= 0 {
		cx.Fail("the time of the table's formulas spent")
		return sheet.ErrorOf(sheet.ErrValue)
	}
	timeout = min(timeout, left)
	// the formula's part of the table's quota: at most half of what is left
	if !g.allocSet {
		g.allocLeft, g.allocSet = TableAlloc, true
	}
	quota := min(int64(MaxAlloc), g.allocLeft/2)
	if quota < MinAlloc {
		cx.Fail("the memory of the table's formulas spent")
		return sheet.ErrorOf(sheet.ErrValue)
	}
	g.allocLeft -= quota
	h := &host{cx: cx, g: g}
	// the formula running reads the rows: back to the one before after it
	// (a formula runs inside another's read of a cell)
	prev := g.cur
	g.cur = h
	defer func() { g.cur = prev }()
	g.ensureRows(cx)
	vm := g.acquire(bc)
	timer := time.AfterFunc(timeout, vm.Kill)
	ret, err := vm.RunOpts(&gad.RunOpts{
		MaxAlloc: quota,
		StdIn:    strings.NewReader(""),
		StdOut:   discard{},
		StdErr:   discard{},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("sheetgad: no files") },
	})
	stopped := timer.Stop()
	// what it did not use, back to the table
	g.allocLeft += max(quota-vm.Allocated(), 0)
	g.release(vm, stopped)
	if h.err != nil {
		return *h.err
	}
	if err != nil {
		if err == gad.ErrAllocLimit {
			cx.Fail(fmt.Sprintf("the formula allocates more than %d bytes", quota))
			return sheet.ErrorOf(sheet.ErrValue)
		}
		if at := formulaError(src, err); at.Line > 0 {
			cx.FailAt(at.Message, at.Line, at.Column)
		} else {
			cx.Fail(at.Message)
		}
		var ge *gad.Error
		if errors.As(err, &ge) && ge.Name == gad.ErrZeroDivision.Name {
			return sheet.ErrorOf(sheet.ErrDiv0)
		}
		return sheet.ErrorOf(sheet.ErrValue)
	}
	return valueOf(ret)
}

// acquire is a VM of the formula bc: one freed by another formula, else a
// new one.
func (g *Engine) acquire(bc *gad.Bytecode) *gad.VM {
	if n := len(g.free); n > 0 {
		vm := g.free[n-1]
		g.free = g.free[:n-1]
		return vm.SetBytecode(bc)
	}
	return gad.NewVM(g.builtinsOf(), bc).SetRecover(true)
}

// maxFree is how many VMs an Engine keeps for the next formulas.
const maxFree = 8

// release gives the VM back, cleared, for the next formulas — not one
// killed (its timer fired: stopped false), never run again.
func (g *Engine) release(vm *gad.VM, stopped bool) {
	if !stopped || vm.Killed() || len(g.free) >= maxFree {
		return
	}
	g.free = append(g.free, vm.Clear())
}

// panicText is the message msg without what a recovered panic adds to it
// (Go's stack: never shown to the writer of a formula).
func panicText(msg string) string {
	if i := strings.Index(msg, "\nGo Stack:"); i >= 0 {
		msg = msg[:i]
	}
	return msg
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// host is what a formula is given, in its cell; err, the first error of a
// cell it read (the formula's value then).
type host struct {
	cx  *sheet.Context
	g   *Engine
	err *sheet.Value
}

// object is the value of a cell as gad's (an error: kept, nil).
func (h *host) object(v sheet.Value) gad.Object {
	switch v.Kind {
	case sheet.Number:
		return gad.Float(v.Num)
	case sheet.Text:
		return gad.Str(v.Str)
	case sheet.Bool:
		return gad.Bool(v.Bool)
	case sheet.Error:
		if h.err == nil {
			h.err = &v
		}
	case sheet.Array:
		rows := make(gad.Array, len(v.Rows))
		for i, r := range v.Rows {
			row := make(gad.Array, len(r))
			for j, x := range r {
				row[j] = h.object(x)
			}
			rows[i] = row
		}
		if len(rows) == 1 {
			return rows[0]
		}
		if len(v.Rows) > 0 && len(v.Rows[0]) == 1 {
			col := make(gad.Array, len(rows))
			for i, r := range rows {
				col[i] = r.(gad.Array)[0]
			}
			return col
		}
		return rows
	}
	return gad.Nil
}

// rowOf is the row r: its cells by the names of the columns, read when
// asked by the formula running (a row holds the cell of the formula too:
// read, a cycle).
func (g *Engine) rowOf(r int) *gad.IndexGetProxy {
	return &gad.IndexGetProxy{
		GetIndexFunc: func(_ *gad.VM, index gad.Object) (gad.Object, error) {
			h := g.cur
			c, ok := h.cx.Column(index.ToString())
			if !ok {
				return nil, fmt.Errorf("sheetgad: no column %q", index.ToString())
			}
			v := h.cx.Cell(r, c)
			// the read of the cell may have run other formulas: this one's again
			return g.cur.object(v), nil
		},
		ToStrFunc: func() string { return fmt.Sprintf("row %d", r+1) },
	}
}

// aggregate is the function name (sum, avg, min, max, count) over the
// numbers of its arguments (arrays read 16 deep).
func aggregate(name string) gad.Object {
	return gad.NewFunction(name, func(c gad.Call) (gad.Object, error) {
		var ns []float64
		seen := 0
		for i := 0; i < c.Args.Length(); i++ {
			if err := numbersIn(c.Args.Get(i), &ns, 0, &seen); err != nil {
				return nil, err
			}
		}
		// the numbers read, charged
		if !c.VM.Charge(int64(len(ns)) * 8) {
			return nil, gad.ErrAllocLimit
		}
		switch name {
		case "count":
			return gad.Int(len(ns)), nil
		case "sum", "avg":
			s := 0.0
			for _, x := range ns {
				s += x
			}
			if name == "sum" {
				return gad.Float(s), nil
			}
			if len(ns) == 0 {
				return nil, gad.ErrZeroDivision
			}
			return gad.Float(s / float64(len(ns))), nil
		}
		if len(ns) == 0 {
			return gad.Nil, nil
		}
		m := ns[0]
		for _, x := range ns[1:] {
			if name == "min" {
				m = math.Min(m, x)
			} else {
				m = math.Max(m, x)
			}
		}
		return gad.Float(m), nil
	})
}

// numbers adds the numbers of o (an array's, one by one; nil, texts and
// the rest left out).
// maxNumbersDepth is how deep the arrays an aggregate reads nest at most
// (an array holding itself: refused, never read forever).
const maxNumbersDepth = 16

// maxNumbers is how many values an aggregate reads at most.
const maxNumbers = 1_000_000

func numbersIn(o gad.Object, out *[]float64, depth int, seen *int) error {
	if *seen++; *seen > maxNumbers {
		return fmt.Errorf("sheetgad: more than %d values aggregated", maxNumbers)
	}
	switch v := o.(type) {
	case gad.Array:
		if depth >= maxNumbersDepth {
			return fmt.Errorf("sheetgad: arrays nested deeper than %d", maxNumbersDepth)
		}
		for _, x := range v {
			if err := numbersIn(x, out, depth+1, seen); err != nil {
				return err
			}
		}
	case gad.Float:
		*out = append(*out, float64(v))
	case gad.Int:
		*out = append(*out, float64(v))
	case gad.Uint:
		*out = append(*out, float64(v))
	}
	return nil
}

// valueOf is a formula's result as a cell's value: a number, a text, a
// boolean, nil empty; an array #VALUE! (a cell holds one value); another,
// its text.
func valueOf(o gad.Object) sheet.Value {
	switch v := o.(type) {
	case nil:
		return sheet.Value{}
	case gad.Float:
		return sheet.NumberOf(float64(v))
	case gad.Int:
		return sheet.NumberOf(float64(v))
	case gad.Uint:
		return sheet.NumberOf(float64(v))
	case gad.Str:
		return sheet.TextOf(string(v))
	case gad.Bool:
		return sheet.BoolOf(bool(v))
	case gad.Array:
		return sheet.ErrorOf(sheet.ErrValue)
	}
	if o == gad.Nil {
		return sheet.Value{}
	}
	if _, ok := o.(gad.Decimal); ok {
		// a decimal: its text, a number
		if v := sheet.ParseLiteral(o.ToString()); v.Kind == sheet.Number {
			return v
		}
	}
	return sheet.TextOf(o.ToString())
}
