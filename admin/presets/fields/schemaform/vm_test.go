package schemaform

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/web"
)

// The schema is a gad program: it runs, and the form is read off the interface
// named Form through gad's reflection — metadata included, symbols as names.
func TestParseReadsMetadata(t *testing.T) {
	s, err := Parse(`class Item {
	label str
	[width=120]
	icon str
	color? str
}
[layout={name: "table", columns: [#label, #icon]}, extra=2]
export type default []Item`)
	if err != nil {
		t.Fatal(err)
	}

	if s.Layout != LayoutTable {
		t.Errorf("layout = %q, want %q", s.Layout, LayoutTable)
	}
	if got := strings.Join(fieldNames(s.TableColumns()), ","); got != "label,icon" {
		t.Errorf("columns = %q", got)
	}
	if s.Meta["extra"] != int64(2) {
		t.Errorf("meta = %#v", s.Meta)
	}
	// a field's own block comes along
	if s.Fields[1].Meta["width"] != int64(120) {
		t.Errorf("icon.meta = %#v", s.Fields[1].Meta)
	}
	if !s.Fields[2].Nullable {
		t.Error("color? devia aceitar vazio")
	}
}

// With no layout, a list is drawn as forms, as it always was.
func TestParseDefaultLayout(t *testing.T) {
	s, err := Parse("class Item { a str }\nexport type default []Item")
	if err != nil {
		t.Fatal(err)
	}
	if s.Layout != LayoutForm || len(s.LayoutConfig) != 0 {
		t.Errorf("layout = %q, config = %v", s.Layout, s.LayoutConfig)
	}
}

// What cannot be drawn is refused where the schema is read.
func TestParseRefusesWhatCannotBeDrawn(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"layout que não existe": {`class Item { a str }
[layout="cards"]
export type default []Item`, `"cards" does not exist`},
		"grade de um registro": {`[layout="grid"]
export class default { a str }`, "is not one"},
		"config fora do layout": {`class Item { a str }
[layout="table", columns=[#a]]
export type default []Item`, `layout={name:`},
		"config que não há": {`class Item { a str }
[layout={name: "table", width: 2}]
export type default []Item`, `has no "width"`},
		"config do form": {`class Item { a str }
[layout={name: "form", columns: 2}]
export type default []Item`, "takes no config"},
		"grade de 0 colunas": {`class Item { a str }
[layout={name: "grid", columns: 0}]
export type default []Item`, "1 to 12"},
		"grade de 13 colunas": {`class Item { a str }
[layout={name: "grid", columns: 13}]
export type default []Item`, "1 to 12"},
		"colunas da grade": {`class Item { a str }
[layout={name: "grid", columns: "4"}]
export type default []Item`, "want a whole number"},
		"layout não é nome": {`class Item { a str }
[layout=3]
export type default []Item`, "is a name or"},
		"tabela de um registro": {`[layout="table"]
export class default { a str }`, "is not one"},
		"tabela de valores": {`[layout="table"]
export type default []str`, "is not one"},
		"coluna sem field": {`class Item { a str }
[layout={name: "table", columns: [#a, #nope]}]
export type default []Item`, `"nope" names no field`},
		"columns não é lista": {`class Item { a str }
[layout={name: "table", columns: #a}]
export type default []Item`, "want a list"},
	} {
		_, err := Parse(tc.src)
		if err == nil {
			t.Errorf("%s: passou", name)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// The builder's types are in scope while the schema runs: a type gad does not
// have (`color`), and one the application registered, resolve — and `time`,
// which is gad's time NAMESPACE, is the builder's time type here.
func TestParseUsesTheBuilderTypes(t *testing.T) {
	b := New().Type("slug", TextComponentFunc)
	s, err := b.Parse("export class default {\n\ta color\n\tb slug\n\tc time\n\td html\n\te int\n}")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"color", "slug", "time", "html", "int"} {
		if got := s.Fields[i].Type; got != want {
			t.Errorf("%s = %q, want %q", s.Fields[i].Name, got, want)
		}
	}

	// a type only another builder registered is not in scope here
	if _, err := New().Parse("export class default { b slug }"); err == nil {
		t.Error("um type que este builder não registrou passou")
	}
}

// A schema that does not return is not a schema: the run is cut short.
func TestParseRunIsBounded(t *testing.T) {
	defer func(old time.Duration) { RunTimeout = old }(RunTimeout)
	RunTimeout = 50 * time.Millisecond

	done := make(chan error, 1)
	go func() {
		_, err := Parse("interface Form { a str }\nfor { }")
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Error("um schema que não termina passou")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("o schema não foi interrompido")
	}
}

// A schema is read on every draw and every save; reading it again is the cache.
func TestParseIsCached(t *testing.T) {
	a, err := Parse("export class default { cached str }")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Parse("export class default { cached str }")
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("o mesmo schema foi lido duas vezes")
	}
}

