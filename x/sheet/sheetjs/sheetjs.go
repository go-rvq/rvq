// Package sheetjs is the calculation of a table's formulas as the browser
// asks it (go-rvq/rvq#37): a request of JSON — the table's cells, its
// header, its name, the names of its columns, the style of its formulas —
// answered with the values the cells show and why a formula failed; the
// references of the formulas moved (Rewrite) or a column renamed
// (RenameColumn). Pure: the wasm of the table builder (x/sheet/wasm: sheet,
// sheetgad) wraps it, the server can answer the same.
package sheetjs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/go-rvq/rvq/x/sheet"
)

// Request is a table to calculate.
type Request struct {
	// Style of its formulas: "sheet" (Excel's, the default) or "gad".
	Style   string     `json:"style"`
	Name    string     `json:"name"`
	Header  bool       `json:"header"`
	Columns []string   `json:"columns"`
	Cells   [][]string `json:"cells"`
	// Before and After are rows out of the data (sheet.Table's).
	Before int `json:"before,omitempty"`
	After  int `json:"after,omitempty"`
	// Now is the day of TODAY (2006-01-02); empty, today.
	Now string `json:"now"`
}

// Response is what its cells show: Values (rows of columns), Errors (the
// cell "r,c": why its formula failed), Places (where in its text, when it is
// known), Error (the request not understood).
type Response struct {
	Values [][]string             `json:"values"`
	Errors map[string]string      `json:"errors,omitempty"`
	Places map[string]sheet.Place `json:"places,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

// Engines are the styles other than Excel's, by name: an Engine made for
// each calculation (sheetgad's registers "gad").
var Engines = map[string]func() sheet.Engine{}

// Evaluate answers the request req (JSON) with its Response (JSON).
func Evaluate(req []byte) []byte {
	var r Request
	if err := json.Unmarshal(req, &r); err != nil {
		return answer(Response{Error: fmt.Sprintf("sheetjs: %v", err)})
	}
	return answer(Calculate(r))
}

// Calculate is the Response of r.
func Calculate(r Request) Response {
	t := &sheet.Table{Name: r.Name, Header: r.Header, Columns: r.Columns, Cells: r.Cells, Before: r.Before, After: r.After}
	if r.Now != "" {
		if day, err := time.Parse("2006-01-02", r.Now); err == nil {
			t.Now = func() time.Time { return day }
		}
	}
	if r.Style != "" && r.Style != "sheet" {
		mk := Engines[r.Style]
		if mk == nil {
			return Response{Error: fmt.Sprintf("sheetjs: no style %q here", r.Style)}
		}
		t.Engine = mk()
	}
	res := sheet.Evaluate(t)
	out := Response{Values: make([][]string, len(res.Values))}
	for i, row := range res.Values {
		out.Values[i] = make([]string, len(row))
		for j, v := range row {
			out.Values[i][j] = v.String()
		}
	}
	if len(res.Errors) > 0 {
		out.Errors = map[string]string{}
		for rc, why := range res.Errors {
			out.Errors[strconv.Itoa(rc[0])+","+strconv.Itoa(rc[1])] = why
		}
	}
	if len(res.Places) > 0 {
		out.Places = map[string]sheet.Place{}
		for rc, at := range res.Places {
			out.Places[strconv.Itoa(rc[0])+","+strconv.Itoa(rc[1])] = at
		}
	}
	return out
}

func answer(r Response) []byte {
	b, _ := json.Marshal(r)
	return b
}

// Rewrite is the formula src after an insertion (count > 0) or a deletion
// (count < 0) of rows ("rows") or columns ("cols") at at.
func Rewrite(src, axis string, at, count int) string {
	ax := sheet.Rows
	if axis == "cols" {
		ax = sheet.Cols
	}
	return sheet.Rewrite(src, sheet.Edit{Axis: ax, At: at, Count: count})
}

// RenameColumn is the formula src with the column old named new.
func RenameColumn(src, old, new string) string { return sheet.RenameColumn(src, old, new) }
