package datachart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"flag"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// update writes the SVGs of reference again: go test ./x/datachart -update
var update = flag.Bool("update", false, "write the SVGs of reference again")

// the tables of the examples (a Sheet's drawn values)
var (
	sales = TableOf([][]string{
		{"Mês", "Vendas", "Meta", "Devoluções"},
		{"Jan", "120", "100", "12"},
		{"Fev", "90", "100", "8"},
		{"Mar", "150", "120", "15"},
		{"Abr", "1.210,5", "130", "20"},
	})
	states = TableOf([][]string{
		{"Estado", "População"},
		{"São Paulo", "46"},
		{"Minas Gerais", "21"},
		{"Rio de Janeiro", "17"},
		{"Bahia", "15"},
		{"Paraná", "11"},
	})
	cities = TableOf([][]string{
		{"Cidade", "Área", "Densidade", "População"},
		{"A", "120", "80", "9600"},
		{"B", "300", "45", "13500"},
		{"C", "75", "210", "15750"},
		{"D", "40", "30", "1200"},
	})
)

// cases are the examples of every type and variant (the user docs show them).
var cases = []struct {
	name  string
	spec  Spec
	table Table
}{
	{"bar-vertical", Spec{Type: Bar, X: "Mês", Y: []string{"Vendas"}, Title: "Vendas por mês", Alt: "Vendas de janeiro a abril", Labels: true, Locale: "pt-BR"}, sales},
	{"bar-horizontal", Spec{Type: Bar, Horizontal: true, X: "Estado", Y: []string{"População"}, Sort: "-y", Alt: "População por estado", Labels: true, Axes: Axes{Y: "milhões de habitantes"}}, states},
	{"bar-grouped", Spec{Type: Bar, X: "Mês", Y: []string{"Vendas", "Meta"}, Alt: "Vendas e meta por mês", Axes: Axes{X: "Mês", Y: "Unidades"}}, sales},
	{"bar-stacked", Spec{Type: Bar, Stack: StackStack, X: "Mês", Y: []string{"Meta", "Devoluções"}, Alt: "Meta e devoluções empilhadas", Labels: true}, sales},
	{"bar-percent", Spec{Type: Bar, Stack: StackPercent, X: "Mês", Y: []string{"Meta", "Devoluções"}, Alt: "Participação de meta e devoluções", Labels: true}, sales},
	{"line", Spec{Type: Line, X: "Mês", Y: []string{"Meta"}, Alt: "Meta por mês"}, sales},
	{"line-multi-markers", Spec{Type: Line, X: "Mês", Y: []string{"Meta", "Devoluções"}, Markers: true, Alt: "Meta e devoluções por mês"}, sales},
	{"line-smooth", Spec{Type: Line, X: "Mês", Y: []string{"Meta"}, Smooth: true, Markers: true, Labels: true, Alt: "Meta por mês, suavizada"}, sales},
	{"area", Spec{Type: Area, X: "Mês", Y: []string{"Meta"}, Alt: "Meta por mês, em área"}, sales},
	{"area-stacked", Spec{Type: Area, Stack: StackStack, X: "Mês", Y: []string{"Meta", "Devoluções"}, Alt: "Meta e devoluções, área empilhada"}, sales},
	{"pie", Spec{Type: Pie, X: "Estado", Y: []string{"População"}, Labels: true, Alt: "Participação de cada estado"}, states},
	{"donut", Spec{Type: Donut, X: "Estado", Y: []string{"População"}, Labels: true, Limit: 3, Sort: "-y", Alt: "Os três estados mais populosos"}, states},
	{"scatter", Spec{Type: Scatter, X: "Área", Y: []string{"Densidade"}, Alt: "Densidade pela área", Axes: Axes{X: "Área (km²)", Y: "hab/km²"}}, cities},
	{"bubbles", Spec{Type: Scatter, X: "Área", Y: []string{"Densidade"}, Size: "População", Alt: "Densidade pela área, o tamanho pela população"}, cities},
}

// Every type and variant drawn as its SVG of reference (testdata), well
// formed, deterministic, its title and description.
func TestRender(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spec := c.spec
			got, err := Render(&spec, c.table)
			if err != nil {
				t.Fatal(err)
			}
			again, _ := Render(&spec, c.table)
			if got != again {
				t.Fatal("not deterministic")
			}
			wellFormed(t, got)
			if !strings.Contains(got, "<desc id=\"dc-d\">"+esc(spec.Alt)+"</desc>") {
				t.Error("no description")
			}
			file := filepath.Join("testdata", c.name+".svg")
			if *update {
				if err := os.WriteFile(file, []byte(got+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("%v (go test -update)", err)
			}
			if strings.TrimSpace(string(want)) != got {
				t.Errorf("not as %s (go test -update writes it again)", file)
			}
		})
	}
}

func wellFormed(t *testing.T, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("not well formed: %v", err)
		}
	}
}