// A list of records laid out as a TABLE: one row per record, one column per
// field Columns names, in that order; the header carries the label, the cell
// only the input, on one line.
func TestTableLayout(t *testing.T) {
	b := New().FieldInfo(func(_ *web.EventContext, path string) FieldInfo {
		return FieldInfo{Label: map[string]string{"label": "Texto", "icon": "Ícone"}[path],
			Hint: map[string]string{"icon": "classe Font Awesome"}[path]}
	})
	got := render(t, b, `class Item { label str; icon str; hidden str }
[layout={name: "table", columns: [#icon, #label]}]
export type default []Item`)

	for _, want := range []string{
		`<v-table`,
		`v-for='(item, itemIndex) in form["Value"]'`,
		`title='classe Font Awesome'`, // the hint, behind the header
		`v-model='item.icon'`,
		`v-model='item.label'`,
		`hide-details`,
		`@click='form["Value"].splice(itemIndex, 1)'`,
		`Add`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("a tabela não traz %s:\n%s", want, got)
		}
	}

	// the columns come in the order Columns names them
	if i, j := strings.Index(got, ">Ícone<"), strings.Index(got, ">Texto<"); i < 0 || j < 0 || i > j {
		t.Errorf("colunas fora de ordem:\n%s", got)
	}
	// a field left out is not drawn — it keeps its value in the record
	if strings.Contains(got, "item.hidden") {
		t.Errorf("um field fora das colunas foi desenhado:\n%s", got)
	}
	// and a cell carries no label of its own: the header has it
	if strings.Contains(got, `label='Texto'`) || strings.Contains(got, `label='Ícone'`) {
		t.Errorf("a célula repete o label do cabeçalho:\n%s", got)
	}
}

// Without columns, a table shows every field, in the schema's order.
func TestTableLayoutAllColumns(t *testing.T) {
	got := render(t, New(), `class Item { a str; b int }
[layout="table"]
export type default []Item`)
	if !strings.Contains(got, "<v-table") {
		t.Fatalf("não é uma tabela:\n%s", got)
	}
	if i, j := strings.Index(got, "item.a"), strings.Index(got, "item.b"); i < 0 || j < 0 || i > j {
		t.Errorf("colunas = todos os fields, na ordem do schema:\n%s", got)
	}
}

// A grid: each record a card, columns side by side — its Config's default (4)
// when unsaid.
func TestParseGrid(t *testing.T) {
	for src, want := range map[string]int{
		`class Item { a str }
[layout="grid"]
export type default []Item`: DefaultGridColumns,
		`class Item { a str }
[layout={name: "grid"}]
export type default []Item`: DefaultGridColumns,
		`class Item { a str }
[layout={name: "grid", columns: 2}]
export type default []Item`: 2,
		`class Item { a str }
[layout={name: "grid", columns: 12}]
export type default []Item`: 12,
	} {
		s, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if s.Layout != LayoutGrid || s.GridColumns() != want {
			t.Errorf("%s: layout %q, columns %d, want grid and %d", src, s.Layout, s.GridColumns(), want)
		}
	}
}

// A table with no columns said shows every field (empty_as_all).
func TestParseTableEmptyIsAll(t *testing.T) {
	s, err := Parse(`class Item { a str; b str }
[layout={name: "table", columns: []}]
export type default []Item`)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(fieldNames(s.TableColumns()), ","); got != "a,b" {
		t.Errorf("columns = %q", got)
	}
}

