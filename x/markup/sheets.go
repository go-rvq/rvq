package markup

import (
	stdhtml "html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-rvq/rvq/x/sheet"
	"github.com/go-rvq/rvq/x/sheet/sheetgad"
)

// The Sheets of a text (go-rvq/rvq#37): a table whose cells have formulas —
// the table builder's: in GFM a cell <!--=formula-->value and the options in a
// comment before the table (<!--table formulas=gad name=Vendas cols=v,q
// pinned-->); in HTML (and the rich text editor's) data-formula on the cell,
// data-formulas, data-name, data-cols, data-pinned on the table —, drawn of
// its values: the ones written beside the formulas (calculated in the
// browser), or calculated here when they must be — a Sheet not fixed whose
// formulas ask the day (TODAY, HOJE), or a formula with no value (a text not
// written by the editor) —. The formulas and the options are not drawn.

var (
	// sheetTableRe is a table, with the comment of its options before it
	sheetTableRe = regexp.MustCompile(`(?is)(<!--table\b([^>]*?)-->\s*)?<table\b([^>]*)>(.*?)</table>`)
	sheetRowRe   = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	sheetCellRe  = regexp.MustCompile(`(?is)<(t[hd])\b([^>]*)>(.*?)</t[hd]>`)
	// a formula: in the cell's comment, or its data-formula
	sheetCommentRe = regexp.MustCompile(`(?s)^(\s*(?:<p>)?\s*)<!--(=.*?)-->`)
	sheetAttrRe    = regexp.MustCompile(`(?i)\sdata-formula\s*=\s*"([^"]*)"`)
	sheetTodayRe   = regexp.MustCompile(`(?i)\b(TODAY|HOJE)\s*\(`)
	sheetSpanRe    = regexp.MustCompile(`(?i)\b(colspan|rowspan)\s*=\s*"?(\d+)`)
	// the options of a Sheet: of its comment (k=v, k) or its HTML (data-k="v")
	sheetOptRe = regexp.MustCompile(`(?i)(?:^|\s)(?:data-)?(formulas|name|cols|pinned)(?:\s*=\s*"?([^"\s>]*)"?)?`)
)

// sheetCell is a cell of a Sheet as written: where its text is in the
// table's HTML, its formula, its row and column in the grid.
type sheetCell struct {
	start, end int // its inner HTML in the table's
	formula    string
	value      string // its inner HTML, the comment out
	r, c       int
}

// sheetNow is the clock of the Sheets calculated here (TODAY): tests set it.
var sheetNow = time.Now

// Sheets draws the Sheets of html — a page drawn of rich texts by other
// means than Render (a site's templates) —: their values, calculated when
// they must be; the formulas and options out. HTML with none, as it is.
func Sheets(html string) string { return sheets(html) }

// MaxSheets is the most Sheets of a text calculated here, and SheetsTime
// the time they take, all of them: the others drawn as written.
const (
	MaxSheets  = 16
	SheetsTime = 3 * time.Second
)

// sheets draws the Sheets of html (made of a text, before the policy).
func sheets(html string) string {
	if !strings.Contains(html, "<!--=") && !strings.Contains(html, "data-formula") {
		return html
	}
	calculated, deadline := 0, time.Now().Add(SheetsTime)
	return sheetTableRe.ReplaceAllStringFunc(html, func(m string) string {
		g := sheetTableRe.FindStringSubmatch(m)
		opts, tableAttrs, inner := g[2]+" "+g[3], g[3], g[4]
		cells, grid, header := sheetGrid(inner)
		var formulas []*sheetCell
		for _, c := range cells {
			if c.formula != "" {
				formulas = append(formulas, c)
			}
		}
		if len(formulas) == 0 {
			return m
		}
		o := sheetOptions(opts)
		if !o.pinned && sheetMustCalc(formulas) && calculated < MaxSheets && time.Now().Before(deadline) {
			calculated++
			sheetCalc(cells, grid, header, o)
		}
		// the values in place of the cells' texts (from the end: the indexes
		// of the ones before kept)
		out := inner
		for i := len(cells) - 1; i >= 0; i-- {
			c := cells[i]
			if c.formula != "" {
				out = out[:c.start] + c.value + out[c.end:]
			}
		}
		out = sheetAttrRe.ReplaceAllString(out, "")
		return "<table" + tableAttrs + ">" + out + "</table>"
	})
}

type sheetOpts struct {
	gad    bool
	name   string
	cols   []string
	pinned bool
}

func sheetOptions(s string) sheetOpts {
	var o sheetOpts
	for _, m := range sheetOptRe.FindAllStringSubmatch(s, -1) {
		switch strings.ToLower(m[1]) {
		case "formulas":
			o.gad = m[2] == "gad"
		case "name":
			o.name = m[2]
		case "cols":
			o.cols = strings.Split(m[2], ",")
		case "pinned":
			o.pinned = true
		}
	}
	return o
}

