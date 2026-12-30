// Package dynamic is the Sheet of a table given — an export: its columns,
// its header, its rows, made elsewhere (go-rvq/rvq#38) — and what its
// writer told of it (Overrides): its header rewritten (a tree of groups
// over the columns, by their names; a column out of it hidden), rows
// before and after the data (titles, totals, notes) and calculated
// columns, with the formulas of the Sheets (x/sheet: Excel's or gad's, the
// structured references by the names of the columns). Build makes it:
// its header, its values calculated; HTML draws it (texts escaped, never
// HTML). The rows are the export's, always: made again, the same overrides
// apply (by names, never by places).
package dynamic

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-rvq/rvq/x/sheet"
	"github.com/go-rvq/rvq/x/sheet/sheetgad"
	"github.com/go-rvq/rvq/x/sheet/sheetjs"
)

// the formulas of gad's style calculated here too (the server draws them)
func init() {
	if sheetjs.Engines["gad"] == nil {
		sheetjs.Engines["gad"] = func() sheet.Engine { return sheetgad.New() }
	}
}

// Column is a column of an export: its name (what the overrides and the
// formulas say), its title and hint, its alignment.
type Column struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	Hint  string `json:"hint,omitempty"`
	Align string `json:"align,omitempty"`
}

// Label is what the header shows of c: its title, else its name.
func (c Column) Label() string {
	if c.Title != "" {
		return c.Title
	}
	return c.Name
}

// Export is a table given: its columns, its header (none: the columns'),
// its rows (a cell a column, as text).
type Export struct {
	Columns []Column   `json:"columns"`
	Header  []Node     `json:"header,omitempty"`
	Rows    [][]string `json:"rows"`
}

// Node is a node of a header: a column (Column, its name: a leaf, its
// title and hint over the column's) or a group (Title, its children:
// colspan).
type Node struct {
	Column   string `json:"column,omitempty"`
	Title    string `json:"title,omitempty"`
	Hint     string `json:"hint,omitempty"`
	Children []Node `json:"children,omitempty"`
}

// Leaf says n is a column.
func (n Node) Leaf() bool { return n.Column != "" }

// Computed is a calculated column: its name (for the header and the
// formulas), its title and hint, its formula (each row's: [@valor]*2).
type Computed struct {
	Name    string `json:"name"`
	Title   string `json:"title,omitempty"`
	Hint    string `json:"hint,omitempty"`
	Formula string `json:"formula"`
}

// Row is a row before or after the data: its cells by the names of their
// columns.
type Row map[string]string

// Overrides is what the writer of a dynamic Sheet tells of its export.
type Overrides struct {
	// Header is the tree of its header; none, the export's (its columns,
	// then the calculated ones).
	Header []Node `json:"header,omitempty"`
	// Computed are its calculated columns.
	Computed []Computed `json:"computed,omitempty"`
	// Before and After are rows before and after the data, their cells by
	// the names of the columns (reordered, hidden, missing: each cell under
	// its column still): texts or formulas.
	Before []Row `json:"before,omitempty"`
	After  []Row `json:"after,omitempty"`
	// Formulas is the style of its formulas: "sheet" (Excel's, the
	// default) or "gad".
	Formulas string `json:"formulas,omitempty"`
	// Name is the table's in the structured references (T when empty).
	Name string `json:"name,omitempty"`
}

// Empty says o tells nothing (the export as it is).
func (o *Overrides) Empty() bool {
	return o == nil || len(o.Header) == 0 && len(o.Computed) == 0 && len(o.Before) == 0 && len(o.After) == 0
}

// Parse reads the overrides of s (JSON); empty, none.
func Parse(s string) (*Overrides, error) {
	o := &Overrides{}
	if strings.TrimSpace(s) == "" {
		return o, nil
	}
	if err := json.Unmarshal([]byte(s), o); err != nil {
		return nil, fmt.Errorf("the overrides of the Sheet: %w", err)
	}
	return o, nil
}