// The texts of a table escaped; the numbers of every format read.
func TestEscapeAndNumbers(t *testing.T) {
	tb := TableOf([][]string{{"<b>x</b>", "v"}, {"<script>", "1"}, {"a&b", "2"}})
	got, err := Render(&Spec{Type: Bar, X: "<b>x</b>", Y: []string{"v"}, Title: `"<t>"`, Alt: "a<b"}, tb)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<script>") || strings.Contains(got, "<b>") {
		t.Fatalf("not escaped: %s", got)
	}
	// no {{ }} of a title, a category, a series (a page compiled by Vue)
	tb = TableOf([][]string{{"c", "{{ s }}"}, {"{{ constructor }}", "1"}, {"{{{ x }}}", "2"}, {"{{{{ y }}}}", "3"}})
	got, _ = Render(&Spec{Type: Bar, X: "c", Y: []string{"{{ s }}"}, Title: "{{ t }}", Alt: "{{a}}", Axes: Axes{X: "{{x}}"}}, tb)
	if strings.Contains(got, "{{") || strings.Contains(got, "}}") {
		t.Fatalf("mustaches: %s", got)
	}
	for in, want := range map[string]float64{"1.234,5": 1234.5, "1,234.5": 1234.5, "12,5": 12.5, "1,234": 1234, "R$ 10": 10, "12%": 12, "-3": -3, "1.000.000": 1e6} {
		if v, ok := Number(in); !ok || v != want {
			t.Errorf("Number(%q) = %v %v, want %v", in, v, ok, want)
		}
	}
	for _, bad := range []string{"abc", "Item 3", "Sete 7", "3 de maio", "a1b2"} {
		if _, ok := Number(bad); ok {
			t.Errorf("%q a number", bad)
		}
	}
	for in, want := range map[string]float64{"5 kg": 5, "US$ 3,50": 3.5, "€10": 10, "12 m²": 12} {
		if v, ok := Number(in); !ok || v != want {
			t.Errorf("Number(%q) = %v %v, want %v", in, v, ok, want)
		}
	}
	if s := formatOf("pt-BR").format(1234.5, 1); s != "1.234,5" {
		t.Errorf("pt: %s", s)
	}
	if s := formatOf("en").format(-1234567, 0); s != "-1,234,567" {
		t.Errorf("en: %s", s)
	}
}

// The rows aggregated by category, filtered, sorted and cut.
func TestPrepare(t *testing.T) {
	tb := TableOf([][]string{{"Cat", "V"}, {"a", "1"}, {"b", "5"}, {"a", "3"}, {"c", "2"}, {"b", "x"}})
	p, err := prepare(&Spec{Type: Bar, X: "Cat", Y: []string{"V"}, Aggregate: AggSum, Sort: "-y", Limit: 2}, tb)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(p.Categories, ",") != "b,a" || p.Series[0].Values[0] != 5 || p.Series[0].Values[1] != 4 {
		t.Fatalf("sum: %+v", p)
	}
	p, _ = prepare(&Spec{Type: Bar, X: "Cat", Y: []string{"V"}, Aggregate: AggMean, Filters: []Filter{{Column: "Cat", Op: "!=", Value: "c"}}}, tb)
	if strings.Join(p.Categories, ",") != "a,b" || p.Series[0].Values[0] != 2 {
		t.Fatalf("mean, filter: %+v", p)
	}
	if _, err := prepare(&Spec{Type: Bar, X: "Nope", Y: []string{"V"}}, tb); err == nil {
		t.Fatal("a column not there")
	}
	if err := (&Spec{Type: "radar", X: "a", Y: []string{"b"}}).Check(); err == nil {
		t.Fatal("a type not known")
	}
	// a filter of a column not there, an operator not known: errors (never
	// the rows all shown)
	if _, err := prepare(&Spec{Type: Bar, X: "Cat", Y: []string{"V"}, Filters: []Filter{{Column: "Nope", Op: "=", Value: "a"}}}, tb); err == nil {
		t.Fatal("a filter of a column not there")
	}
	if err := (&Spec{Type: Bar, X: "a", Y: []string{"b"}, Filters: []Filter{{Column: "a", Op: "~", Value: "x"}}}).Check(); err == nil {
		t.Fatal("an operator not known")
	}
}

// A size too small refused; the smallest one drawn, its labels in a finite
// loop, many categories.
func TestSizes(t *testing.T) {
	for _, w := range []int{1, 60, 72, 159} {
		if err := (&Spec{Type: Bar, X: "Mês", Y: []string{"Vendas"}, Width: w}).Check(); err == nil {
			t.Errorf("width %d accepted", w)
		}
	}
	grid := [][]string{{"c", "v"}}
	for i := 0; i < 400; i++ {
		grid = append(grid, []string{"categoria " + strconv.Itoa(i), strconv.Itoa(i)})
	}
	for _, typ := range Types {
		spec := &Spec{Type: typ, X: "c", Y: []string{"v"}, Width: MinSize, Height: MinSize, Axes: Axes{X: "x", Y: "y"}, Title: "t"}
		if typ == Scatter {
			spec.X = "v"
		}
		if _, err := Render(spec, TableOf(grid)); err != nil {
			t.Errorf("%s: %v", typ, err)
		}
	}
}

// A chart's PNG: a picture of the width asked, its height in proportion.
func TestPNG(t *testing.T) {
	for _, c := range cases {
		spec := c.spec
		svg, err := Render(&spec, c.table)
		if err != nil {
			t.Fatal(err)
		}
		data, err := PNG(svg, 240)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if b := img.Bounds(); b.Dx() != 240 || b.Dy() != 135 {
			t.Errorf("%s: %v", c.name, b)
		}
	}
	if _, err := PNG("<svg/>", 5); err == nil {
		t.Error("a width too small")
	}
	if _, err := PNG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 100000"></svg>`, 2000); err == nil {
		t.Error("a picture too tall")
	}
}
