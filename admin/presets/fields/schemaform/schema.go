package schemaform

import (
	"fmt"
	"github.com/gad-lang/gad"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	// DefaultType is what an untyped field is: plain text.
	DefaultType = "str"
	// FormType is the type of a field that is itself an interface — a form
	// inside the form, or a list of them. It is also the type an application
	// gives a value it wants edited this way.
	FormType = "form"
	// RangeType is a field of Range[T]: two values of T, from and to — the
	// type of them, Field.Range.
	RangeType = "range"
)

// Schema is one form: the fields it edits, and whether the value it edits is a
// LIST of them rather than one.
type Schema struct {
	// vm is the VM the schema was read in (Builder.Class): what its
	// `[validation=…]` functions are called with.
	vm *gad.VM
	// recClass is the class its record is (a schema read of a class): what
	// the `this` of a field's metadata function is an instance of.
	recClass *gad.Class
	// class is the class it was read of (Builder.Class): what its steps
	// (Flow) are of.
	class  *gad.Class
	Slice  bool
	Fields []*Field
	// Validations are the `[validation=…]` of the class the record is — and
	// of the classes it extends, theirs first —: gad functions of the
	// record, the application's to call (see MetaValidation).
	Validations []gad.Object
	// Item is what a list of PLAIN VALUES holds — `[]str`, a list of lines,
	// against `[]{…}`, a list of records. It is set (and Slice with it) only
	// for that shape, and then there are no Fields: the item IS the value.
	Item *Field
	// Enums are the enums the schema's fields hold, by name. A field typed with
	// one carries it in Field.Enum.
	Enums map[string]*Enum
	// Meta is the `[k=v, …]` block written before the interface — what the
	// schema says about how it is DRAWN, not about the value.
	Meta Meta
	// Choice says the record holds ONE of its fields, not all: a field typed by
	// a union of classes (`layout listLayout|gridLayout`), each class a field —
	// its name the class's, its schema the class's record. The value is an
	// object of one key, the class chosen, holding what that class holds:
	// `{gridLayout: {columns: 3}}`.
	Choice bool
	// Layout is how the schema is drawn, one of the registered layouts (see
	// Layout): LayoutForm, the list (each record a card of its form, one under the other),
	// LayoutTable (one row per record) or LayoutGrid (each record a card).
	// Written `[layout="table"]`, or with its config
	// `[layout={name: "grid", columns: 3}]`.
	Layout string
	// LayoutConfig is what the layout was told, typed by its Config and with
	// its defaults: a table's `columns` (the fields it shows), a grid's
	// `columns` (the cards side by side).
	LayoutConfig Meta
	// inLang are its copies in each language (In), lang → *Schema; nil of a
	// clone (keepLanguages)
	inLang *sync.Map
}

// The layouts a list of records may be drawn in.
const (
	LayoutForm  = "form"
	LayoutTable = "table"
	LayoutGrid  = "grid"
)

// DefaultGridColumns is how many cards a grid puts side by side when the schema
// does not say (its Config's default), and MaxGridColumns the most it may (the
// width of the grid it is drawn in).
const (
	DefaultGridColumns = 4
	MaxGridColumns     = 12
)

// Meta is a `[k=v, …]` block read into Go values: a string, an int64, a
// float64, a bool, a []any, or a Meta nested.
type Meta map[string]any

// String is the value of key when it is a string, or "".
func (m Meta) String(key string) string {
	s, _ := m[key].(string)
	return s
}

// Int is the value of key when it is a whole number; ok is false when the key is
// absent, and err says a value of another kind.
func (m Meta) Int(key string) (n int, ok bool, err error) {
	raw, ok := m[key]
	if !ok {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case int64:
		return int(v), true, nil
	case int:
		return v, true, nil
	}
	return 0, true, fmt.Errorf("%s: want a whole number, got %T", key, raw)
}

// Strings is the value of key when it is a list of strings — symbols included,
// since `#label` is the string "label".
func (m Meta) Strings(key string) ([]string, error) {
	raw, ok := m[key]
	if !ok {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: want a list, got %T", key, raw)
	}
	out := make([]string, len(list))
	for i, v := range list {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%s[%d]: want a name, got %T", key, i, v)
		}
		out[i] = s
	}
	return out, nil
}

// Enum is a closed set of values a field may hold, declared beside the
// interface:
//
//	enum Perm { Read, Write }
//	{ perm Perm }
type Enum struct {
	Name string
	// Names are its members, in the order declared. The NAME is what the form
	// stores — `Read`, not the 1 behind it — because the value is written out
	// as YAML and read back by name.
	Names []string
	// Items are the members' labels and hints when the schema itself gives
	// them — a choice of classes read as their names (Builder.ChoiceAsName)
	// takes each class's metadata, a field's `[options=…]` its labels; nil
	// otherwise.
	Items []EnumItem
	// Options says the enum is the field's own `[options=…]`, not a type: it
	// is drawn as a select whatever the field's type is.
	Options bool
	// Module is the gad module that declares it — "time" for time.Months,
	// time.Weekdays —, "" for an enum of the schema's own code.
	Module string
}