// Problem is what Build could not do as told: a column of the header not
// in the export (missing), a calculated column of a name taken, a formula
// that failed.
type Problem struct {
	Kind   string `json:"kind"`
	Column string `json:"column,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Of a formula: Side, "before" or "after", of the row Row (from 0) of
	// those rows; none, of the calculated column, Row the first row of the
	// data it failed in (a problem a column, not one each row). At is where
	// in its text as it is written, when it is known.
	Side string       `json:"side,omitempty"`
	Row  int          `json:"row,omitempty"`
	At   *sheet.Place `json:"at,omitempty"`
}

// The kinds of a problem.
const (
	ProblemMissing  = "missing"
	ProblemTaken    = "taken"
	ProblemFormula  = "formula"
	ProblemTooLarge = "too-large"
)

// HeadCell is a cell of the header: its text and hint, the columns and
// rows it takes.
type HeadCell struct {
	Text    string `json:"text"`
	Hint    string `json:"hint,omitempty"`
	Colspan int    `json:"colspan,omitempty"`
	Rowspan int    `json:"rowspan,omitempty"`
}

// Table is a dynamic Sheet made: its header rows, its columns shown (their
// names and alignments), its rows — Before of them before the data, After
// after it — as values, the cells that are formulas (their texts, by row
// and column) and the problems.
type Table struct {
	Head     [][]HeadCell `json:"head"`
	Columns  []string     `json:"columns"`
	Aligns   []string     `json:"aligns,omitempty"`
	Rows     [][]string   `json:"rows"`
	Formulas [][]string   `json:"formulas,omitempty"`
	Before   int          `json:"before,omitempty"`
	After    int          `json:"after,omitempty"`
	Problems []Problem    `json:"problems,omitempty"`
	Name     string       `json:"name,omitempty"`
	Style    string       `json:"style,omitempty"`
}

// MaxExtraRows is the most rows before and after the data, together.
const MaxExtraRows = 200

// MaxComputed is the most calculated columns.
const MaxComputed = 50

// DefaultHeader is the header of ex with the calculated columns of o: the
// export's tree (or its columns), the calculated ones after it.
func DefaultHeader(ex *Export, o *Overrides) []Node {
	var out []Node
	if len(ex.Header) > 0 {
		out = append(out, ex.Header...)
	} else {
		for _, c := range ex.Columns {
			out = append(out, Node{Column: c.Name})
		}
	}
	if o != nil {
		for _, c := range o.Computed {
			out = append(out, Node{Column: c.Name})
		}
	}
	return out
}

// Build makes the Sheet of ex as o tells: its header (o's tree, else the
// export's), its rows — those before, the export's (its calculated columns
// written), those after — with their formulas calculated (x/sheet, of the
// style of o; the columns hidden still read by the formulas).
func Build(ex *Export, o *Overrides) *Table {
	if o == nil {
		o = &Overrides{}
	}
	t := &Table{Name: o.Name, Style: o.Formulas}
	cols := map[string]Column{}
	var names []string // every column: the export's, the calculated ones
	for _, c := range ex.Columns {
		if _, ok := cols[c.Name]; ok || c.Name == "" {
			continue
		}
		cols[c.Name] = c
		names = append(names, c.Name)
	}
	formulas := map[string]string{}
	computed := o.Computed
	if len(computed) > MaxComputed {
		computed = computed[:MaxComputed]
		t.Problems = append(t.Problems, Problem{Kind: ProblemTooLarge, Detail: fmt.Sprintf("more than %d calculated columns", MaxComputed)})
	}
	for _, c := range computed {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			continue
		}
		if _, ok := cols[name]; ok {
			t.Problems = append(t.Problems, Problem{Kind: ProblemTaken, Column: name})
			continue
		}
		cols[name] = Column{Name: name, Title: c.Title, Hint: c.Hint, Align: "right"}
		formulas[name] = c.Formula
		names = append(names, name)
	}
	header := o.Header
	if len(header) == 0 {
		header = DefaultHeader(ex, o)
	}
	// the columns shown: the header's leaves, in order, each once
	header = t.prune(header, cols, map[string]bool{}, 0)
	var shown []string
	leaves(header, &shown)
	t.Head = headRows(header, cols)
	t.Columns = shown
	for _, n := range shown {
		t.Aligns = append(t.Aligns, cols[n].Align)
	}

	// the table calculated: its columns those shown, then the hidden ones
	// (A1 of the rows before and after: the columns shown)
	order := append([]string{}, shown...)
	in := map[string]bool{}
	for _, n := range shown {
		in[n] = true
	}
	for _, n := range names {
		if !in[n] {
			order = append(order, n)
		}
	}
	at := map[string]int{}
	for i, c := range ex.Columns {
		if _, ok := at[c.Name]; !ok {
			at[c.Name] = i
		}
	}
	before, after := o.Before, o.After
	if len(before)+len(after) > MaxExtraRows {
		t.Problems = append(t.Problems, Problem{Kind: ProblemTooLarge, Detail: fmt.Sprintf("more than %d rows before and after", MaxExtraRows)})
		before = before[:min(len(before), MaxExtraRows)]
		after = after[:min(len(after), MaxExtraRows-len(before))]
	}
	cells := make([][]string, 0, 1+len(before)+len(ex.Rows)+len(after))
	cells = append(cells, order)
	extra := func(r Row) []string {
		row := make([]string, len(order))
		for j, n := range order {
			row[j] = r[n]
		}
		return row
	}
	for _, r := range before {
		cells = append(cells, extra(r))
	}
	// the export's cells shown as it wrote them (its format: 23.0, 46%)
	original := map[[2]int]string{}
	for _, r := range ex.Rows {
		row := make([]string, len(order))
		for j, n := range order {
			if f, ok := formulas[n]; ok {
				row[j] = formulaOf(f)
			} else if i, ok := at[n]; ok && i < len(r) {
				row[j] = literal(r[i])
				original[[2]int{len(cells), j}] = r[i]
			}
		}
		cells = append(cells, row)
	}
	for _, r := range after {
		cells = append(cells, extra(r))
	}
	res := sheetjs.Calculate(sheetjs.Request{Style: o.Formulas, Name: o.Name, Header: true, Columns: order,
		Cells: cells, Before: len(before), After: len(after)})
	if res.Error != "" {
		t.Problems = append(t.Problems, Problem{Kind: ProblemFormula, Detail: res.Error})
	}
	data := len(ex.Rows)
	failed := map[string]bool{}
	for ri := range cells {
		for ci, name := range order {
			rc := strconv.Itoa(ri) + "," + strconv.Itoa(ci)
			why, ok := res.Errors[rc]
			if !ok {
				continue
			}
			p := Problem{Kind: ProblemFormula, Column: name, Detail: why}
			if at, ok := res.Places[rc]; ok {
				p.At = &at
			}
			switch i := ri - 1 - len(before); {
			case i < 0:
				p.Side, p.Row = "before", ri-1
			case i >= data:
				p.Side, p.Row = "after", i-data
			case failed[name]:
				continue
			default:
				failed[name] = true
				p.Row = i
				if p.At != nil && p.At.Line == 1 {
					// as it is written: its = may be left out (formulaOf)
					f := formulas[name]
					trimmed := strings.TrimLeft(f, " \t")
					p.At.Column += len(f) - len(trimmed)
					if !strings.HasPrefix(trimmed, "=") {
						p.At.Column--
					}
				}
			}
			t.Problems = append(t.Problems, p)
		}
	}
	t.Before, t.After = len(before), len(after)
	anyFormula := false
	for i := 1; i < len(cells); i++ {
		row := make([]string, len(shown))
		frow := make([]string, len(shown))
		for j := range shown {
			if text, ok := original[[2]int{i, j}]; ok {
				row[j] = text
			} else if i < len(res.Values) && j < len(res.Values[i]) {
				row[j] = res.Values[i][j]
			} else {
				row[j] = cells[i][j]
			}
			if sheet.IsFormula(cells[i][j]) {
				frow[j] = strings.TrimSpace(cells[i][j])
				anyFormula = true
			}
		}
		t.Rows = append(t.Rows, row)
		t.Formulas = append(t.Formulas, frow)
	}
	if !anyFormula {
		t.Formulas = nil
	}
	return t
}

// formulaOf is f as a formula (= first).
func formulaOf(f string) string {
	f = strings.TrimSpace(f)
	if f == "" || f[0] == '=' {
		return f
	}
	return "=" + f
}

// literal is a cell of the export as written in the table calculated: a
// text that begins with = never a formula (its quote, as Excel's).
func literal(s string) string {
	if sheet.IsFormula(s) {
		return "'" + s
	}
	return s
}

// prune is the nodes of ns of the columns of cols, each column once (seen),
// a group of no column out; a leaf of no column a problem (missing).
func (t *Table) prune(ns []Node, cols map[string]Column, seen map[string]bool, depth int) []Node {
	var out []Node
	if depth > 8 {
		return nil
	}
	for _, n := range ns {
		if n.Leaf() {
			if _, ok := cols[n.Column]; !ok {
				t.Problems = append(t.Problems, Problem{Kind: ProblemMissing, Column: n.Column})
				continue
			}
			if seen[n.Column] {
				continue
			}
			seen[n.Column] = true
			n.Children = nil
			out = append(out, n)
			continue
		}
		n.Children = t.prune(n.Children, cols, seen, depth+1)
		if len(n.Children) > 0 {
			out = append(out, n)
		}
	}
	return out
}

func leaves(ns []Node, out *[]string) {
	for _, n := range ns {
		if n.Leaf() {
			*out = append(*out, n.Column)
		} else {
			leaves(n.Children, out)
		}
	}
}

func depthOf(ns []Node) int {
	d := 0
	for _, n := range ns {
		if n.Leaf() {
			d = max(d, 1)
		} else {
			d = max(d, 1+depthOf(n.Children))
		}
	}
	return d
}

func width(n Node) int {
	if n.Leaf() {
		return 1
	}
	w := 0
	for _, c := range n.Children {
		w += width(c)
	}
	return w
}

// headRows are the rows of the header of ns: a group over its columns
// (colspan), a column taking the rows below it (rowspan).
func headRows(ns []Node, cols map[string]Column) [][]HeadCell {
	depth := depthOf(ns)
	rows := make([][]HeadCell, depth)
	var walk func(ns []Node, level int)
	walk = func(ns []Node, level int) {
		for _, n := range ns {
			if n.Leaf() {
				c := cols[n.Column]
				text, hint := c.Label(), c.Hint
				if n.Title != "" {
					text = n.Title
				}
				if n.Hint != "" {
					hint = n.Hint
				}
				rows[level] = append(rows[level], HeadCell{Text: text, Hint: hint, Rowspan: depth - level})
				continue
			}
			rows[level] = append(rows[level], HeadCell{Text: n.Title, Hint: n.Hint, Colspan: width(n)})
			walk(n.Children, level+1)
		}
	}
	walk(ns, 0)
	return rows
}

// escaper escapes a text of the table: its HTML, and what the Markdown the
// table may be drawn by reads in it ($ of math, [ of references, ` of code)
// gadColRe is gad's col of a column: col.pop, col["pop"], col['pop'].
var gadColRe = regexp.MustCompile(`\bcol(?:\.([\p{L}_][\p{L}\p{N}_]*)|\[\s*(?:"([^"\\]*)"|'([^'\\]*)')\s*\])`)

