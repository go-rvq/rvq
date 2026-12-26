// Package datachart draws a chart of a table as SVG (go-rvq/rvq#38): one SVG
// for every place — the site, the PDF, an EPUB without scripts —, following
// the page's theme (its text and lines in currentColor), with its <title>
// and <desc>, its numbers in the language's format, deterministic (the same
// SVG for the same definition and data: what a cache by hash and the tests
// by reference ask).
//
// The definition (Spec, JSON: a small subset in the style of Vega-Lite)
// says the type — bars vertical or horizontal, grouped, stacked or stacked
// to 100%; line (markers, smooth); area (stacked); pie, donut; scatter (its
// points sized by a column: bubbles) —, the columns of the table it reads
// (the category X, the series Y, the size), how the rows are aggregated,
// filtered, sorted and cut, and its look (the titles of the axes, the
// legend, the labels of the values, its size). The table is the drawn
// values of a Sheet: its header and its rows, as text.
package datachart

import (
	"encoding/json"
	"fmt"
	"strings"
)

// The types of chart.
const (
	Bar     = "bar"
	Line    = "line"
	Area    = "area"
	Pie     = "pie"
	Donut   = "donut"
	Scatter = "scatter"
)

// Types are the types of chart, in the order a builder offers them.
var Types = []string{Bar, Line, Area, Pie, Donut, Scatter}

// The stacks of bars and areas.
const (
	StackNone    = ""
	StackStack   = "stack"
	StackPercent = "percent"
)

// The aggregations of the rows of a category.
const (
	AggNone  = ""
	AggSum   = "sum"
	AggMean  = "mean"
	AggCount = "count"
	AggMin   = "min"
	AggMax   = "max"
)

// Filter keeps the rows whose Column compares to Value by Op: = != > >= < <=
// (numbers when both are), contains.
type Filter struct {
	Column string `json:"column"`
	Op     string `json:"op"`
	Value  string `json:"value"`
}

// Axes are the titles of the axes ("": none).
type Axes struct {
	X string `json:"x,omitempty"`
	Y string `json:"y,omitempty"`
}

// Spec is the definition of a chart.
type Spec struct {
	Type string `json:"type"`
	// Horizontal: the bars lying (the categories down the side)
	Horizontal bool `json:"horizontal,omitempty"`
	// Stack: the bars and areas stacked ("stack"), to 100% ("percent")
	Stack string `json:"stack,omitempty"`
	// X is the column of the categories (scatter: of the numbers across)
	X string `json:"x"`
	// Y are the columns of the series (pie, donut: the first)
	Y []string `json:"y"`
	// Size is the column of the size of the points of a scatter (bubbles)
	Size string `json:"size,omitempty"`
	// Aggregate is how the rows of a category are made one (none: each row
	// its own category)
	Aggregate string   `json:"aggregate,omitempty"`
	Filters   []Filter `json:"filters,omitempty"`
	// Sort: "x", "-x" (by the category), "y", "-y" (by the first series);
	// none, the table's order
	Sort string `json:"sort,omitempty"`
	// Limit keeps the first categories (after the sort: the N largest)
	Limit int  `json:"limit,omitempty"`
	Axes  Axes `json:"axes,omitempty"`
	// NoLegend hides the legend (shown with two series or more, and on a pie)
	NoLegend bool `json:"noLegend,omitempty"`
	// Labels writes the values on the bars, the points, the slices
	Labels bool `json:"labels,omitempty"`
	// Markers draws the points of a line; Smooth curves it
	Markers bool `json:"markers,omitempty"`
	Smooth  bool `json:"smooth,omitempty"`
	// Width and Height of the SVG (0: 640 × 360)
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
	// Title is drawn atop and is the SVG's <title>; Alt, its <desc> — the
	// text of who does not see it (required by the builder)
	Title string `json:"title,omitempty"`
	Alt   string `json:"alt,omitempty"`
	// Locale is the language of its numbers (pt…: 1.234,5; else 1,234.5)
	Locale string `json:"locale,omitempty"`
}

// Parse is the Spec of its JSON, checked.
func Parse(data []byte) (*Spec, error) {
	var s Spec
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("chart definition: %w", err)
	}
	return &s, s.Check()
}

// Check says what is wrong with s ("": nothing).
func (s *Spec) Check() error {
	ok := false
	for _, t := range Types {
		ok = ok || s.Type == t
	}
	if !ok {
		return fmt.Errorf("chart definition: type %q is not one of %s", s.Type, strings.Join(Types, ", "))
	}
	if s.X == "" {
		return fmt.Errorf("chart definition: no column x")
	}
	if len(s.Y) == 0 {
		return fmt.Errorf("chart definition: no column y")
	}
	if len(s.Y) > 12 {
		return fmt.Errorf("chart definition: %d series, 12 at most", len(s.Y))
	}
	switch s.Stack {
	case StackNone, StackStack, StackPercent:
	default:
		return fmt.Errorf("chart definition: stack %q", s.Stack)
	}
	switch s.Aggregate {
	case AggNone, AggSum, AggMean, AggCount, AggMin, AggMax:
	default:
		return fmt.Errorf("chart definition: aggregate %q", s.Aggregate)
	}
	// a size that leaves room for the plot: 0 (the default) or 160…4000
	if (s.Width != 0 && (s.Width < MinSize || s.Width > 4000)) || (s.Height != 0 && (s.Height < MinSize || s.Height > 4000)) {
		return fmt.Errorf("chart definition: size %d × %d (%d to 4000)", s.Width, s.Height, MinSize)
	}
	for _, f := range s.Filters {
		if !knownOp(f.Op) {
			return fmt.Errorf("chart definition: filter operator %q", f.Op)
		}
	}
	if s.Limit < 0 {
		return fmt.Errorf("chart definition: limit %d", s.Limit)
	}
	return nil
}

// MinSize is the least width and height of a chart.
const MinSize = 160

// knownOp says op is an operator of a filter.
func knownOp(op string) bool {
	switch op {
	case "=", "==", "", "!=", "<>", ">", ">=", "<", "<=", "contains":
		return true
	}
	return false
}

// size is the SVG's width and height.
func (s *Spec) size() (w, h float64) {
	w, h = 640, 360
	if s.Width > 0 {
		w = float64(s.Width)
	}
	if s.Height > 0 {
		h = float64(s.Height)
	}
	return
}