// AcceptOf is what the field takes as a file: its [accept=…]; an image's,
// "image/*" when it says none.
func (f *Field) AcceptOf() string {
	if f.Accept == "" && f.Type == ImageType {
		return "image/*"
	}
	return f.Accept
}

// ModuleKey is the key of the words of the member name of an enum of a gad
// module, the same for every schema: `gad.<module>.<enum>.<Member>`, the
// enum's name in lower case — gad.time.months.January,
// gad.time.weekdays.Sunday. "" for an enum of the schema's own code.
func (e *Enum) ModuleKey(name string) string {
	if e.Module == "" {
		return ""
	}
	return "gad." + e.Module + "." + strings.ToLower(e.Name) + "." + name
}

// Field is one entry of a form.
type Field struct {
	Name string
	// DirChoice is what a dirChoice field (DirChoiceType) declares: where
	// its directories are found.
	DirChoice *DirChoice
	// Type names the component that renders it — DefaultType when the schema
	// left it out, FormType when the field is an interface of its own.
	Type string
	// Nullable is the `?` after the name: the field accepts nil. A field that
	// is NOT nullable is required — it may not be left empty.
	Nullable bool
	// Schema is the field's own form, set when Type is FormType.
	Schema *Schema
	// Range is the type of the bounds of a range (Type RangeType): a field
	// of its own, its Type the bounds'. RangeOpen is the bound that may be
	// left blank (`[open="to"]`): RangeFrom, RangeTo, or none.
	Range     *Field
	RangeOpen string
	// Min, Max and Step are the `[min=…, max=…, step=…]` of a number, a date
	// or a time — of a range, its bounds' —: the bounds of its value and its
	// step, as an input of HTML5 says them ("10", "0.5", "2026-01-30",
	// "08:00"); "" when not given. MinLength and MaxLength are the
	// `[minlength=N, maxlength=N]` of a text: its length; 0 when not given.
	Min, Max, Step       string
	MinLength, MaxLength int
	// MinItems and MaxItems are the `[min=N, max=N]` of a list: how many
	// items it holds; 0 when not given.
	MinItems, MaxItems int
	// Accept is the `[accept="…"]` of a file or an image (FileType,
	// ImageType): the types it takes, as the accept of an input of HTML5 —
	// media types ("application/pdf", "image/*") and extensions (".docx"),
	// by commas; an image's is "image/*" when not given. MaxSize is its
	// `[maxSize=…]`, in bytes ("5MB", "500KB", or a number of bytes); 0,
	// the application's.
	Accept  string
	MaxSize int64
	// Pattern is the `[pattern="…"]` of a str: the regular expression its
	// whole value matches — of the syntax both Go and the browser's HTML5
	// read alike (no flags, no named groups, no lookaround).
	Pattern string
	// Mask is the `[mask="(###) ###-####"]` of a value of a standard shape —
	// a phone, a zip code —: `#` a digit, `A` a letter, `*` either, anything
	// else itself. The input writes it as it is typed; the value holds it
	// whole (MaskRegexp).
	Mask string
	// Validations are the field's `[validation=…]`: gad functions of its
	// value — of a field of a class, of its record (its Schema's
	// Validations after them) —, the application's to call (see
	// MetaValidation).
	Validations []gad.Object
	// Enum is the set of values the field may hold, set when its type is an
	// enum.
	Enum *Enum
	// Meta is the `[k=v, …]` block written before the field.
	Meta Meta
	// Default is the value a class field declares (`columns int = 4`), read
	// into Go as metadata is; nil when it has none.
	Default any
	// ReadOnly is a field declared `[readonly] name Type`: shown, never
	// edited. The form draws it read-only, and Schema.KeepReadOnly puts back
	// the value stored over whatever a post said of it.
	ReadOnly bool
	// Owner is the class that declared it, when the schema is a class
	// extending others: the parent's name for a field it took from one
	// (`*ContactForm`), "" for its own.
	Owner string
	// Row is the group the field is a column of — `{ … }` in the body, the
	// field `$N`, whose fields are the record's own —, 1… in its record; 0
	// for a field alone in its row.
	Row int
	// Percent is the field's share of its group's row: its `[width=N]`, N
	// of WidthUnits, or its part of what the others left.
	Percent float64
	// Group is the group the field is of — its kind: a row, tabs, steps —;
	// nil for a field of no group.
	Group *Group
	// Cond are its metadata of CondMetas (if, show, disabled, readonly,
	// class): a value, or a function (this, parents) of what is answered.
	Cond map[string]gad.Object
	// OptionsFunc is its `[options=(this, parents) => …]`: the values it may
	// hold by what is answered — nil, a list, a Request —, its Enum one of
	// none; OptionsError, its `[optionsError=…]` (MetaOptionsError).
	OptionsFunc  gad.Object
	OptionsError string
	// ChangedFunc is its `[changed=(this, parents) => …]`: what is done as
	// its value changes, in the page — this's fields set, of its record
	// (MetaChanged).
	ChangedFunc gad.Object
	// RoundFunc is its `[round=(this, parents, value; places=0) => …]`: a
	// float's, a decimal's own rounding of the value read — places its
	// `[places=N]` —, what it answers kept (MetaRound).
	RoundFunc gad.Object
	// RoundDisplayFunc is its `[roundDisplay=(this, parents, value;
	// places=0) => …]`: its rounding as it is shown, the value kept as it is
	// (MetaRoundDisplay).
	RoundDisplayFunc gad.Object
	// roundVM is the VM the schema was read in: what RoundDisplayFunc is
	// called by (a read view has no Decoder).
	roundVM *gad.VM
}

