// Package schemaform builds an edit form out of a gad class.
//
// A value edited as a form is described by a SCHEMA — gad code that exports
// the form as default: a class, a record —
//
//	export class default { title str; count int }
//
// — or a type of a list, the records of a class (or plain values):
//
//	class Link { label str; icon str; href str }
//	export type default []Link
//
// The form the schema describes is what a person edits; the value itself is
// stored the way it always was — YAML, for a LocaleMessage — and only the
// editor changes. The short forms of before (`{…}`, `[]{…}`, `[]str`,
// `interface …`) are refused, saying how to write them.
//
// # The shapes a schema takes
//
//	export class default { … }         a record: one form
//	export type default []Link         a list of records: the array sorter
//	export type default []str          a list of PLAIN VALUES: one input per item
//	export type default [][]str        a list of those
//	sub Sub                            a field that is a form of its own (class Sub)
//	subs []Sub                         a field that is a list of forms
//	tags []str                         a field that is a list of plain values
//	sub? Sub                           the nested field may be nil or absent
//
// A record is always a declared class: a field typed by an interface
// (`sub interface {…}`) is refused.
//
// A field declared `[readonly] name Type` is SHOWN, never edited: the form
// draws it read-only, and Schema.KeepReadOnly puts back the stored value over
// whatever a post said of it.
//
// A list of plain values has no Fields and one Item: the item IS the value,
// so it binds by index and carries no label of its own — the list already has
// one.
//
// # The schema is a gad program
//
// A schema is not parsed into a form: it RUNS. It is compiled and run in a gad
// VM of its own (Builder.Parse), and what it exports as default (DefaultName)
// is what the run returns; the form is then read off that class (or the
// class of the list type) through gad's own reflection — its fields and their
// resolved types, the `[k=v, …]` metadata of the class, of the type and of
// each field. So a schema may use whatever gad can declare, and is checked by
// gad the way any gad code is: a type name nothing declared is an
// `unresolved reference`, reported where the schema is read — not later, in
// the form.
//
// The types a field may use are the builder's: every type registered on it is
// in scope while the schema runs, so `color` or `html` resolve although gad has
// no such types — and `time`, which in gad is the time NAMESPACE, is the
// builder's time type here. A name gad already has as a type (`str`, `int`,
// `bool`) stays gad's.
//
// The run is bounded (RunTimeout), and what a schema read into is cached by the
// source and the builder's types: a schema is read on every draw and every
// save, and it is the same declaration each time.
//
// # What a field's type means
//
// The type NAMES THE COMPONENT that edits the field: `Builder.Type(name, comp)`
// registers one, and a schema may only use the types the builder knows. A field
// the schema left untyped is `str`, plain text — an omission, not a type of its
// own, which is why a dynamic list of values may take it over (see below).
//
// A new Builder knows: str (and untyped), text (textarea), html (rich text),
// int, uint, float, decimal, bool (switch), color, date, time, duration,
// gad's time.cdate (a date), time.cdtime (a date and a time of day) and
// time.ctime (a time of day), with no zone,, RangeType and FormType — the form itself, one level
// down, which is what makes the schema recursive.
//
// # Ranges
//
// A field of `Range[T]` (gad) is a range (RangeType): two values of T, its
// value `{from, to}`, drawn side by side; Field.Range is the type of the
// bounds. A union of numbers (`Range[int|float]`) is a range of numbers.
// `[options=[…]]` makes each bound a select of them. `[open="to"]` (or
// "from") is a bound that may be left blank — from a date on, with no end
// (Field.RangeOpen):
//
//	export class default {
//	    [open="to"] stay Range[time.cdate]
//	    budget? Range[int|float]
//	    [options=[1, 2, 3, 4]] rooms Range[int]
//	}
//
// Read back (DecodeForm), a range is a Record of its from and its to — each
// checked by the bounds' type and limits; begun, both asked but the one
// left open —, its from not after its to (After: numbers of either kind,
// texts as written, an enum's members by their order); an optional range
// left blank is nil.
//
// # Limits
//
// The limits of HTML5 are a field's metadata, put on its input: `[min=…,
// max=…, step=…]` of a number, a date, a time — of a range, its bounds' —
// (Field.Min, Max, Step; a date or a time as text, "2026-01-30", "08:00");
// `[minlength=N, maxlength=N]` of a text, `[pattern="…"]` of a str (the
// regular expression its whole value matches, of what Go and the browser
// read alike: PatternRegexp); `[mask="(###) ###-####"]` of a text of a
// standard shape (Field.Mask: `#` a digit, `A` a letter, `*` either, the
// rest itself — written as it is typed by the input's v-mask, its regular
// expression MaskRegexp, its example MaskPlaceholder); `[placeholder="…"]`,
// the example in the input while it is empty. A limit where it means
// nothing — a minlength of a number, a min of a choice —, or min after max,
// is refused:
//
//	export class default {
//	    [min=1, max=10] rooms int
//	    [min=0, step=0.5] ratio? float
//	    [min="2026-01-01", max="2026-12-31"] day date
//	    [minlength=3, maxlength=80, placeholder="Your name"] name str
//	    [pattern="[0-9]{5}(-[0-9]{4})?"] zip str
//	    [mask="#####-###"] cep? str
//	}
//
// # Validations
//
// `[validation=…]` (MetaValidation), of a field or of a class, is a gad
// function, a regular expression (`/…/`: the whole value matches it) — or
// an array of them — that checks the value: kept in Field.Validations,
// Schema.Validations (a class's after its parents').
// A function answers nil, or true, when the value is right; why it is not is
// what it throws, `throw error("…")`, or the str it returns.
//
// # Checking: here and on save
//
// The input checks its value as it is left — Vuetify's rules of what the
// schema says of it: required, its length, its pattern and mask, its min
// and max (Context.RuleAttrs) —, and a step of `[steps]` checks its fields
// before next goes on (a VForm of the step). On save, DecodeForm checks it
// all again — those, a range's order and the `[validation=…]` (a function
// called in the VM the class was read in: Builder.Class) — and answers what
// is wrong by the keys the form posts (FieldErrors): presets says each under
// its field (FieldContext.SubErrors → Context.CheckAttrs, error-messages),
// a group of tabs or steps opened at the first with something wrong. An
// optional card left blank asks nothing.
//
// # A schema written in parts
//
// A class declared beside the form is used BY ITS NAME, after it is declared:
//
//	class User { name str; id str }
//	export class default { owner User; creator User }
//
// A class that contains itself — itself, or through others — describes a form
// without end, and is refused where the schema is read. Each occurrence is
// read on its own, so the words of `owner` are not the words of `creator`.
//
// # Groups: fields side by side
//
// A group — `{ … }` written where a field goes, gad's sugar for the field
// `$N` of an anonymous class — is no field of the form: its
// fields are, in its place, the COLUMNS of one row, and a new group is a new
// row. What they hold is the record's own: the group adds no name to the
// value, nor to a field's path.
//
//	export class default {
//	    { [width=2] name str; phone str; email? str }   // one row: 40% 30% 30%
//	    message text                                    // a row of its own
//	}
//
// A field's `[width=N]` is its share of the row in fifths (WidthUnits): 1 is
// 20%, and the fields with none share what is left, equally. The row is
// whole — the widths given are whole numbers from 1 to 5, add up to 5 when
// every field says one, and leave a share for the ones that do not —, or the
// schema is refused where it is read. Field.Row is the row a field is a
// column of, Field.Percent its share; Rows gives the fields by their rows.
// On a narrow screen the columns stack. A group inside a group is refused: a
// row has columns, not rows (gad nests them; a form does not). A group's `?`
// says nothing here: each field says whether it is required.
//
// A group's metadata says what else it may be (Field.Group): `[tabs] { … }`
// a tab each field — its label the tab's, its `[icon=…]` beside it —;
// `[steps] { … }` a step each, with back and next, `[steps, vertical]` down
// the page. Their fields take the whole width: no `width` is read.
//
// # Metadata: how the form is drawn
//
// The `[k=v, …]` block before the `export` — of the class, or of the type of
// the list — says how the form is DRAWN, never what the value is
// (Schema.Meta; a field's own block is Field.Meta):
//
//	class Certification { label str; icon str; color str; link? str; disabled? bool }
//	[layout={name: "table", columns: [#label, #icon, #color, #disabled]}]
//	export type default []Certification
//
// `layout` is a layout's name, or `{name: …}` with what the layout is told.
// A layout is registered (RegisterLayout) with its Config — a gad class,
// written as code, whose fields are what it may be told, typed, with their
// defaults — and the ones there are by default:
//
//   - "form" (the default, the list): each record a card of its form, one
//     under the other. It is told nothing.
//   - "table": one row per record, one column per field.
//     `class Config { [fields=true, empty_as_all, sorted] columns []Field }`
//     — the fields it shows, in order (symbols name them: `#label` is the
//     string "label"); none, every field. A field left out keeps its value —
//     it is in the record, only not drawn.
//   - "grid": each record a card, `columns` of them side by side (on a narrow
//     screen they stack). `class Config { columns int = 4 }`, 1 to 12.
//
// A table and a grid are only of a list of records. The metadata a Config's
// field may carry: `fields=true` (it names fields of the list — a `Field`, or
// a list of them), `empty_as_all` (an empty list of fields is all of them),
// `sorted` (the order it names them in is the order drawn).
//
// What cannot be drawn is refused where the schema is read: a layout that does
// not exist, a table or a grid of something that is not a list of records, a
// config the layout's Config does not declare or of another type, a column
// that names no field, a grid out of range.
//
// A field's own `when` draws it only while the record holds what it says —
// `[when={name: "grid"}] columns? int` is there only while `name` is "grid"; a
// list, while it is one of them — "" of one not said —:
// `[when={name: ["", "grid"]}]`.
//
// # Enums, and lists of values the schema cannot know
//
// A field may hold one of a CLOSED LIST of values, and is then a select. The
// list comes from one of three places:
//
//   - the field's own `[options=…]` (MetaOptions), its values with their
//     labels in the order written — a key-value array
//     `[options=(;opt1="option 1")] value str`, an array of pairs
//     `[options=[[1, "one"], [2, "two"]]] n int`, or of values alone
//     `[options=["a", "b"]]`. The VALUE goes into the record (as text, a
//     number for a number field), the label is only shown. It is a select
//     whatever the field's type — it wins over a registered component —, and
//     on a list of plain values (`tags []str`) each item is one.
//     A detail, and the comparison of two versions, show the label too.
//     A function answers them from the record (`[options=(this, parents) =>
//     …]`), one that asks a service (http.get) included: in the admin's form
//     the select is filled when it is drawn, and asks for them again, with
//     what the form says, when it is opened.
//   - an `enum` the schema declares, beside it or inline —
//     `enum Perm { Read, Write }` / `perm enum { Read, Write }`. What goes
//     into the record is the member's NAME (`Read`), never the number behind
//     it, because the value is written out and read back by name.
//   - `Builder.EnumItems`, for a list that is not fixed and so cannot be
//     written in a schema at all: the locales in the database, the categories
//     of this account. It answers by the field's path, with the request at
//     hand, and may fail — a list that should have been there and could not be
//     fetched is drawn as the failure it is, and refuses the save rather than
//     letting through a value nobody checked.
//
// Both are resolved in ONE place (Builder.itemsOf), so what the select offers
// is exactly what a posted value is checked against. Precedence, when a field
// could be drawn in more than one way: a component registered for the field's
// type wins — that is what registering a type is for, an enum's own name
// included — except for a field the schema left untyped, where the list wins,
// since `str` is what a field has when the schema said nothing about it.
//
// # Paths: how a field is named
//
// A field is asked about by its PATH — the names from the root down. A list
// adds no name of its own, so a field of the records in `links` is
// `links.href`, not `links.*.href`, and the item of a list of plain values is
// the list's own path. The same path names a field for its words
// (Builder.FieldInfo), for its values (Builder.EnumInfo, Builder.EnumItems) and
// for Schema.FieldAt.
//
// # The words around a field
//
// A schema says nothing about what a field is CALLED. Builder.FieldInfo answers
// that, by path: the label (which falls back to the field's name, humanized),
// the hint under the input, and the help behind a `?` at its right.
// Builder.EnumInfo does the same for the values of a declared enum.
//
// # Drawing, and reading back
//
// Builder.ComponentFunc(schema) is a presets field component: it binds the
// value under the field's own form key (`form["<FormKey>"]`), a record by name
// and a list through the array sorter — the list iterating in the sorter's
// DEFAULT slot (the sorter draws rows of its own only while sorting), with a
// button per row to remove it and one at the end to add another.
//
// In a table each column's header carries the field's label, with its hint
// behind it, and a cell carries only the input, on one line: the component is
// given Context.Compact, and spreads Context.CompactAttrs on its input.
//
// What the browser posts is flat, by the two rules the binding follows: an
// array indexes and a record names, so a list of records arrives as
// `key[0].label` and a list of values as `key[0]`. Schema.Decode reads that
// back — typed by the schema, records keeping the schema's order (Record) —
// and Builder.DecodeForm reads AND checks it, which is the one that has the
// request and so the values a field may hold.
//
// Builder.Codec says how the decoded value is carried outside the form:
// EncodeValue/DecodeValue, YAML unless an application says otherwise
// (JSONEncode/JSONDecode are here for a value stored as JSON).
//
// # Back to the initial value
//
// A field of an initial value — the default its class declares (`size float =
// 1.6`), or the one of the record it is of (`page Page = new(; paper=#a5)`:
// paper's is a5, not its class's) — is drawn with a button (↺,
// data-schemaform-reset) that puts it back in the form, saving nothing; shown
// while the value is another (a scalar compared as text, a record by its keys,
// a list by its items), its title the value of a scalar
// (Messages.ResetDefaultValue). A record of a default has one for the whole.
// `[reset=false]` draws a field without it; a cell of a table, a form not to be
// written, none.
//
// # Showing a value: the detail and the listing cell
//
// What is not edited is SHOWN, with the same schema and the same words:
//
//	value, _ := b.DecodeValue(stored)
//	b.DetailComponent(ctx, schema, value) // the detail page
//	b.ListComponent(ctx, schema, value)   // a listing cell
//
// Nothing is bound: the value itself is drawn. In a detail a record is its
// fields under their labels (an empty one as a dash), a list of plain values a
// bulleted list, a list of records each record with a line between them — and
// `[layout="table"]` a table of the columns it names. A listing cell keeps to
// what fits there: a record on one line, `Label: value · …`, without the empty
// fields; a list of plain values separated by commas; a list of records one
// line per record, showing the field a reader names it by (`label`, `title`,
// `name`, else the first text field); a list shows ListMaxItems and says how
// many more.
//
// Each type is shown by a component of its own, registered like the editing
// one — Builder.Display(name, f), read with Builder.DisplayFunc — which is
// given the value in Context.Data (not an expression in Context.Value) and
// Context.Compact in a cell. The defaults: text for str and the numbers,
// date, time and duration; `text` keeping its line breaks; `html` sanitized
// (only its text in a cell); `bool` a check or a dash; `color` a swatch; an
// enum, or a field EnumItemsFunc answers for, the LABEL of the value it holds.
// A type with no display shows as text: a read view never refuses a value.
//
// # A class as the form
//
// Builder.Class reads a gad class — options an application declares in code,
// as a layout does — as a form: a record of its fields, their defaults and
// metadata kept.
//
//		[label="Grade"]
//		class gridLayout { [label="Colunas", hint="de 1 a 6"] columns int = 3 }
//		class listLayout { comp? enum { index_list, compact } }
//		class PageOptions {
//		    postType? models.PostType          // a type only the application knows
//		    posts class {                      // a record of its own: a group
//		        layout? listLayout|gridLayout  // a choice of one class
//		    }
//		}
//
//	  - A field typed by a class — `a class { … }`, or a class by name — is a
//	    record of its own, drawn as a group.
//	  - A field typed by a union of classes is a CHOICE (Schema.Choice): a
//	    select of the classes — by the `label` of each class's metadata, or its
//	    name — and the form of the one chosen. Its value is an object of one
//	    key, the class chosen: `{gridLayout: {columns: 3}}`. In the schema it is
//	    a record with a field per class, so a path goes through the class:
//	    `posts.layout.gridLayout.columns`.
//	  - A `dirChoice` is a choice of a DIRECTORY (DirChoiceType): its options
//	    are the directories a glob finds in the FS the application gives
//	    (Builder.DirChoiceFS — the one its VM imports from), never the disk:
//
//	        [label="Formato", path="catalog/*/", include="*/card.gadx",
//	         ignore="_*,.*", entry="card.gadx", fields="format.gad:Fields",
//	         default="catalog/abnt"]
//	        format dirChoice
//
//	    `include` and `ignore` filter them, the module of the `fields` file
//	    of each (Builder.DirChoiceModule) labels and orders it (its `label`,
//	    its `order`) and names the class of its own fields, drawn under the
//	    select and switching with it. The value is the path chosen — of one
//	    with `fields`, `{"path": "catalog/abnt", "fields": {…}}` (DirValue)
//	    —; a path not offered is refused, and Builder.ResolveDirChoice
//	    imports the `entry` of only one that is. Every path is clean and
//	    relative (no `..`, nothing absolute, no `\`); without a FS the form
//	    says it has no options.
//	  - A type only the application knows is named by Builder.TypeOf, asked
//	    first for every field of a single type: it answers the component the
//	    field is drawn with (registered with Builder.Type).
//	  - `[label="…", hint="…", help="…"]` on a field names it where the
//	    FieldInfoFunc gives it no words.
//	  - A text of the metadata — label, hint, help, placeholder, prefix,
//	    suffix, sample, on a field, a class, a member of an enum, and a
//	    dirChoice module's `export label` — may be a dict of the languages
//	    (go-rvq/rvq#47): `[label={_pt_BR: "Título", en_US: "Title"}]`. Its
//	    keys are languages (pt_BR, en_US, "pt-BR": no case, _ and - the
//	    same); the prefix _ marks the default. The text of the language of
//	    the request: its own, one of its language (pt of pt-PT), the
//	    default, the first of the keys. A language unknown is no error.
//	    Read, the metadata has the default under the key (a string, read as
//	    ever) and the texts under key+TextsSuffix; Schema.In is the schema
//	    in a language, and the draws (ComponentFunc, DetailComponent,
//	    ListComponent, FieldDisplay, DecodeForm) and the items of a select
//	    are in the language of the request. MetaText reads one out of a
//	    schema.
//
// # A whole use, end to end
//
//	schema, err := schemaform.Parse("class Link { label str; icon str; href str }\nexport type default []Link")
//	if err != nil {
//	    return err
//	}
//
//	b := schemaform.New().
//	    FieldInfo(func(ctx *web.EventContext, path string) schemaform.FieldInfo {
//	        w := words[path] // whatever the application calls this field
//	        return schemaform.FieldInfo{Label: w.Label, Hint: w.Hint}
//	    }).
//	    EnumItems(func(ctx *web.EventContext, path string, f *schemaform.Field) ([]schemaform.EnumItem, error) {
//	        if path != "icon" {
//	            return nil, nil
//	        }
//	        return iconsOf(ctx) // a list only the request knows
//	    })
//
//	// drawing: the form over the value the record holds
//	mb.Editing().Field("Links").ComponentFunc(b.ComponentFunc(schema))
//	initial, err := b.DecodeValue(record.Links) // the stored text -> the form's value
//
//	// reading back, on save
//	value, err := b.DecodeForm(ctx, schema, ctx.R.Form, "Links")
//	if err != nil {
//	    return err // a value no select offered, or a list that could not be fetched
//	}
//	record.Links, err = b.EncodeValue(value)
package schemaform
