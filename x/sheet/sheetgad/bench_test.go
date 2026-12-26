package sheetgad

import (
	"strconv"
	"testing"

	"github.com/go-rvq/rvq/x/sheet"
)

// benchTable is a table of n rows: a calculated column of each row and a
// column of totals of the others.
func benchTable(n int) [][]string {
	cells := [][]string{{"a", "b", "c", "t"}}
	for i := 0; i < n; i++ {
		t := ""
		if i < 5 {
			t = `=sum(col.a) + max(col.b) - count(range("A2:A50"))`
		}
		cells = append(cells, []string{strconv.Itoa(i), strconv.Itoa(i % 7), "=row.a * row.b + cell(\"A2\")", t})
	}
	return cells
}

func BenchmarkFormulas(b *testing.B) {
	cells := benchTable(500)
	b.ReportAllocs()
	for b.Loop() {
		res := sheet.Evaluate(&sheet.Table{Header: true, Cells: cells, Engine: New()})
		if len(res.Errors) > 0 {
			b.Fatal(res.Errors)
		}
	}
}
