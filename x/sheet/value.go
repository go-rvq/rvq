// Package sheet calculates the formulas of a table as a spreadsheet does
// (go-rvq/rvq#37): Excel's style — A1 references, ranges, absolute ones;
// the structured references of a table by the names of its columns
// (T[valor], [@valor], T[#Data], T[[a]:[b]]); arithmetic row by row over
// arrays (=SUM(T[valor]*T[quantidade])); the functions by their names in
// English and in Portuguese (SUM/SOMA…); Excel's errors (#DIV/0!, #NAME?,
// #REF!, #VALUE!, #CIRC!). Pure: no I/O, the clock given.
package sheet

import (
	"math"
	"strconv"
	"strings"
)

// Kind is the kind of a value.
type Kind uint8

const (
	// Empty is a cell with nothing.
	Empty Kind = iota
	// Number is a number.
	Number
	// Text is a text.
	Text
	// Bool is TRUE or FALSE.
	Bool
	// Error is one of Excel's errors (#DIV/0!…).
	Error
	// Array is the values of a range (rows of columns).
	Array
)

// The errors, as Excel writes them.
const (
	ErrDiv0  = "#DIV/0!"
	ErrName  = "#NAME?"
	ErrRef   = "#REF!"
	ErrValue = "#VALUE!"
	ErrCirc  = "#CIRC!"
	ErrNA    = "#N/A"
)

// Value is the value of a cell or of an expression.
type Value struct {
	Kind Kind
	Num  float64
	// Str is the text (Text) or the error (Error).
	Str  string
	Bool bool
	// Rows are the values of an array, its rows of columns.
	Rows [][]Value
}

// NumberOf, TextOf, BoolOf and ErrorOf make a value.
func NumberOf(f float64) Value { return Value{Kind: Number, Num: f} }
func TextOf(s string) Value    { return Value{Kind: Text, Str: s} }
func BoolOf(b bool) Value      { return Value{Kind: Bool, Bool: b} }
func ErrorOf(e string) Value   { return Value{Kind: Error, Str: e} }

// arrayOf is the array of rows (one row, one column: its value).
func arrayOf(rows [][]Value) Value {
	if len(rows) == 1 && len(rows[0]) == 1 {
		return rows[0][0]
	}
	return Value{Kind: Array, Rows: rows}
}

// IsError says v is an error.
func (v Value) IsError() bool { return v.Kind == Error }

// String is v as a cell shows it: a number by its 15 significant digits
// (0.1+0.2 is 0.3), TRUE/FALSE, an error as Excel writes it, an array as
// #VALUE! (a cell holds one value).
func (v Value) String() string {
	switch v.Kind {
	case Number:
		return formatNumber(v.Num)
	case Text, Error:
		return v.Str
	case Bool:
		if v.Bool {
			return "TRUE"
		}
		return "FALSE"
	case Array:
		return ErrValue
	}
	return ""
}

func formatNumber(f float64) string {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return ErrValue
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatFloat(f, 'f', 0, 64)
	}
	s := strconv.FormatFloat(f, 'g', 15, 64)
	if strings.ContainsAny(s, "e") {
		return s
	}
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// ParseLiteral is the value of the text of a cell that is no formula: a
// number — 1234.5, 1,5, 1.234,56, 1,234.56, 10% —, else the text (empty:
// Empty).
func ParseLiteral(s string) Value {
	t := strings.TrimSpace(s)
	if t == "" {
		return Value{}
	}
	if f, ok := parseNumber(t); ok {
		return NumberOf(f)
	}
	return TextOf(s)
}

// parseNumber reads a number written as people write it, in either
// convention of the decimal mark (the last mark, when both are there; a
// comma alone with other than three digits after it: decimal).
func parseNumber(t string) (float64, bool) {
	pct := strings.HasSuffix(t, "%")
	if pct {
		t = strings.TrimSpace(strings.TrimSuffix(t, "%"))
	}
	if t == "" {
		return 0, false
	}
	for i, r := range t {
		if !(r >= '0' && r <= '9' || r == '.' || r == ',' || (i == 0 && (r == '-' || r == '+'))) {
			return 0, false
		}
	}
	dot, comma := strings.LastIndex(t, "."), strings.LastIndex(t, ",")
	switch {
	case dot >= 0 && comma >= 0:
		if comma > dot { // 1.234,56
			t = strings.ReplaceAll(t, ".", "")
			t = strings.Replace(t, ",", ".", 1)
		} else { // 1,234.56
			t = strings.ReplaceAll(t, ",", "")
		}
	case comma >= 0:
		if strings.Count(t, ",") == 1 && len(t)-comma-1 != 3 { // 1,5
			t = strings.Replace(t, ",", ".", 1)
		} else { // 1,234 / 1,234,567
			t = strings.ReplaceAll(t, ",", "")
		}
	case strings.Count(t, ".") > 1: // 1.234.567
		t = strings.ReplaceAll(t, ".", "")
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, false
	}
	if pct {
		f /= 100
	}
	return f, true
}
