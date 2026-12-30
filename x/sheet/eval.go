package sheet

import (
	"math"
	"strings"
	"time"
	"unicode/utf16"
)

// Table is a table to calculate: its cells as written — a formula begins
// with = —, the first row its header (Header: the names of its columns,
// unless Columns gives them), its name (T when empty) for the structured
// references.
type Table struct {
	Name string
	// Header says the first row is the header (its texts the names of the
	// columns): not data.
	Header bool
	// Columns are the names of the columns (an internal name each), over
	// the header's texts; empty, the header's.
	Columns []string
	Cells   [][]string
	// Before and After are rows out of the data, after the header and at
	// the end (titles, totals, notes): T[col] and [@col] never reach them;
	// their formulas read the data as any other.
	Before, After int
	// Now is the clock (TODAY): time.Now when nil.
	Now func() time.Time
	// Engine calculates the formulas of another style (gad's: sheetgad);
	// nil, Excel's.
	Engine Engine
}

// Engine calculates a formula of a style other than Excel's: src without
// its =, in the cell of cx — the other cells asked of cx (calculated once,
// a cycle #CIRC!).
type Engine interface {
	Formula(src string, cx *Context) Value
}

// Context is the cell a formula of an Engine is in, and what it may ask of
// its table.
type Context struct {
	e *evaluator
	// Row and Col are the cell's (0-based).
	Row, Col int
}

// Cell is the value of the cell (r, c) (out of the table: empty; the work
// of the table spent: #VALUE!).
func (cx *Context) Cell(r, c int) Value {
	if !cx.e.spend(1) {
		return ErrorOf(ErrValue)
	}
	return cx.e.cell(r, c)
}

// Ref is the value of the reference ref: a cell (B2: its value) or a range
// (B2:C10: an array of its rows); false, not one.
func (cx *Context) Ref(ref string) (Value, bool) {
	ref = strings.TrimSpace(ref)
	if a, b, ok := strings.Cut(ref, ":"); ok {
		ca, ok1 := parseCell(strings.TrimSpace(a))
		cb, ok2 := parseCell(strings.TrimSpace(b))
		if !ok1 || !ok2 {
			return Value{}, false
		}
		v := cx.e.rangeValue(ca, cb)
		if v.Kind != Array {
			v = Value{Kind: Array, Rows: [][]Value{{v}}}
		}
		return v, true
	}
	c, ok := parseCell(ref)
	if !ok {
		return Value{}, false
	}
	return cx.e.cellValue(c), true
}

// Column is the index of the column of name (the header's or the internal
// one, regardless of case).
func (cx *Context) Column(name string) (int, bool) {
	c, ok := cx.e.cols[strings.ToLower(strings.TrimSpace(name))]
	return c, ok
}

// Names are the names of the columns, by their indexes ("" for one with
// none).
func (cx *Context) Names() []string {
	out := make([]string, cx.e.width)
	for name, c := range cx.e.cols {
		if out[c] == "" {
			out[c] = name
		}
	}
	return out
}

// DataRows are the first and the last rows of the data (the header's out);
// last < first: none.
func (cx *Context) DataRows() (first, last int) { return cx.e.first, cx.e.last }

// Width is the number of columns.
func (cx *Context) Width() int { return cx.e.width }

// Fail records why the formula failed (Result.Errors).
func (cx *Context) Fail(reason string) { cx.e.errs[[2]int{cx.Row, cx.Col}] = reason }

// FailAt is Fail, and where in the formula the Engine was given: its line and
// its column, from 1, the column in UTF-16 units (Result.Places).
func (cx *Context) FailAt(reason string, line, column int) {
	cx.Fail(reason)
	// in the text of the cell: what is before the formula (its =) counted
	src := cx.e.raw(cx.Row, cx.Col)
	head := src[:strings.IndexByte(src, '=')+1]
	if line == 1 {
		column += len(utf16.Encode([]rune(head[strings.LastIndexByte(head, '\n')+1:])))
	}
	line += strings.Count(head, "\n")
	cx.e.places[[2]int{cx.Row, cx.Col}] = Place{Line: line, Column: column}
}

