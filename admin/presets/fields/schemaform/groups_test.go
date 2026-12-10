package schemaform

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// rowsOf are the fields of s by their rows: "a|b+c" — b and c a group.
func rowsOf(s *Schema) string {
	var out []string
	for _, row := range Rows(s.Fields) {
		var cols []string
		for _, f := range row {
			c := f.Name
			if f.Row != 0 {
				c += fmt.Sprintf("@%g", f.Percent)
			}
			cols = append(cols, c)
		}
		out = append(out, strings.Join(cols, "+"))
	}
	return strings.Join(out, "|")
}

// A group — `{ … }` in the body, the field `$N` — is no field of the form:
// its fields are, in its place, the columns of one row, each at its share
// (`[width=N]` of 5; the ones with none share what is left).
func TestGroupsAreRows(t *testing.T) {
	s, err := Parse(`export class default { a str; { [width=2] b str; c str; d? int }; e str; { f str; g str } }`)
	if err != nil {
		t.Fatal(err)
	}
	if got := rowsOf(s); got != "a|b@40+c@30+d@30|e|f@50+g@50" {
		t.Errorf("rows: %s", got)
	}
	// a class's too, a parent's rows after its own numbering
	cls := runClass(t, New(), `
class P { { x str; y str } }
export class default { *P; { a str; [width=4] b str }; c str }`, nil)
	if got := rowsOf(cls); got != "x@50+y@50|a@20+b@80|c" {
		t.Errorf("class rows: %s", got)
	}
	if cls.Fields[0].Row == cls.Fields[2].Row {
		t.Error("the parent's group and the class's are one row")
	}
}

// The widths are whole units of 5, and a row is whole: refused otherwise,
// saying which group and fields.
func TestGroupWidthsRefused(t *testing.T) {
	for src, want := range map[string]string{
		`export class default { { [width=0] a str; b str } }`:           "from 1 to 5",
		`export class default { { [width=6] a str } }`:                  "from 1 to 5",
		`export class default { { [width=3] a str; [width=3] b str } }`: "more than 5",
		`export class default { { [width=2] a str; [width=2] b str } }`: "not 5",
		`export class default { { [width=5] a str; b str } }`:           "none left",
		`export class default { { a str; { b str } } }`:                 "a group inside",
	} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", src, err, want)
		}
	}
}

// What a group holds is its record's: posted and read back by the record's
// keys, with no name of the group.
func TestGroupValuesAreTheRecords(t *testing.T) {
	s, err := Parse(`export class default { a str; { b str; c? int } }`)
	if err != nil {
		t.Fatal(err)
	}
	v := s.Decode(url.Values{"Value.a": {"1"}, "Value.b": {"2"}, "Value.c": {"3"}}, "Value")
	got, _ := json.Marshal(v)
	if string(got) != `{"a":"1","b":"2","c":3}` {
		t.Errorf("decoded: %s", got)
	}
}

// A group is drawn as a row of columns, each field bound to the record's
// key; the detail too.
func TestGroupDrawn(t *testing.T) {
	got := render(t, New(), `export class default { a str; { [width=2] b str; c str } }`)
	for _, want := range []string{
		`data-schemaform-row`,
		`data-schemaform-column='b'`, `--sf-col: 40%`,
		`data-schemaform-column='c'`, `--sf-col: 60%`,
		`v-model='form["Value"].b'`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in:\n%.3000s", want, got)
		}
	}
	if strings.Contains(got, "$1") {
		t.Error("the group's name is drawn")
	}
}