// sheetMustCalc says the Sheet's values must be calculated here: a formula
// asks the day, or has no value.
func sheetMustCalc(formulas []*sheetCell) bool {
	for _, c := range formulas {
		if sheetTodayRe.MatchString(c.formula) || strings.TrimSpace(tags.ReplaceAllString(c.value, "")) == "" {
			return true
		}
	}
	return false
}

// sheetGrid reads the cells of a table's inner HTML, in the grid of the
// table builder (a merged cell takes its rows and columns: the ones it
// covers empty); header, its first row of th.
func sheetGrid(inner string) (cells []*sheetCell, grid [][]string, header bool) {
	taken := map[[2]int]bool{}
	for r, row := range sheetRowRe.FindAllStringSubmatchIndex(inner, -1) {
		rowHTML := inner[row[2]:row[3]]
		c := 0
		allTh := true
		any := false
		for _, cm := range sheetCellRe.FindAllStringSubmatchIndex(rowHTML, -1) {
			any = true
			tag, attrs := strings.ToLower(rowHTML[cm[2]:cm[3]]), rowHTML[cm[4]:cm[5]]
			if tag != "th" {
				allTh = false
			}
			for taken[[2]int{r, c}] {
				c++
			}
			cs, rs := 1, 1
			for _, sp := range sheetSpanRe.FindAllStringSubmatch(attrs, -1) {
				n, _ := strconv.Atoi(sp[2])
				if n > 1 && n <= 1000 {
					if strings.EqualFold(sp[1], "colspan") {
						cs = n
					} else {
						rs = n
					}
				}
			}
			// the positions a table takes, at most sheet.MaxCells: a larger one
			// is not a Sheet calculated here (its values as written)
			if len(taken)+rs*cs > sheet.MaxCells {
				return nil, nil, false
			}
			for i := 0; i < rs; i++ {
				for j := 0; j < cs; j++ {
					taken[[2]int{r + i, c + j}] = true
				}
			}
			cell := &sheetCell{start: row[2] + cm[6], end: row[2] + cm[7], value: rowHTML[cm[6]:cm[7]], r: r, c: c}
			if f := sheetAttrRe.FindStringSubmatch(attrs); f != nil {
				cell.formula = stdhtml.UnescapeString(f[1])
			} else if f := sheetCommentRe.FindStringSubmatch(cell.value); f != nil {
				cell.formula = strings.ReplaceAll(f[2], "--&gt;", "-->")
				cell.value = f[1] + cell.value[len(f[0]):]
			}
			cells = append(cells, cell)
			for len(grid) <= r {
				grid = append(grid, nil)
			}
			for len(grid[r]) <= c {
				grid[r] = append(grid[r], "")
			}
			if cell.formula != "" {
				grid[r][c] = cell.formula
			} else {
				grid[r][c] = strings.TrimSpace(stdhtml.UnescapeString(tags.ReplaceAllString(cell.value, "")))
			}
			c += cs
		}
		if r == 0 {
			header = any && allTh
		}
	}
	// the rectangle calculated (rows × the widest), not only the positions
	// taken: larger than sheet.MaxCells, not a Sheet calculated here
	width := 0
	for _, row := range grid {
		width = max(width, len(row))
	}
	if len(grid) > 0 && width > sheet.MaxCells/len(grid) {
		return nil, nil, false
	}
	return
}

// sheetCalc calculates the Sheet (rvq's x/sheet; gad's style, sheetgad):
// the values of its formula cells, escaped, in place of theirs.
func sheetCalc(cells []*sheetCell, grid [][]string, header bool, o sheetOpts) {
	t := &sheet.Table{Name: o.name, Header: header, Columns: o.cols, Cells: grid, Now: sheetNow}
	if o.gad {
		t.Engine = sheetgad.New()
	}
	res := sheet.Evaluate(t)
	for _, c := range cells {
		if c.formula == "" || c.r >= len(res.Values) || c.c >= len(res.Values[c.r]) {
			continue
		}
		v := stdhtml.EscapeString(res.Values[c.r][c.c].String())
		// in its paragraph, when the cell's text was in one (the rich text's)
		if strings.HasPrefix(strings.TrimSpace(c.value), "<p>") {
			v = "<p>" + v + "</p>"
		}
		c.value = v
	}
}

// SheetGrid is the grid of the first table of html (a text rendered: its
// Sheets drawn) as text — each cell's, its tags out, unescaped; a merged
// cell in its first position, the ones it covers empty —, and whether its
// first row is the header (of th). No table, nil.
func SheetGrid(html string) (rows [][]string, header bool) {
	m := sheetTableRe.FindStringSubmatch(sheets(html))
	if m == nil {
		return nil, false
	}
	cells, grid, header := sheetGrid(m[4])
	if grid == nil {
		return nil, false
	}
	width := 0
	for _, row := range grid {
		width = max(width, len(row))
	}
	rows = make([][]string, len(grid))
	for i := range grid {
		rows[i] = make([]string, width)
	}
	for _, c := range cells {
		rows[c.r][c.c] = strings.TrimSpace(stdhtml.UnescapeString(tags.ReplaceAllString(strings.ReplaceAll(c.value, "<br>", " "), "")))
	}
	return rows, header
}