// Place is a place in the text of a cell: its line and its column, from 1,
// the column in UTF-16 units (as an editor of the browser counts it).
type Place struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// Result is the values of the cells of a table, as its cells (rows of
// columns); Errors, the formulas that could not be read (row, column: why);
// Places, where in their texts, of those an Engine tells.
type Result struct {
	Values [][]Value
	Errors map[[2]int]string
	Places map[[2]int]Place
}

// MaxText is the most bytes of a text a formula makes (Excel's limit of
// a cell): longer, #VALUE!; each text made spends its bytes of MaxWork.
const MaxText = 32767

// maxChain is how many cells wait for one another at most (A1 of A2 of A3…).
const maxChain = 10000

// MaxWork is the work a table's calculation may do: the values of ranges
// and arrays made, the cells an Engine reads; spent, what is left #VALUE!.
const MaxWork = 20_000_000

// MaxCells is the most cells a table calculates: a larger one, its formulas
// #VALUE! (its literals read).
const MaxCells = 250000

// cell states while calculating
const (
	stNew uint8 = iota
	stBusy
	stDone
)

type evaluator struct {
	t     *Table
	vals  [][]Value
	state [][]uint8
	errs  map[[2]int]string
	// places are where errs are in the texts of their cells
	places map[[2]int]Place
	cols   map[string]int
	// stack are the cells being calculated (a cycle: those of it, circ)
	stack  [][2]int
	circ   map[[2]int]bool
	width  int
	first  int // the first row of the data
	last   int // its last row (Table.After out)
	now    time.Time
	nowSet bool
	// tooLarge: more than MaxCells, no formula calculated
	tooLarge bool
	// work left (MaxWork)
	work int
}

// spend takes n of the work left; false, none left.
func (e *evaluator) spend(n int) bool {
	if e.work < n {
		e.work = 0
		return false
	}
	e.work -= n
	return true
}

// Evaluate calculates the cells of t: a literal its value (ParseLiteral),
// a formula its result — an error of Excel's when it fails (a formula not
// understood: #NAME?, its reason in Errors; a cell that depends on itself:
// #CIRC!).
func Evaluate(t *Table) Result {
	e := &evaluator{t: t, errs: map[[2]int]string{}, places: map[[2]int]Place{}, cols: map[string]int{},
		circ: map[[2]int]bool{}}
	for _, r := range t.Cells {
		if len(r) > e.width {
			e.width = len(r)
		}
	}
	if t.Header {
		e.first = 1
	}
	e.first += max(t.Before, 0)
	e.last = len(t.Cells) - 1 - max(t.After, 0)
	for c := 0; c < e.width; c++ {
		name := ""
		if c < len(t.Columns) {
			name = t.Columns[c]
		}
		if name == "" && t.Header && len(t.Cells) > 0 && c < len(t.Cells[0]) {
			name = t.Cells[0][c]
		}
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			if _, ok := e.cols[name]; !ok {
				e.cols[name] = c
			}
		}
	}
	// the rectangle rows × width before anything is made of it: larger than
	// MaxCells, each row only as wide as it is written, no formula calculated
	e.tooLarge = len(t.Cells) > 0 && e.width > MaxCells/len(t.Cells)
	e.vals = make([][]Value, len(t.Cells))
	e.state = make([][]uint8, len(t.Cells))
	for r := range t.Cells {
		w := e.width
		if e.tooLarge {
			w = len(t.Cells[r])
		}
		e.vals[r] = make([]Value, w)
		e.state[r] = make([]uint8, w)
	}
	e.work = MaxWork
	for r := range t.Cells {
		for c := 0; c < len(e.vals[r]); c++ {
			e.cell(r, c)
		}
	}
	return Result{Values: e.vals, Errors: e.errs, Places: e.places}
}

// IsFormula says s is a formula (= first, more after it).
func IsFormula(s string) bool {
	s = strings.TrimSpace(s)
	return len(s) > 1 && s[0] == '='
}