// gadColsToA1 is the gad formula f with its col.name of the columns of
// cols as range("B2:B4") over the rows first..last (0-based); another, as
// it is.
func gadColsToA1(f string, cols []string, first, last int) string {
	if last < first {
		return f
	}
	return gadColRe.ReplaceAllStringFunc(f, func(m string) string {
		g := gadColRe.FindStringSubmatch(m)
		name := g[1] + g[2] + g[3]
		for i, c := range cols {
			if strings.EqualFold(c, name) {
				col := sheet.ColName(i)
				return fmt.Sprintf(`range("%s%d:%s%d")`, col, first+1, col, last+1)
			}
		}
		return m
	})
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;",
	"$", "&#36;", "[", "&#91;", "]", "&#93;", "`", "&#96;", "\\", "&#92;")

func esc(s string) string { return escaper.Replace(s) }

// HTML draws t: a <table> of its header (<thead>) and its rows (<tbody>),
// (with formulas: those of its rows out of the data reading the data by A1
// ranges, the table written plain having none),
// its texts escaped, never read by Vue (v-pre: a {{ }} of a cell inert). Formulas: each formula cell carries its formula
// (data-formula) and the table its style and name (data-formulas,
// data-name) — what the table builder reads, unlinked (a static Sheet).
func (t *Table) HTML(formulas bool) string {
	var b strings.Builder
	b.WriteString(`<table v-pre=""`)
	if formulas && t.Formulas != nil {
		if t.Style == "gad" {
			b.WriteString(` data-formulas="gad"`)
		}
		if t.Name != "" {
			b.WriteString(` data-name="` + esc(t.Name) + `"`)
		}
		b.WriteString(` data-cols="` + esc(strings.Join(t.Columns, ",")) + `"`)
	}
	b.WriteString("><thead>")
	for _, row := range t.Head {
		b.WriteString("<tr>")
		for _, c := range row {
			b.WriteString("<th")
			if c.Colspan > 1 {
				fmt.Fprintf(&b, ` colspan="%d"`, c.Colspan)
			}
			if c.Rowspan > 1 {
				fmt.Fprintf(&b, ` rowspan="%d"`, c.Rowspan)
			}
			if c.Hint != "" {
				b.WriteString(` title="` + esc(c.Hint) + `"`)
			}
			b.WriteString(">" + esc(c.Text) + "</th>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</thead><tbody>")
	for i, r := range t.Rows {
		b.WriteString("<tr")
		switch {
		case i < t.Before:
			b.WriteString(` class="sheet-before"`)
		case i >= len(t.Rows)-t.After:
			b.WriteString(` class="sheet-after"`)
		}
		b.WriteString(">")
		for j, c := range r {
			b.WriteString("<td")
			if j < len(t.Aligns) && (t.Aligns[j] == "right" || t.Aligns[j] == "center") {
				b.WriteString(` style="text-align: ` + t.Aligns[j] + `"`)
			}
			if formulas && t.Formulas != nil && t.Formulas[i][j] != "" {
				f := t.Formulas[i][j]
				if i < t.Before || i >= len(t.Rows)-t.After {
					// a row out of the data: its references to the data
					// as A1 over the data rows (written plain, the table
					// has no rows out of the data: T[col], col.x would
					// reach it)
					top := len(t.Head) + t.Before
					last := top + len(t.Rows) - t.Before - t.After - 1
					if t.Style == "gad" {
						f = gadColsToA1(f, t.Columns, top, last)
					} else {
						f = sheet.DataToA1(f, t.Name, t.Columns, top, last)
					}
				}
				b.WriteString(` data-formula="` + esc(f) + `"`)
			}
			b.WriteString(">" + esc(c) + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>")
	return b.String()
}
