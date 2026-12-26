package markup

import (
	"strings"
	"testing"
	"time"
)

// The Sheets of a text drawn: their values as written (calculated in the
// browser), the formulas and options not drawn; calculated here when a
// formula asks the day or has no value — not when the Sheet is fixed —, in
// the grid of its merged cells; gad's style too; the text of the search
// without the formulas.
func TestSheets(t *testing.T) {
	sheetNow = func() time.Time { return time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC) }
	defer func() { sheetNow = time.Now }()

	// GFM: the values written, the comments out
	md := "| valor | qtd | total |\n| --- | --- | --- |\n| 10 | 3 | <!--=[@valor]*[@qtd]-->30 |\n| 5 | 4 | <!--=[@valor]*[@qtd]-->20 |"
	out := Render(Markdown, md)
	if !strings.Contains(out, "<td>30</td>") || !strings.Contains(out, "<td>20</td>") || strings.Contains(out, "<!--") {
		t.Errorf("GFM: %s", out)
	}
	// a value written is drawn as it is (not calculated again)
	if out := Render(Markdown, strings.Replace(md, "-->30", "-->31", 1)); !strings.Contains(out, "<td>31</td>") {
		t.Errorf("the value written: %s", out)
	}
	// no value (a text not written by the editor): calculated
	if out := Render(Markdown, strings.Replace(md, "-->30", "-->", 1)); !strings.Contains(out, "<td>30</td>") {
		t.Errorf("no value: %s", out)
	}
	// the day: calculated (TODAY's serial number); fixed: as written
	today := "| d |\n| --- |\n| <!--=TEXT(TODAY(),\"dd/mm/yyyy\")-->01/01/2000 |"
	if out := Render(Markdown, today); !strings.Contains(out, "18/12/2026") {
		t.Errorf("TODAY: %s", out)
	}
	if out := Render(Markdown, "<!--table pinned-->\n"+today); !strings.Contains(out, "01/01/2000") || strings.Contains(out, "<!--") {
		t.Errorf("fixed: %s", out)
	}
	// the options: the name of the Sheet, gad's style
	named := "<!--table name=Vendas-->\n| v | s |\n| --- | --- |\n| 2 | <!--=SUM(Vendas[v])--> |\n| 3 | |"
	if out := Render(Markdown, named); !strings.Contains(out, "<td>5</td>") {
		t.Errorf("named: %s", out)
	}
	gad := "<!--table formulas=gad-->\n| v | t |\n| --- | --- |\n| 2 | <!--=row.v * 10--> |"
	if out := Render(Markdown, gad); !strings.Contains(out, "<td>20</td>") {
		t.Errorf("gad: %s", out)
	}

	// HTML (rich): data-formula, merged cells, its paragraph kept
	rich := `<table><tbody><tr><th colspan="2"><p>a</p></th><th><p>c</p></th></tr>` +
		`<tr><td><p>1</p></td><td><p>2</p></td><td data-formula="=A2+B2"><p></p></td></tr></tbody></table>`
	out = Render(Rich, rich)
	if !strings.Contains(out, "<td><p>3</p></td>") || strings.Contains(out, "data-formula") {
		t.Errorf("rich: %s", out)
	}

	// the search: the values, not the formulas
	if s := Text(Markdown, "<!--table name=X-->\n"+md); strings.Contains(s, "<!--") || !strings.Contains(s, "30") || strings.Contains(s, "name=X") {
		t.Errorf("text: %q", s)
	}
	// a table with no formula: as it was
	if out := Render(Markdown, "| a |\n| --- |\n| 1 |"); !strings.Contains(out, "<td>1</td>") {
		t.Errorf("plain: %s", out)
	}
	// spans that would take millions of positions: not calculated, drawn as
	// written (no exhaustion)
	huge := `<table><tbody><tr><td colspan="1000" rowspan="1000">x</td></tr><tr><td data-formula="=1+1"><p>7</p></td></tr></tbody></table>`
	for i := 0; i < 3; i++ {
		huge = strings.Replace(huge, "</tbody>", `<tr><td colspan="1000" rowspan="1000">y</td></tr></tbody>`, 1)
	}
	if out := Render(Rich, huge); !strings.Contains(out, "<p>7</p>") {
		t.Errorf("huge: %s", out)
	}
	// a ragged grid: one row very wide, many narrow — its rectangle beyond
	// the limit, not calculated
	wide := `<table><tbody><tr>` + strings.Repeat(`<td colspan="1000">w</td>`, 200) + `</tr>` +
		strings.Repeat(`<tr><td>n</td></tr>`, 300) + `<tr><td data-formula="=1+1"><p>9</p></td></tr></tbody></table>`
	if out := Render(Rich, wide); !strings.Contains(out, "<p>9</p>") {
		t.Errorf("ragged: not as written")
	}
	// more Sheets than MaxSheets: the others as written
	one := "| a | b |\n| --- | --- |\n| 1 | <!--=A2+1--> |\n\n"
	out = Render(Markdown, strings.Repeat(one, MaxSheets+2))
	if n := strings.Count(out, "<td>2</td>"); n != MaxSheets {
		t.Errorf("calculated %d Sheets, want %d", n, MaxSheets)
	}
}

// A table collapsed in the editor (go-rvq/rvq#37) is drawn whole on the
// page: its mark (the comment, data-collapsed) not drawn.
func TestCollapsedDrawnWhole(t *testing.T) {
	out := Render(Markdown, "<!--table collapsed-->\n| a |\n| --- |\n| 1 |")
	if !strings.Contains(out, "<td>1</td>") || strings.Contains(out, "<!--") || strings.Contains(out, "collapsed") {
		t.Errorf("GFM: %s", out)
	}
	out = Render(Rich, `<table data-collapsed=""><tbody><tr><td><p>1</p></td></tr></tbody></table>`)
	if !strings.Contains(out, "<td><p>1</p></td>") || strings.Contains(out, "collapsed") {
		t.Errorf("rich: %s", out)
	}
}

// The grid of a Sheet as text: its values drawn (the formulas out), its
// header.
func TestSheetGrid(t *testing.T) {
	html := Render(Markdown, "| Ano | Valor |\n|---|---|\n| 2024 | **10** |\n| 2025 | <!--=B2*2-->20 |\n")
	rows, header := SheetGrid(html)
	want := [][]string{{"Ano", "Valor"}, {"2024", "10"}, {"2025", "20"}}
	if !header || len(rows) != 3 || rows[2][1] != "20" || rows[1][1] != "10" || rows[0][0] != want[0][0] {
		t.Fatalf("grid: %v %v", rows, header)
	}
	if rows, _ := SheetGrid("<p>none</p>"); rows != nil {
		t.Fatalf("no table: %v", rows)
	}
}
