package datachart

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Table is the data of a chart: the header (the names of the columns) and
// the rows of values, as text (a Sheet's drawn values).
type Table struct {
	Header []string
	Rows   [][]string
}

// TableOf is the table of a grid whose first row is the header.
func TableOf(grid [][]string) Table {
	if len(grid) == 0 {
		return Table{}
	}
	return Table{Header: grid[0], Rows: grid[1:]}
}

// col is the index of the column name (its header, case not minded); -1 none.
func (t Table) col(name string) int {
	name = strings.TrimSpace(name)
	for i, h := range t.Header {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			return i
		}
	}
	return -1
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// numberRe is a number as a table writes it: a currency or a short unit
// before it (R$, US$, $, €, £), a unit or % after it (kg, m², %); its
// digits, separators, sign and exponent.
var numberRe = regexp.MustCompile(`^(?:[A-Za-z]{0,3}\$|[$€£])?\s*([-+]?[0-9.,]*[0-9](?:[eE][-+]?[0-9]+)?)\s*(?:%|[\p{L}²³/]{1,6})?$`)

// Number is the number of a text: 1234.5, 1.234,5, 1,234.5, R$ 10, 12%,
// 5 kg, -3; ok false, not one (a word with a number in it is not).
func Number(s string) (float64, bool) {
	m := numberRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	t := m[1]
	dot, comma := strings.LastIndex(t, "."), strings.LastIndex(t, ",")
	switch {
	case dot >= 0 && comma >= 0:
		// the last separator is the decimal one
		if comma > dot {
			t = strings.ReplaceAll(t, ".", "")
			t = strings.Replace(t, ",", ".", 1)
		} else {
			t = strings.ReplaceAll(t, ",", "")
		}
	case comma >= 0:
		// one comma not followed by 3 digits: decimal; else thousands
		if strings.Count(t, ",") == 1 && len(t)-comma-1 != 3 {
			t = strings.Replace(t, ",", ".", 1)
		} else {
			t = strings.ReplaceAll(t, ",", "")
		}
	case dot >= 0 && strings.Count(t, ".") > 1:
		t = strings.ReplaceAll(t, ".", "")
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// series is a series of a chart: its name and its values by category.
type series struct {
	Name   string
	Values []float64
}

// prepared is the data of a chart made of its table: its categories and
// its series (bars, lines, areas, pies); its points (scatter).
type prepared struct {
	Categories []string
	Series     []series
	// Points of a scatter: x, y, size by series
	Points [][]point
}

type point struct {
	X, Y, Size float64
	Label      string
}

// maxCategories is the most categories drawn (the rest left out).
const maxCategories = 500

// prepare reads the table as the spec says.
func prepare(s *Spec, t Table) (*prepared, error) {
	xi := t.col(s.X)
	if xi < 0 {
		return nil, fmt.Errorf("chart: no column %q", s.X)
	}
	yi := make([]int, len(s.Y))
	for i, y := range s.Y {
		if yi[i] = t.col(y); yi[i] < 0 {
			return nil, fmt.Errorf("chart: no column %q", y)
		}
	}
	rows, err := filterRows(s, t)
	if err != nil {
		return nil, err
	}
	if s.Type == Scatter {
		return preparePoints(s, t, rows, xi, yi)
	}
	// the categories, in the order they come; each row's values gathered
	var cats []string
	idx := map[string]int{}
	vals := make([][][]float64, len(yi))
	for _, row := range rows {
		c := cell(row, xi)
		key := c
		if s.Aggregate == AggNone {
			key = strconv.Itoa(len(cats))
		}
		i, ok := idx[key]
		if !ok {
			i = len(cats)
			idx[key] = i
			cats = append(cats, c)
			for k := range vals {
				vals[k] = append(vals[k], nil)
			}
		}
		for k, y := range yi {
			if v, ok := Number(cell(row, y)); ok {
				vals[k][i] = append(vals[k][i], v)
			} else if s.Aggregate == AggCount && cell(row, y) != "" {
				vals[k][i] = append(vals[k][i], 0)
			}
		}
	}
	p := &prepared{Categories: cats}
	for k, name := range s.Y {
		sr := series{Name: t.Header[yi[k]], Values: make([]float64, len(cats))}
		if name != "" && sr.Name == "" {
			sr.Name = name
		}
		for i := range cats {
			sr.Values[i] = aggregate(s.Aggregate, vals[k][i])
		}
		p.Series = append(p.Series, sr)
	}
	sortCategories(s, p)
	if s.Limit > 0 && len(p.Categories) > s.Limit {
		p.cut(s.Limit)
	}
	if len(p.Categories) > maxCategories {
		p.cut(maxCategories)
	}
	return p, nil
}

func (p *prepared) cut(n int) {
	p.Categories = p.Categories[:n]
	for k := range p.Series {
		p.Series[k].Values = p.Series[k].Values[:n]
	}
}

func aggregate(agg string, vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	switch agg {
	case AggCount:
		return float64(len(vs))
	case AggMean:
		sum := 0.0
		for _, v := range vs {
			sum += v
		}
		return sum / float64(len(vs))
	case AggMin:
		m := vs[0]
		for _, v := range vs {
			m = math.Min(m, v)
		}
		return m
	case AggMax:
		m := vs[0]
		for _, v := range vs {
			m = math.Max(m, v)
		}
		return m
	}
	// none (one value) and sum
	sum := 0.0
	for _, v := range vs {
		sum += v
	}
	return sum
}

// sortCategories sorts the categories and their values as s.Sort says
// (stable: the table's order among equals).
func sortCategories(s *Spec, p *prepared) {
	if s.Sort == "" || len(p.Categories) < 2 {
		return
	}
	order := make([]int, len(p.Categories))
	for i := range order {
		order[i] = i
	}
	desc := strings.HasPrefix(s.Sort, "-")
	by := strings.TrimPrefix(s.Sort, "-")
	less := func(a, b int) bool {
		if by == "y" && len(p.Series) > 0 {
			return p.Series[0].Values[a] < p.Series[0].Values[b]
		}
		na, oka := Number(p.Categories[a])
		nb, okb := Number(p.Categories[b])
		if oka && okb {
			return na < nb
		}
		return p.Categories[a] < p.Categories[b]
	}
	sort.SliceStable(order, func(i, j int) bool {
		if desc {
			return less(order[j], order[i])
		}
		return less(order[i], order[j])
	})
	cats := make([]string, len(order))
	for i, o := range order {
		cats[i] = p.Categories[o]
	}
	p.Categories = cats
	for k := range p.Series {
		v := make([]float64, len(order))
		for i, o := range order {
			v[i] = p.Series[k].Values[o]
		}
		p.Series[k].Values = v
	}
}

// filterRows are the rows of t the filters keep; a filter of a column not
// there, an error (never a filter left out: what it hides would show).
func filterRows(s *Spec, t Table) ([][]string, error) {
	if len(s.Filters) == 0 {
		return t.Rows, nil
	}
	cols := make([]int, len(s.Filters))
	for i, f := range s.Filters {
		if cols[i] = t.col(f.Column); cols[i] < 0 {
			return nil, fmt.Errorf("chart: no column %q (a filter)", f.Column)
		}
		if !knownOp(f.Op) {
			return nil, fmt.Errorf("chart: filter operator %q", f.Op)
		}
	}
	var out [][]string
	for _, row := range t.Rows {
		keep := true
		for i, f := range s.Filters {
			if !match(f, cell(row, cols[i])) {
				keep = false
				break
			}
		}
		if keep {
			out = append(out, row)
		}
	}
	return out, nil
}

func match(f Filter, v string) bool {
	a, aok := Number(v)
	b, bok := Number(f.Value)
	num := aok && bok
	switch f.Op {
	case "=", "==", "":
		if num {
			return a == b
		}
		return strings.EqualFold(v, strings.TrimSpace(f.Value))
	case "!=", "<>":
		if num {
			return a != b
		}
		return !strings.EqualFold(v, strings.TrimSpace(f.Value))
	case ">":
		return num && a > b
	case ">=":
		return num && a >= b
	case "<":
		return num && a < b
	case "<=":
		return num && a <= b
	case "contains":
		return strings.Contains(strings.ToLower(v), strings.ToLower(strings.TrimSpace(f.Value)))
	}
	return false
}

// preparePoints are the points of a scatter: x and y numbers (a row with
// either not a number left out), the size's column (bubbles).
func preparePoints(s *Spec, t Table, rows [][]string, xi int, yi []int) (*prepared, error) {
	si := -1
	if s.Size != "" {
		if si = t.col(s.Size); si < 0 {
			return nil, fmt.Errorf("chart: no column %q", s.Size)
		}
	}
	p := &prepared{}
	for _, y := range yi {
		p.Series = append(p.Series, series{Name: t.Header[y]})
		var pts []point
		for _, row := range rows {
			x, okx := Number(cell(row, xi))
			v, oky := Number(cell(row, y))
			if !okx || !oky {
				continue
			}
			pt := point{X: x, Y: v, Size: 1}
			if si >= 0 {
				if sz, ok := Number(cell(row, si)); ok && sz > 0 {
					pt.Size = sz
				} else {
					pt.Size = 0
				}
			}
			pts = append(pts, pt)
			if len(pts) == 5000 {
				break
			}
		}
		p.Points = append(p.Points, pts)
	}
	return p, nil
}