// Clone is a copy of the schema that may be changed — a schema Parse returns
// is shared (cached), and never to be changed. The fields, and the schemas
// inside them, are copied; the enums and the metadata, which nothing changes,
// are shared.
func (s *Schema) Clone() *Schema {
	if s == nil {
		return nil
	}
	c := *s
	c.inLang = nil
	if s.LayoutConfig != nil {
		c.LayoutConfig = make(Meta, len(s.LayoutConfig))
		for k, v := range s.LayoutConfig {
			c.LayoutConfig[k] = v
		}
	}
	c.Item = s.Item.clone()
	c.Fields = make([]*Field, len(s.Fields))
	for i, f := range s.Fields {
		c.Fields[i] = f.clone()
	}
	return &c
}

func (f *Field) clone() *Field {
	if f == nil {
		return nil
	}
	c := *f
	c.Schema = f.Schema.Clone()
	return &c
}

// Required reports whether the field may be left empty: only an optional one
// may, and optional is what the `?` after the name says.
func (f *Field) Required() bool { return !f.Nullable }

// FieldAt is the field at PATH — the names from the root down, the same path
// the form asks its words by. A list adds no name of its own, so the field of
// the records in `links` is `links.href`, and the item of a list of plain
// values is the list's own path.
//
// It is nil when the path names nothing.
func (s *Schema) FieldAt(path string) *Field {
	if path == "" {
		return s.Item
	}

	cur := s
	var found *Field

	for _, name := range strings.Split(path, ".") {
		if cur == nil {
			return nil
		}
		found = nil
		for _, f := range cur.Fields {
			if f.Name == name {
				found = f
				break
			}
		}
		if found == nil {
			return nil
		}
		cur = found.Schema
		// A list of plain values ends the path: its item has no name, so the
		// path of the list is the path of what it holds.
		if cur != nil && cur.Item != nil {
			found = cur.Item
			cur = cur.Item.Schema
		}
	}
	return found
}

// TableColumns are the fields a table layout draws, in order: the ones its
// `columns` name, or every field when they name none.
func (s *Schema) TableColumns() []*Field {
	if cols := s.LayoutFields("columns"); len(cols) > 0 {
		return cols
	}
	return s.Fields
}

// GridColumns is how many cards a grid layout puts side by side.
func (s *Schema) GridColumns() int {
	if n := s.LayoutInt("columns"); n > 0 {
		return n
	}
	return DefaultGridColumns
}

// WithLayout is a copy of the schema drawn in the layout name, told cfg —
// checked as the metadata would be. The schema itself is not changed (Parse
// shares it).
func (s *Schema) WithLayout(name string, cfg Meta) (*Schema, error) {
	c := s.Clone()
	if err := c.setLayout(name, cfg); err != nil {
		return nil, err
	}
	return c, nil
}

// Filled is v with the shape the schema describes filled in where it is
// missing: a record inside the record an empty record, a list an empty list —
// all the way down. A form binds its inputs through those (`value.layout.name`),
// and a record that is not there breaks the whole form in the browser; what v
// holds is kept as it is.
func (s *Schema) Filled(v any) any {
	if s == nil {
		return v
	}
	if s.Slice {
		list, _ := v.([]any)
		if list == nil {
			list = []any{}
		}
		for i, item := range list {
			switch {
			case s.Item == nil:
				list[i] = s.record(item)
			case s.Item.Schema != nil:
				list[i] = s.Item.Schema.Filled(item)
			}
		}
		return list
	}
	if s.Choice {
		return s.chosen(v)
	}
	return s.record(v)
}

