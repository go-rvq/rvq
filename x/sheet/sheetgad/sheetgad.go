// Package sheetgad calculates the formulas of a table in gad's style
// (go-rvq/rvq#37): each formula a gad expression, run in a VM of its own,
// with what the table gives it —
//
//	rows          the rows of the data, each by the names of its columns
//	              (r.valor, r["valor"])
//	row           the row of the cell (in the data)
//	col("x")      the values of the column x (of the data)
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

// params are the names the table gives a formula, in the order they are
// passed.
var params = []string{"rows", "row", "col", "cell", "range", "sum", "avg", "min", "max", "count"}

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
	// rows of the data, made once (their reads by cur, the formula running)
	rows gad.Array
	cur  *host
	// the table's quota of allocation left (TableAlloc), set at the first
	// formula
	allocLeft int64
	allocSet  bool
}

// New is an Engine.
func New() *Engine { return &Engine{} }

var (
	builtins = gad.NewBuiltins().Build()
	nameSet  gad.BuiltinsNameSet
)

func init() {
	all := builtins.Builtins().NameSet
	nameSet = make(gad.BuiltinsNameSet, len(allowed))
	for _, n := range allowed {
		if t, ok := all[n]; ok {
			nameSet[n] = t
		}
	}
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
	code := "param (" + strings.Join(params, ", ") + ")\nreturn (" + src + "\n)"
	res, err := gad.Compile(gad.NewSymbolTable(nameSet), []byte(code), gad.CompileOptions{})
	if err != nil {
		err = fmt.Errorf("sheetgad: %w", err)
		g.errs[src] = err
		return nil, err
	}
	g.cache[src] = res.Bytecode
	return res.Bytecode, nil
}

// Formula is the value of the formula src in the cell of cx: a compile
// error #NAME? (its reason told), a division by zero #DIV/0!, another
// error or its deadline #VALUE!; an error of a cell it read, that error.
func (g *Engine) Formula(src string, cx *sheet.Context) sheet.Value {
	bc, err := g.compile(src)
	if err != nil {
		cx.Fail(err.Error())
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
		cx.Fail("sheetgad: the time of the table's formulas spent")
		return sheet.ErrorOf(sheet.ErrValue)
	}
	timeout = min(timeout, left)
	// the formula's part of the table's quota: at most half of what is left
	if !g.allocSet {
		g.allocLeft, g.allocSet = TableAlloc, true
	}
	quota := min(int64(MaxAlloc), g.allocLeft/2)
	if quota < MinAlloc {
		cx.Fail("sheetgad: the memory of the table's formulas spent")
		return sheet.ErrorOf(sheet.ErrValue)
	}
	g.allocLeft -= quota
	h := &host{cx: cx, g: g}
	// the formula running reads the rows: back to the one before after it
	// (a formula runs inside another's read of a cell)
	prev := g.cur
	g.cur = h
	defer func() { g.cur = prev }()
	vm := gad.NewVM(builtins, bc)
	timer := time.AfterFunc(timeout, vm.Kill)
	ret, err := vm.RunOpts(&gad.RunOpts{
		Args:     h.args(),
		MaxAlloc: quota,
		StdIn:    strings.NewReader(""),
		StdOut:   discard{},
		StdErr:   discard{},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("sheetgad: no files") },
	})
	timer.Stop()
	// what it did not use, back to the table
	g.allocLeft += max(quota-vm.Allocated(), 0)
	if h.err != nil {
		return *h.err
	}
	if err != nil {
		if err == gad.ErrAllocLimit {
			cx.Fail(fmt.Sprintf("sheetgad: the formula allocates more than %d bytes", quota))
			return sheet.ErrorOf(sheet.ErrValue)
		}
		cx.Fail(err.Error())
		var ge *gad.Error
		if errors.As(err, &ge) && ge.Name == gad.ErrZeroDivision.Name {
			return sheet.ErrorOf(sheet.ErrDiv0)
		}
		return sheet.ErrorOf(sheet.ErrValue)
	}
	return valueOf(ret)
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
func (g *Engine) rowOf(r int) gad.Object {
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

func (h *host) args() gad.Args {
	first, last := h.cx.DataRows()
	// the rows, once for the table (shared by its formulas: read only)
	if h.g.rows == nil {
		h.g.rows = gad.Array{}
		for r := first; r <= last; r++ {
			h.g.rows = append(h.g.rows, h.g.rowOf(r))
		}
	}
	rows := h.g.rows
	var row gad.Object = gad.Nil
	if h.cx.Row >= first && h.cx.Row-first < len(rows) {
		row = rows[h.cx.Row-first]
	}
	fn := func(name string, f func(c gad.Call) (gad.Object, error)) gad.Object { return gad.NewFunction(name, f) }
	col := fn("col", func(c gad.Call) (gad.Object, error) {
		if c.Args.Length() != 1 {
			return nil, errors.New("sheetgad: col(name)")
		}
		ci, ok := h.cx.Column(c.Args.Get(0).ToString())
		if !ok {
			return nil, fmt.Errorf("sheetgad: no column %q", c.Args.Get(0).ToString())
		}
		// the array of the column, charged before it is made
		if !c.VM.Charge(int64(last-first+1) * 16) {
			return nil, gad.ErrAllocLimit
		}
		out := gad.Array{}
		for r := first; r <= last; r++ {
			out = append(out, h.object(h.cx.Cell(r, ci)))
		}
		return out, nil
	})
	ref := func(name string) gad.Object {
		return fn(name, func(c gad.Call) (gad.Object, error) {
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
	agg := func(name string) gad.Object {
		return fn(name, func(c gad.Call) (gad.Object, error) {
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
	return gad.Args{gad.Array{rows, row, col, ref("cell"), ref("range"), agg("sum"), agg("avg"), agg("min"), agg("max"), agg("count")}}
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