// A layout's Config is a class, read with its fields' types, metadata and
// defaults — what an application reflects to offer it for editing.
func TestLayoutConfigs(t *testing.T) {
	table := LookupLayout(LayoutTable).Config
	if table == nil || len(table.Fields) != 1 {
		t.Fatalf("table config: %+v", table)
	}
	cols := table.Fields[0]
	if cols.Name != "columns" || cols.Schema == nil || cols.Schema.Item == nil || cols.Schema.Item.Type != FieldRefType {
		t.Errorf("table columns: %+v", cols)
	}
	for _, flag := range []string{MetaFields, MetaEmptyAsAll, MetaSorted} {
		if !metaBool(cols.Meta, flag) {
			t.Errorf("table columns: no %s in %v", flag, cols.Meta)
		}
	}

	grid := LookupLayout(LayoutGrid).Config
	if grid == nil || len(grid.Fields) != 1 || grid.Fields[0].Type != "int" || grid.Fields[0].Default != int64(DefaultGridColumns) {
		t.Errorf("grid config: %+v", grid.Fields[0])
	}
	if LookupLayout(LayoutForm).Config != nil {
		t.Error("form takes no config")
	}
	if got := strings.Join(LayoutNames(), ","); got != "form,table,grid" {
		t.Errorf("layouts = %s", got)
	}
}

func fieldNames(fs []*Field) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.Name
	}
	return out
}

// The default of a list, a dict — computed by the class at its
// construction, not kept in its field —: an instance's; a literal one as
// it is; a list of no default, none.
func TestComputedDefaults(t *testing.T) {
	s, err := New().Parse(`enum Role { a
 b
 c }
export class default {
	omit? []Role = [Role.a, Role.c]
	one Role = Role.b
	nums []int = [1, 2]
	tags? []str
	opts dict = {x: 1}
}`)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"omit": "[a c]", "one": "b", "nums": "[1 2]", "tags": "<nil>", "opts": "map[x:1]"}
	for _, f := range s.Fields {
		if got := fmt.Sprint(f.Default); got != want[f.Name] {
			t.Errorf("%s: %s, want %s", f.Name, got, want[f.Name])
		}
	}
}

// A record with no list of a default: given it (a copy); with one, kept.
func TestRecordListDefault(t *testing.T) {
	s, err := New().Parse(`enum Role { a
 b }
export class default {
	omit? []Role = [Role.a]
}`)
	if err != nil {
		t.Fatal(err)
	}
	r := s.record(map[string]any{})
	if fmt.Sprint(r["omit"]) != "[a]" {
		t.Errorf("filled: %v", r["omit"])
	}
	r["omit"].([]any)[0] = "b"
	if fmt.Sprint(s.Fields[0].Default) != "[a]" {
		t.Errorf("the default changed: %v", s.Fields[0].Default)
	}
	if r := s.record(map[string]any{"omit": []any{}}); fmt.Sprint(r["omit"]) != "[]" {
		t.Errorf("an empty list chosen, replaced: %v", r["omit"])
	}
}

// A record's default by its field (`page Page = new(; paper=Paper.a4)`): the
// field's, not its class's — in a class that extends another and declares the
// field again too (the book of abnTeX2 over the book, go-rvq/hermon-cms#19);
// a record saved, kept.
func TestRecordInstanceDefault(t *testing.T) {
	s, err := New().Parse(`enum Paper { a4
 a5 }
class Margins {
	top int = 20
	inner int = 20
}
class Page {
	paper Paper = Paper.a5
	margins Margins = new()
}
class base {
	page Page = new()
}
export class default {
	*base
	page Page = new(; paper=Paper.a4, margins=new(; top=30))
}`)
	if err != nil {
		t.Fatal(err)
	}
	r := s.record(nil)
	if got := fmt.Sprint(r["page"]); got != "map[margins:map[inner:20 top:30] paper:a4]" {
		t.Errorf("filled: %s", got)
	}
	r["page"].(map[string]any)["margins"].(map[string]any)["top"] = int64(1)
	if got := fmt.Sprint(s.record(nil)["page"]); got != "map[margins:map[inner:20 top:30] paper:a4]" {
		t.Errorf("the default changed: %s", got)
	}
	if got := fmt.Sprint(s.record(map[string]any{"page": map[string]any{"paper": "a5"}})["page"]); !strings.Contains(got, "paper:a5") {
		t.Errorf("a record saved, replaced: %s", got)
	}
}