func (e *evaluator) raw(r, c int) string {
	if r < len(e.t.Cells) && c < len(e.t.Cells[r]) {
		return e.t.Cells[r][c]
	}
	return ""
}

// cell is the value of the cell (r, c), calculated once.
func (e *evaluator) cell(r, c int) Value {
	if r < 0 || c < 0 || r >= len(e.t.Cells) || c >= len(e.vals[r]) {
		return Value{}
	}
	switch e.state[r][c] {
	case stDone:
		return e.vals[r][c]
	case stBusy:
		// a cycle: every cell of it, from (r, c) on
		for i := len(e.stack) - 1; i >= 0; i-- {
			e.circ[e.stack[i]] = true
			if e.stack[i] == [2]int{r, c} {
				break
			}
		}
		return ErrorOf(ErrCirc)
	}
	// a chain of cells too deep (each one waits for the next): #VALUE!, the
	// stack of the program kept
	if len(e.stack) >= maxChain {
		return ErrorOf(ErrValue)
	}
	e.state[r][c] = stBusy
	e.stack = append(e.stack, [2]int{r, c})
	src := e.raw(r, c)
	var v Value
	if IsFormula(src) && e.tooLarge {
		v = ErrorOf(ErrValue)
	} else if IsFormula(src) && e.t.Engine != nil {
		v = scalar(e.t.Engine.Formula(strings.TrimPrefix(strings.TrimSpace(src), "="), &Context{e: e, Row: r, Col: c}))
		if v.Kind == Empty {
			v = NumberOf(0)
		}
	} else if IsFormula(src) {
		tree, err := parse(src)
		if err != nil {
			e.errs[[2]int{r, c}] = err.Error()
			v = ErrorOf(ErrName)
		} else {
			v = scalar(e.eval(tree, r, c))
			// a formula of nothing shows 0, as Excel's
			if v.Kind == Empty {
				v = NumberOf(0)
			}
		}
	} else {
		v = ParseLiteral(src)
	}
	e.stack = e.stack[:len(e.stack)-1]
	if e.circ[[2]int{r, c}] {
		v = ErrorOf(ErrCirc)
	}
	e.vals[r][c], e.state[r][c] = v, stDone
	return v
}

// scalar is the value a cell keeps of v: an array of one value, that value;
// of more, #VALUE! (no spill).
func scalar(v Value) Value {
	if v.Kind == Array {
		return ErrorOf(ErrValue)
	}
	return v
}

func (e *evaluator) today() time.Time {
	if !e.nowSet {
		e.now, e.nowSet = time.Now(), true
		if e.t.Now != nil {
			e.now = e.t.Now()
		}
	}
	return e.now
}

// eval is the value of n in the cell (r, c).
func (e *evaluator) eval(n node, r, c int) Value {
	switch n := n.(type) {
	case litNode:
		return n.v
	case nameNode:
		return ErrorOf(ErrName)
	case cellNode:
		return e.cellValue(n.ref)
	case rangeNode:
		return e.rangeValue(n.a, n.b)
	case structNode:
		return e.structValue(n, r)
	case unaryNode:
		x := e.eval(n.x, r, c)
		if x.Kind == Array && !e.spend(len(x.Rows)*len(x.Rows[0])) {
			return ErrorOf(ErrValue)
		}
		return mapValue(x, func(v Value) Value {
			f, err := toNumber(v)
			if err != nil {
				return *err
			}
			switch n.op {
			case "-":
				return NumberOf(-f)
			case "%":
				return NumberOf(f / 100)
			}
			return NumberOf(f)
		})
	case binaryNode:
		l, rv := e.eval(n.l, r, c), e.eval(n.r, r, c)
		for _, x := range []Value{l, rv} {
			if x.Kind == Array && !e.spend(len(x.Rows)*len(x.Rows[0])) {
				return ErrorOf(ErrValue)
			}
		}
		return e.binary(n.op, l, rv)
	case callNode:
		return e.call(n, r, c)
	}
	return ErrorOf(ErrValue)
}

