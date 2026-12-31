# Fields

The fields layer decides which fields a resource shows, how each renders, and how
it is written back.

## FieldsBuilder & FieldBuilder

A `FieldsBuilder` holds the ordered `FieldBuilder`s and the layout. `Listing`,
`Editing`, `Creating` and `Detailing` each embed one.

```go
e.Field("Title").
    ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent { ... }).
    SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error { ... }).
    SetI18nLabel(func(ctx context.Context) string { return "..." })
```

Key `FieldsBuilder` calls: `Field(name)`, `Only(...)`, `Except(...)`,
`HiddenField(...)`, `FieldNames()`, `CurrentLayout()`. The layout can be flat
names, rows (`[]string`) or `*FieldsSection` groups — groups produce nested
column headers in tables/listing.

## Layout & sections

```go
e := m.Editing(&presets.FieldsSection{
    Rows: [][]string{
        {"FirstName", "LastName"},
        {"Email"},
    },
})
```

`FieldsSection{Name, Title, Rows}` groups fields; nested sections nest headers.
`FieldsLayout` is the `[]any` of `string` / `[]string` / `*FieldsSection`;
`FieldsLayout.Names()` flattens it to leaf names, and
`FieldBuilders.FieldTreeLayout(...)` builds the header tree.

## FieldContext

Passed to every component/setter. Important fields:

| Field | Meaning |
| --- | --- |
| `Obj` | the record |
| `Name` / `FormKey` | field name / full form key (`Parcelas[2].Valor`) |
| `Value()` / `StringValue()` | the current value |
| `Mode` | `FieldModeStack` (LIST / DETAIL / EDIT / NEW; `TRASH` qualifies LIST and DETAIL — test with `Has`, `IsList`, `IsDetail`, `IsTrash`: see [the trash](trash.md)) |
| `Label` / `InputLabel()` | display label / label to put on the input |
| `Errors` | validation errors for the field |
| `ReadOnly`, `Required`, `Disabled` | render flags |
| `MustInput` | render only the bare input (no label/hint/container) |
| `Nested` | nested config (`NestedSlice` / `NestedStruct`) |

## The convention a component follows

A component binds **the field's own key** and renders **the field's own value**:

```go
ed.Field("Body").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	return richeditor.RichEditor(db, field.FormKey).   // not "Body"
		Value(field.StringValue()).                    // not obj.(*Post).Body
		Label(field.Label)
})
```

Two things ride on it.

**The form key.** `field.FormKey` is the whole key — `Items[2].Label` inside a
nested form — while `field.Name` is only the field. A component that binds the
name posts to the wrong key the moment it is used one level down.

**The record stamp.** The optimistic lock hashes the fields the form edits,
reading each through its `FieldContext` — see
[record stamp](record-stamp.md). A component that binds another key, or that
renders a value it read some other way, is outside that hash: the guard then
compares something the form does not carry, and a change to what it DOES carry
goes unnoticed. The hash is only as true as this convention.

The convention is checked, not just written down:
`tests/listeditor/conformance_test.go` renders an edit form, reads every literal
`form["…"]` key out of the HTML and requires the record stamp to cover it.
`EditingBuilder.RecordStampKeys` is exported so an application can do the same
over its own forms.

`ValueOverride` is for DISPLAY only — `PasswordFieldComponentFunc` sets it to
`"***"`, a month selector sets it to the month's label. `Value()` returns it;
`RawValue()` does not, and `RawValue()` is what the stamp hashes and what the
form posts back.

## Default component funcs

`field_component_funcs.go` provides the built-in components, wired by field type
in `FieldDefaults.builtInFieldTypes()`:

| Mode | Defaults |
| --- | --- |
| WRITE (edit/new) | `TextFieldComponentFunc`, `NumberComponentFunc`, `CheckboxComponentFunc`, `DateTimeComponentFunc`, … |
| DETAIL | `ReadonlyComponentFunc`, `CheckboxReadonlyComponentFunc`, `DateTimeReadonlyComponentFunc` |
| LIST | `TDStringComponentFunc`, `TDReadonlyBoolComponentFunc` (already `<td>`) |