// `[tabs] { … }` is a group of tabs, `[steps] { … }` of steps (`[steps,
// vertical]` down the page): each field a tab, a step; no widths to share.
func TestGroupTabsAndSteps(t *testing.T) {
	s, err := Parse(`class Person { name str }
export class default {
	[tabs] { [label="Person", icon="mdi-account"] person Person; [width=9] other? str }
	[steps, vertical] { a str; b str }
	[steps] { c str }
	d str
}`)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Fields
	if g := f[0].Group; g == nil || g.Kind != GroupTabs || f[1].Group != g {
		t.Errorf("tabs: %+v", f[0].Group)
	}
	if g := f[2].Group; g == nil || g.Kind != GroupSteps || !g.Vertical {
		t.Errorf("vertical steps: %+v", g)
	}
	if g := f[4].Group; g == nil || g.Kind != GroupSteps || g.Vertical {
		t.Errorf("steps: %+v", g)
	}
	if f[5].Group != nil || f[5].Row != 0 {
		t.Errorf("d is of no group: %+v", f[5])
	}

	got := render(t, New(), `class Person { name str }
export class default {
	[tabs] { [label="Person", icon="mdi-account"] person Person; other? str }
	[steps] { a str; b str }
}`)
	for _, want := range []string{
		`data-schemaform-tabs='$1'`, `data-schemaform-tab='person'`, `Person`, `mdi-account`,
		`v-show='locals.tab === 1'`, `data-schemaform-steps='$2'`, `2. B`, `locals.tab++`,
		`v-model='form["Value"].other'`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in:\n%.4000s", want, got)
		}
	}
}

// The blocks of tabs of a record — a class's `[tabs]` after its parent's
// (embedded), a field between them or not — are one bar of tabs, at the
// first's place; the field after it.
func TestTabsOneBar(t *testing.T) {
	got := render(t, New(), `class P { [tabs] { [label="Pg"] page str; [label="Tx"] text str } }
export class default {
	*P
	[tabs] { [label="M"] m str }
}`)
	if n := strings.Count(got, "data-schemaform-tabs="); n != 1 || strings.Count(got, "data-schemaform-tab=") != 3 {
		t.Errorf("one bar of three tabs: %d bars\n%.3000s", n, got)
	}
	got = render(t, New(), `export class default {
	[tabs] { [label="A"] a str }
	between str
	[tabs] { [label="B"] b str }
}`)
	if n := strings.Count(got, "data-schemaform-tabs="); n != 1 || strings.Count(got, "data-schemaform-tab=") != 2 ||
		strings.Index(got, "data-schemaform-tab='b'") > strings.Index(got, `form["Value"].between`) {
		t.Errorf("a field between: %d bars\n%.3000s", n, got)
	}
}

// `[tabs]` before a class: each field of it that is a form of its own — a
// record, a list of records, a parent's too — a tab, in one bar; the other
// fields where they are; the value as it was (no group).
func TestClassTabs(t *testing.T) {
	src := `class Page { size str }
class Notes { where str }
class P { [label="Página", icon="mdi-file-outline"] page Page; [label="Notas"] notes Notes }
[tabs]
export class default {
	*P
	[label="Ímpar"] recto bool
	[label="Pessoas"] people? []Page
}`
	got := render(t, New(), src)
	if n := strings.Count(got, "data-schemaform-tabs="); n != 1 || strings.Count(got, "data-schemaform-tab=") != 3 {
		t.Errorf("one bar of three tabs: %d bars\n%.3000s", n, got)
	}
	for _, want := range []string{"Página", "mdi-file-outline", "Notas", "Pessoas", `form["Value"].recto`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s", want)
		}
	}
	if strings.Contains(got, "data-schemaform-tab='recto'") {
		t.Error("a field of its own a tab")
	}
	// in its tab, a record its fields as the tab's own: no label over them
	// (the tab's), not set in; its fields' labels as they are
	if n := strings.Count(got, "Página"); n != 1 || strings.Contains(got, nestedRecordClass) || !strings.Contains(got, "Size") {
		t.Errorf("the record in its tab: %d labels, set in %v\n%.3000s", n, strings.Contains(got, nestedRecordClass), got)
	}
	// the detail the same
	shown := show(t, New(), src, `{"page": {"size": "A4"}, "notes": {"where": "page"}, "recto": true}`, false)
	if n := strings.Count(shown, "Página"); n != 1 || !strings.Contains(shown, "A4") || !strings.Contains(shown, "Size") {
		t.Errorf("the detail in its tab: %d labels\n%.3000s", n, shown)
	}
}