func (e *evaluator) cellValue(ref cellRef) Value {
	if ref.row >= len(e.t.Cells) || ref.col >= e.width {
		return Value{}
	}
	return e.cell(ref.row, ref.col)
}

// rangeValue is the values of the range a:b — of the cells of the table:
// what is beyond them is empty, and left out (a range of the whole sheet
// is the table's cells, no more).
func (e *evaluator) rangeValue(a, b cellRef) Value {
	r0, r1 := min(a.row, b.row), max(a.row, b.row)
	c0, c1 := min(a.col, b.col), max(a.col, b.col)
	r1, c1 = min(r1, len(e.t.Cells)-1), min(c1, e.width-1)
	if r1 < r0 || c1 < c0 {
		return Value{}
	}
	if !e.spend((r1 - r0 + 1) * (c1 - c0 + 1)) {
		return ErrorOf(ErrValue)
	}
	rows := make([][]Value, 0, r1-r0+1)
	for r := r0; r <= r1; r++ {
		row := make([]Value, 0, c1-c0+1)
		for c := c0; c <= c1; c++ {
			row = append(row, e.cellValue(cellRef{row: r, col: c}))
		}
		rows = append(rows, row)
	}
	return arrayOf(rows)
}

// structValue is a structured reference's value in the row r.
func (e *evaluator) structValue(n structNode, r int) Value {
	name := e.t.Name
	if name == "" {
		name = "T"
	}
	if n.bad || n.hasTable && !strings.EqualFold(n.table, name) {
		return ErrorOf(ErrRef)
	}
	c0, c1 := 0, e.width-1
	if n.from != "" {
		a, ok1 := e.cols[strings.ToLower(n.from)]
		b, ok2 := e.cols[strings.ToLower(n.to)]
		if !ok1 || !ok2 {
			return ErrorOf(ErrRef)
		}
		c0, c1 = min(a, b), max(a, b)
	}
	if e.width == 0 {
		return ErrorOf(ErrRef)
	}
	r0, r1 := e.first, e.last
	switch n.region {
	case "all":
		r0, r1 = 0, len(e.t.Cells)-1
	case "headers":
		if !e.t.Header {
			return ErrorOf(ErrRef)
		}
		r0, r1 = 0, 0
	case "row":
		if r < e.first || r > e.last {
			return ErrorOf(ErrValue)
		}
		r0, r1 = r, r
	}
	if r1 < r0 {
		return arrayOf([][]Value{{{}}})
	}
	return e.rangeValue(cellRef{row: r0, col: c0}, cellRef{row: r1, col: c1})
}

// toNumber is v as a number: a text that is one, TRUE 1, empty 0; an
// error, itself.
func toNumber(v Value) (float64, *Value) {
	switch v.Kind {
	case Number:
		return v.Num, nil
	case Empty:
		return 0, nil
	case Bool:
		if v.Bool {
			return 1, nil
		}
		return 0, nil
	case Text:
		if f, ok := parseNumber(strings.TrimSpace(v.Str)); ok {
			return f, nil
		}
		e := ErrorOf(ErrValue)
		return 0, &e
	case Error:
		return 0, &v
	}
	e := ErrorOf(ErrValue)
	return 0, &e
}

// toText is v as a text.
func toText(v Value) (string, *Value) {
	switch v.Kind {
	case Error:
		return "", &v
	case Array:
		e := ErrorOf(ErrValue)
		return "", &e
	}
	return v.String(), nil
}

// toBool is v as TRUE or FALSE.
func toBool(v Value) (bool, *Value) {
	switch v.Kind {
	case Bool:
		return v.Bool, nil
	case Number:
		return v.Num != 0, nil
	case Empty:
		return false, nil
	case Text:
		switch strings.ToUpper(strings.TrimSpace(v.Str)) {
		case "TRUE", "VERDADEIRO":
			return true, nil
		case "FALSE", "FALSO":
			return false, nil
		}
	case Error:
		return false, &v
	}
	e := ErrorOf(ErrValue)
	return false, &e
}