// chosen is v as a choice: the class it holds filled in, and no other.
func (s *Schema) chosen(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	for _, f := range s.Fields {
		if val, ok := m[f.Name]; ok && f.Schema != nil {
			m[f.Name] = f.Schema.Filled(val)
		}
	}
	return m
}

// record is v as a record of the schema's fields, the records and lists inside
// it filled in, and a field it lacks given the default its class declares.
func (s *Schema) record(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	for _, f := range s.Fields {
		switch {
		case f.Schema != nil:
			// a list it lacks: its default (`tags []str = ["a"]`), filled;
			// a record, its default (`page Page = new(; paper=#a4)`) —
			// not its class's
			if _, ok := m[f.Name]; !ok {
				// a copy: each record its own
				switch d := f.Default.(type) {
				case []any:
					if f.Schema.Slice {
						m[f.Name] = append([]any(nil), d...)
					}
				case map[string]any:
					if !f.Schema.Slice {
						m[f.Name] = copyRecord(d)
					}
				}
			}
			m[f.Name] = f.Schema.Filled(m[f.Name])
		case f.Default != nil:
			if _, ok := m[f.Name]; !ok {
				m[f.Name] = f.Default
			}
		}
		// an int of places (fixed point): as its form holds it, shown
		if p := fixedPlaces(f); p > 0 {
			if v, ok := m[f.Name]; ok && v != nil {
				m[f.Name] = FixedShown(v, p)
			}
		}
	}
	return m
}

// copyRecord is a deep copy of a record's default: each record filled from it
// its own.
func copyRecord(d map[string]any) map[string]any {
	out := make(map[string]any, len(d))
	for k, v := range d {
		switch x := v.(type) {
		case map[string]any:
			out[k] = copyRecord(x)
		case []any:
			out[k] = append([]any(nil), x...)
		default:
			out[k] = v
		}
	}
	return out
}

// fieldPlaces are the decimal places of f (`[places=N]`); -1 for none.
func fieldPlaces(f *Field) int {
	if d, ok := f.Meta[MetaPlaces]; ok {
		if n, err := strconv.Atoi(fmt.Sprint(d)); err == nil && n >= 0 {
			return n
		}
	}
	return -1
}

// setRoundVM gives the fields of s of their own rounding as shown
// (MetaRoundDisplay) — and of its records — the VM it was read in.
func (s *Schema) setRoundVM(vm *gad.VM) {
	if s == nil {
		return
	}
	for _, f := range s.Fields {
		if f.RoundDisplayFunc != nil {
			f.roundVM = vm
		}
		if f.Schema != nil && f.Schema != s {
			f.Schema.setRoundVM(vm)
		}
		if f.Schema != nil && f.Schema.Item != nil && f.Schema.Item.Schema != s {
			f.Schema.Item.Schema.setRoundVM(vm)
		}
	}
}

// fixedPlaces are the places of an int or a uint of `[places=N]` (fixed
// point); 0 for none, and of any other type.
func fixedPlaces(f *Field) int {
	if f == nil || (f.Type != "int" && f.Type != "uint") {
		return 0
	}
	if p := fieldPlaces(f); p > 0 {
		return p
	}
	return 0
}

// pow10 is 10^p, as JS writes it.
func pow10(p int) string { return strconv.FormatFloat(math.Pow10(p), 'f', -1, 64) }

// scaleDown is the limit l (of the integer kept) ÷ 10^p — what the input
// shows —; "" for none.
func scaleDown(l string, p int) string {
	if l == "" {
		return ""
	}
	n, err := strconv.ParseFloat(l, 64)
	if err != nil {
		return l
	}
	return strconv.FormatFloat(n/math.Pow10(p), 'f', -1, 64)
}

// FixedShown is the integer n of a field of places p (fixed point) as its
// form holds it: n ÷ 10^p with its p places ("10.50"); what is no integer, as
// it is.
func FixedShown(n any, p int) any {
	i, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(n)), 10, 64)
	if err != nil {
		return n
	}
	return strconv.FormatFloat(float64(i)/math.Pow10(p), 'f', p, 64)
}

// FixedValue is the integer of the value s — as a form holds it, "10.50" or
// "10,50" — of a field of places p (fixed point): s × 10^p; ok false for no
// number, or one of more places.
func FixedValue(s string, p int) (n int64, ok bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	if _, frac, has := strings.Cut(s, "."); has && len(strings.TrimRight(frac, "0")) > p {
		return 0, false
	}
	return int64(math.Round(f * math.Pow10(p))), true
}

// FixedPlaces are the places of an int or a uint of `[places=N]` (fixed
// point: the integer is the value × 10^N); 0 for none, and of any other type.
func FixedPlaces(f *Field) int { return fixedPlaces(f) }

// FieldPlaces are the decimal places of f (`[places=N]`); -1 for none.
func FieldPlaces(f *Field) int { return fieldPlaces(f) }