Wrappers: `FieldComponentWrapper` (adds a label container),
`FormFieldComponentWrapper`, `FieldWithHint` (adds the hint).

## Two versions of a value — `Diffing()` and `Reverting()`

A comparison (the history of a record) is a mode of the fields, as the listing, the
detail and the form are:

- `mb.Diffing()` — `COMPARE`: two versions, only read;
- `mb.Diffing().Reverting()` — `REVERT`: the old one read, the new one edited.

The component of a field in them reads the versions from `field.Diff` (`FieldDiff`): `Old`
and `Current` (`DiffSide`: the raw value, its text, its detail), the form key of what is
edited (`Key`). It is, in order: the field's (`Reverting()`'s, else `Diffing()`'s), what its
form of its own says (a schemaform type: `Builder.Diff`, `Builder.Revert`), its type's
(`FieldDefaults(presets.DIFF | presets.COMPARE | presets.REVERT)`), and the general one: the
detail on both sides, the editor of the form on the right of a revert.

```go
mb.Diffing().Field("Color").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	return field.Diff.Sides(ctx, func(side *presets.DiffSide) h.HTMLComponent { return swatch(side.Text) })
})
b.FieldDefaults(presets.DIFF).FieldType(Money{}).ComponentFunc(moneyDiff).SameFunc(sameMoney)
```

Their layout is the form's (`Editing`), taken at the request; `LayoutFunc` gives another.

What is inside a value is reached by its path (`FieldsBuilder.PathNode(…).At("Look.Color")`).
A field with a form of its own says it by `PathOpener` (`schemaform.Builder.PathOpener`):
never list its parts by hand.

The whole of it, with examples that run: [a JSON field in the history, value by value](../../packages/history/docs/JSON_FIELDS.md).

## A field of bits — `BitsComponentFunc`

An unsigned integer whose bits are options is drawn as chips, one an option:

```go
type SMTPReuse uint8

const (
	SMTPReuseUser SMTPReuse = 1 << iota
	SMTPReusePassword
	SMTPReuseHost
)

b.Field("Reuse").ComponentFunc(presets.BitsComponentFunc(
	presets.BitOption{Bit: uint64(SMTPReuseUser),
		Label:       func(ctx context.Context) string { return GetMessages(ctx).SMTPReuseUser },
		Description: func(ctx context.Context) string { return GetMessages(ctx).SMTPReuseUser_Desc }},
	// …
))
```

- **To edit** (new, edit): the chips toggle, and the field's value is the sum
  of the bits marked — a form value like any integer's.
- **In the detail**: the set ones marked (a check), the others outlined.
- Each option has a **label** and a **description**, both of the messages of the
  module (never written in the code): the description opens from a `?` icon at
  the right of its chip, on hover and on click — a click on the `?` does not
  toggle the chip.
- The field's label above the chips, its hint (`<Field>_Hint`) below.

A worked example, step by step: [the example application's field of bits](../../example/docs/bits-field.md).

## MustInput — bare inputs for table cells

Set `FieldContext.MustInput = true` to render **only the input**, with no label,
hint or surrounding container — for placing a field inside a table cell (the
column header carries the label). The default component funcs honour it:

- `InputLabel()` returns `""` when `MustInput` is set, so the vuetify `.Label(...)`
  and the custom select labels render nothing;
- `FieldWithHint` skips the hint;
- `FieldComponentWrapper` skips the label container.

This is what the list-editor table renderer uses for its cells — see
[list-editor.md](list-editor.md).

## Nested fields

A field can nest another fields set:

- `NestedStruct(mb, fb)` — an embedded struct.
- `NestedSlice(mb, fb)` — a has-many slice, edited with the list editor.

See [list-editor.md](list-editor.md).