// mapValue is f over v: each value of an array, else v.
func mapValue(v Value, f func(Value) Value) Value {
	if v.Kind != Array {
		return f(v)
	}
	rows := make([][]Value, len(v.Rows))
	for i, row := range v.Rows {
		rows[i] = make([]Value, len(row))
		for j, x := range row {
			rows[i][j] = f(x)
		}
	}
	return arrayOf(rows)
}

// binary is l op r, row by row over arrays (a value alone over every one
// of the other's; arrays of other shapes: #VALUE!).
func (e *evaluator) binary(op string, l, r Value) Value {
	if l.Kind == Array || r.Kind == Array {
		lr, rr := l.Rows, r.Rows
		switch {
		case l.Kind != Array:
			return mapValue(r, func(x Value) Value { return e.binary(op, l, x) })
		case r.Kind != Array:
			return mapValue(l, func(x Value) Value { return e.binary(op, x, r) })
		case len(lr) != len(rr) || len(lr[0]) != len(rr[0]):
			return ErrorOf(ErrValue)
		}
		rows := make([][]Value, len(lr))
		for i := range lr {
			rows[i] = make([]Value, len(lr[i]))
			for j := range lr[i] {
				rows[i][j] = e.binary(op, lr[i][j], rr[i][j])
			}
		}
		return arrayOf(rows)
	}
	switch op {
	case "&":
		a, err := toText(l)
		if err != nil {
			return *err
		}
		b, err := toText(r)
		if err != nil {
			return *err
		}
		// a text made: MaxText at most, its bytes spent of the work
		if len(a)+len(b) > MaxText || !e.spend(len(a)+len(b)) {
			return ErrorOf(ErrValue)
		}
		return TextOf(a + b)
	case "=", "<>", "<", ">", "<=", ">=":
		if l.Kind == Error {
			return l
		}
		if r.Kind == Error {
			return r
		}
		k := compare(l, r)
		switch op {
		case "=":
			return BoolOf(k == 0)
		case "<>":
			return BoolOf(k != 0)
		case "<":
			return BoolOf(k < 0)
		case ">":
			return BoolOf(k > 0)
		case "<=":
			return BoolOf(k <= 0)
		}
		return BoolOf(k >= 0)
	}
	a, err := toNumber(l)
	if err != nil {
		return *err
	}
	b, err := toNumber(r)
	if err != nil {
		return *err
	}
	switch op {
	case "+":
		return NumberOf(a + b)
	case "-":
		return NumberOf(a - b)
	case "*":
		return NumberOf(a * b)
	case "/":
		if b == 0 {
			return ErrorOf(ErrDiv0)
		}
		return NumberOf(a / b)
	case "^":
		p := math.Pow(a, b)
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return ErrorOf("#NUM!")
		}
		return NumberOf(p)
	}
	return ErrorOf(ErrValue)
}

// compare orders l and r as Excel: numbers among themselves, texts
// regardless of case, booleans; a number before a text before a boolean;
// empty as 0 or "".
func compare(l, r Value) int {
	rank := func(v Value) int {
		switch v.Kind {
		case Number:
			return 0
		case Text:
			return 1
		case Bool:
			return 2
		}
		return -1
	}
	if l.Kind == Empty {
		if r.Kind == Text {
			l = TextOf("")
		} else {
			l = NumberOf(0)
		}
	}
	if r.Kind == Empty {
		if l.Kind == Text {
			r = TextOf("")
		} else {
			r = NumberOf(0)
		}
	}
	if a, b := rank(l), rank(r); a != b {
		return a - b
	}
	switch l.Kind {
	case Number:
		switch {
		case l.Num < r.Num:
			return -1
		case l.Num > r.Num:
			return 1
		}
		return 0
	case Text:
		return strings.Compare(strings.ToLower(l.Str), strings.ToLower(r.Str))
	case Bool:
		switch {
		case l.Bool == r.Bool:
			return 0
		case !l.Bool:
			return -1
		}
		return 1
	}
	return 0
}
