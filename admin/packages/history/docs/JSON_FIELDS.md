# A JSON field in the history, value by value

A field whose value is JSON (a struct with `serializer:json`, a map) can be compared and
reverted **in parts**: each value inside it is an item of the tree, with its label, its detail
on the left and its editor on the right. The history knows nothing of the field: the field says
what is inside it, by a `presets.PathOpener`.

The blocks marked `tested` in the source of this guide are excerpts of
`admin/json_field_example_test.go`, which runs with the suite (`TestJSONFieldExample`);
`TestJSONFieldGuide` fails when one of them is no longer the same. They belong to the package
itself: from outside, `New` and `*ModelHistory` are `history.New` and `*history.ModelHistory`, of
the import `history "github.com/go-rvq/rvq/admin/packages/history/admin"`.

- [The pieces](#the-pieces)
- [1. The model](#1-the-model)
- [2. The PathOpener](#2-the-pathopener)
- [3. Connecting: the field is in the form](#3-connecting-the-field-is-in-the-form)
- [4. Connecting: the field is edited on another page](#4-connecting-the-field-is-edited-on-another-page)
- [5. A value with its own detail and editor](#5-a-value-with-its-own-detail-and-editor)
- [6. An editor with its own form keys](#6-an-editor-with-its-own-form-keys)
- [7. The schema in gad](#7-the-schema-in-gad)
- [8. A component for a whole type](#8-a-component-for-a-whole-type)
- [PathNode reference](#pathnode-reference)
- [What is a single value](#what-is-a-single-value)
- [Permissions and validation](#permissions-and-validation)
- [What a revert posts](#what-a-revert-posts)
- [Testing](#testing)
- [Troubleshooting](#troubleshooting)

## The pieces

| Piece | What it is |
|---|---|
| `presets.PathNode` | what is at a path of the record (`Delivery.Days`): label, value, detail, editor, and the names of what is inside |
| `presets.PathOpener` | `func(field, ctx) *PathNode`: the node of the value of a field. This is the connection |
| `schemaform.Builder` | makes the nodes from a `Schema`: the usual way, with no node written by hand |
| `mb.Editing().Field(…)` | where a field of the form is connected |
| `mb.Diffing().Field(…)` | where a field the form does not have is connected |
| `history.New(db).Model(mb)` | the history; `ExtraFields` versions what is not in the form |

The flow: the history finds the values that differ → opens the node of each by its path → draws
`Detail` on both sides (compare), or `Detail` on the left and `Editor` on the right (revert) → on
submit, passes what the editor said through `Read` and saves only what is checked.

## 1. The model

<!-- tested -->
```go
type Delivery struct {
	Carrier string
	Days    int
	Free    bool
	Stops   []Stop
	Label   DeliveryLabel
}

type Stop struct{ City string }

// DeliveryLabel is one value: its file and its words go together.
type DeliveryLabel struct{ File, Alt string }

// MarshalJSON makes it one: a type that writes itself is not told apart.
func (l DeliveryLabel) MarshalJSON() ([]byte, error) {
	type plain DeliveryLabel
	return json.Marshal(plain(l))
}

type Product struct {
	ID       uint `gorm:"primarykey"`
	Name     string
	Delivery Delivery `gorm:"serializer:json"`
}
```

`Label` writes its own JSON so that it is a single value; see
[What is a single value](#what-is-a-single-value).

## 2. The PathOpener

The schema gives the fields and their types; the names are the **keys of the stored JSON**.

<!-- tested -->
```go
func deliverySchema() *schemaform.Schema {
	return &schemaform.Schema{Fields: []*schemaform.Field{
		{Name: "Carrier", Type: schemaform.DefaultType},
		{Name: "Days", Type: "int"},
		{Name: "Free", Type: "bool"},
		{Name: "Stops", Type: schemaform.FormType, Schema: &schemaform.Schema{
			Slice:  true,
			Fields: []*schemaform.Field{{Name: "City", Type: schemaform.DefaultType}},
		}},
		{Name: "Label", Type: schemaform.DefaultType},
	}}
}
```

The builder gives the labels, by path. In a real case they come from the messages of
`ctx.Context()`, in the language of the request. A list item adds no name: `Stops.City`.

<!-- tested -->
```go
func deliveryForm() *schemaform.Builder {
	return schemaform.New().FieldInfo(func(ctx *web.EventContext, path string) schemaform.FieldInfo {
		return schemaform.FieldInfo{Label: map[string]string{
			"Carrier": "Carrier name", "Days": "Days to deliver", "Free": "Free shipping",
			"Stops": "Stops on the way", "Stops.City": "City", "Label": "Shipping label",
		}[path]}
	})
}
```

And the `PathOpener` joins both with the value of the record:

<!-- tested -->
```go
func deliveryPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	d, ok := field.Value().(Delivery)
	if !ok {
		return nil
	}
	return deliveryForm().PathNode(ctx, deliverySchema(), jsonMap(d))
}

// jsonMap is v by the keys its JSON has.
func jsonMap(v any) map[string]any {
	out := map[string]any{}
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}
```

Each type of the schema already brings its detail, editor, validation, default and its rule of
equality (`1.5` and `1.50` are the same number). Do not list the parts by hand: what the schema
has, the tree has.

When the value is already a map (or the text of the JSON) drawn by
`schemaform.Builder.ComponentFunc(schema)`, the `PathOpener` is one line:

```go
mb.Editing().Field("Data").ComponentFunc(form.ComponentFunc(schema)).PathOpener(form.PathOpener(schema))
```

## 3. Connecting: the field is in the form

<!-- tested -->
```go
// In the form of the model.
func deliveryInForm(db *gorm.DB, mb *presets.ModelBuilder) *ModelHistory {
	mb.Editing("Name", "Delivery")
	mb.Editing().Field("Delivery").
		ComponentFunc(deliveryInput).
		SetterFunc(deliverySetter).
		PathOpener(deliveryPath)

	return New(db).Model(mb).Build()
}
```

`ComponentFunc` and `SetterFunc` are the usual ones of the form; the history only needs the
`PathOpener`. Set it on `Editing()`: it serves both comparing and reverting. If the detail of the
model draws the field in another way, give one to `Detailing()` too.

## 4. Connecting: the field is edited on another page

A field the form does not have (an SEO with a page of its own, a settings tab) is connected by
`Diffing()` and versioned by `ExtraFields`:

<!-- tested -->
```go
// Written at a page of its own.
func deliveryElsewhere(db *gorm.DB, mb *presets.ModelBuilder) *ModelHistory {
	mb.Editing("Name")
	mb.Diffing().Field("Delivery").
		PathOpener(deliveryOwnPath).
		SetterFunc(deliverySetter)

	return New(db).Model(mb).ExtraFields("Delivery").Build()
}
```

- The `SetterFunc` reads what the editors with
  [form keys of their own](#6-an-editor-with-its-own-form-keys) post; with none of them, it is not
  needed.
- Whoever saves the other page must go through the `Saver` of the model, which records the
  revision: `mb.Editing().Saver(obj, mb.MustRecordID(obj), ctx)`. Outside the admin, use
  `mh.Record(…)`.
- In the tree, the field comes after the fields of the form.
- When both have the field, the one of `Editing()` is used.

The SEO of rvq is this case: `seo.Builder.ConfigureDiffing(mb, "Seo")` (`admin/seo/parts.go`).

## 5. A value with its own detail and editor

Wrap the `Open` of the node and change only what you need:

<!-- tested -->
```go
func deliveryOwnPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	n := deliveryPath(field, ctx)
	if n == nil {
		return nil
	}
	d := field.Value().(Delivery)
	open := n.Open
	n.Open = func(name string) *presets.PathNode {
		in := open(name)
		if in == nil {
			return nil
		}
		switch name {
		case "Carrier":
			carrierNode(in, d.Carrier)
		case "Free":
			freeNode(in, d.Free)
		case "Label":
			labelNode(in, field.FormKey+".Label", d.Label)
		}
		return in
	}
	return n
}
```

<!-- tested -->
```go
func carrierNode(n *presets.PathNode, carrier string) {
	n.Detail = func() h.HTMLComponent {
		if carrier == "" {
			return nil
		}
		return v.VChip(h.Text(carrier))
	}
	n.Editor = func(bind string) h.HTMLComponent {
		return v.VSelect().Items([]string{"Acme", "Globex"}).Attr("v-model", bind)
	}
	n.Read = func(value any) (any, error) {
		s, _ := value.(string)
		if s != "Acme" && s != "Globex" {
			return nil, errors.New("unknown carrier")
		}
		return s, nil
	}
	n.Same = func(old, current presets.DiffValue) bool {
		return strings.EqualFold(string(old.Raw), string(current.Raw))
	}
}
```

- `Editor` receives `bind`, the JavaScript expression of the value (`field.value`): bind it with
  `v-model`.
- `Read` receives what the editor said, as JSON gives it, and returns what is stored; `nil` is no
  value; the error is shown on the field and nothing is saved.
- `Detail` returns `nil` when there is nothing to show.
- `Read` also tells the history that the value belongs to the form of this field: in a node
  written by hand, always give one.

A `bool` is drawn by its type (Yes, No), not by `Detail`. To use yours, replace the component of
the two versions:

<!-- tested -->
```go
func freeNode(n *presets.PathNode, free bool) {
	n.Detail = func() h.HTMLComponent {
		if free {
			return h.Text("Free delivery")
		}
		return h.Text("Paid delivery")
	}
	// a switch is drawn by its type: by the detail above instead
	n.Diff = func(presets.FieldMode) presets.FieldComponentFunc { return presets.ValueDiffComponentFunc }
}
```

## 6. An editor with its own form keys

A component that already writes to the form by name (a media box, a selector) does not bind to
`bind`. Set `FormKeys` and give it keys **under the path of the value**; they are read by the
`SetterFunc` of the field.

<!-- tested -->
```go
func labelNode(n *presets.PathNode, key string, label DeliveryLabel) {
	n.Detail = func() h.HTMLComponent {
		if label.File == "" {
			return nil
		}
		return h.Img(label.File).Alt(label.Alt)
	}
	n.FormKeys = true
	n.Editor = func(string) h.HTMLComponent {
		return h.Div(
			v.VTextField().Attr(web.VField(key+".File", label.File)...),
			v.VTextField().Attr(web.VField(key+".Alt", label.Alt)...),
		)
	}
	n.Read = func(value any) (any, error) {
		var l DeliveryLabel
		raw, err := json.Marshal(value)
		if err == nil {
			err = json.Unmarshal(raw, &l)
		}
		return l, err
	}
	n.Shown = func() any {
		if label.File == "" {
			return nil
		}
		return label
	}
}
```

The setter receives **only the keys of that value**; write only those that came, or you will erase
the rest of the JSON:

<!-- tested -->
```go
// deliverySetter reads the keys of the form of the field: those posted alone.
func deliverySetter(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
	d := &obj.(*Product).Delivery
	for key, to := range map[string]*string{
		".Carrier":    &d.Carrier,
		".Label.File": &d.Label.File,
		".Label.Alt":  &d.Label.Alt,
	} {
		if ctx.R.Form.Has(field.FormKey + key) {
			*to = ctx.R.Form.Get(field.FormKey + key)
		}
	}
	return nil
}
```

`Shown` is the value as the form shows it; here, `nil` says that a label with no file is none, and
that side reads "Empty in this version".

## 7. The schema in gad

The same schema can be a gad text (a file, a database record), with labels, options, limits and
defaults in its metadata:

<!-- tested -->
```go
const deliveryGad = `
export class default {
	[label="Carrier name", options=(;acme="Acme", globex="Globex")]
	carrier? str
	[label="Days to deliver", min=1, max=60]
	days int = 5
	[label="Free shipping"]
	free bool = false
}`

func gadPath() (presets.PathOpener, error) {
	form := schemaform.New()
	schema, err := form.Parse(deliveryGad)
	if err != nil {
		return nil, err
	}
	return form.PathOpener(schema), nil
}
```

Options, static or given by a function (`[options=…]`), show by their labels in the editor of the
revert, with no code. If the schema changes with the record, resolve it inside your `PathOpener`
and return `form.PathNode(ctx, schema, value)`.

## 8. A component for a whole type

To change every value of a type, instead of one node:

```go
// of a type of the schema
form.Diff("color", colorDiff).    // compare and, with no Revert, revert
	Revert("color", colorRevert). // revert only
	DiffSame("color", sameColor)

// of a Go type, in the whole admin
b.FieldDefaults(presets.DIFF).FieldType(Money{}).ComponentFunc(moneyDiff).SameFunc(sameMoney)

// of a field of a model
mb.Diffing().Field("Color").ComponentFunc(colorCompare)
mb.Diffing().Reverting().Field("Color").ComponentFunc(colorRevert)
```

The component reads the two versions from `field.Diff` and draws them with `Sides` (read only),
`Edit` (detail and editor) or `Editors` (both texts in their own editor). See
[Two versions of a value](../../../presets/docs/fields.md#two-versions-of-a-value--diffing-and-reverting).

## PathNode reference

| Field | What for | Without it |
|---|---|---|
| `Kind` | `PathValue`, `PathStruct`, `PathChoice`, `PathList` | a value |
| `Label` | its name in the tree | the name of the field |
| `Value` | the value; `nil`, none | — |
| `ReadOnly` | compared only | editable |
| `Detail` | how it is read | the text of the value |
| `Editor(bind)` | what writes it | only its text, or nothing |
| `FormKeys` | the `Editor` uses form keys of its own | it uses `bind` |
| `Read(value)` | validates and converts what the editor said | the value follows the rules of the Go type of the field |
| `Shown()` | the value as the form shows it, with its default | `Value` |
| `Same(old, current)` | two different JSONs that are the same value | the rule of the Go type, or the JSON itself |
| `Diff(mode)` | the component that draws the two versions | the one of the type |
| `Names()`, `Open(name)` | what is inside | a value with no parts |

`Name`, `Path` and `Parent` are filled in by whoever opens the path. `n.At("Look.Color")` opens a
path; `n.Children()` are the nodes inside; `n.Labels()`, the labels from the top.

In the top node (the whole field), `Label`, `Type` and `Field` are those of the field; so are
`Detail` and `Editor` when missing. If the schema does not draw the whole field well, set the
`Editor`, `Read` and `Shown` of the top node to `nil` and give it the `Detail` of the page, as the
SEO does.

## What is a single value

These are compared and reverted whole, never opened:

- a **list** (`Slice: true`), not item by item;
- `time.Time`, a media box and **every type with a `MarshalJSON` of its own**;
- a field with a `FieldContentHandler`, a relation (`ReferenceFields`) and a `Group`.

A plain struct inside the JSON is **always opened** into its fields, even when its node has an
`Editor`. To make it a single value, give it a `MarshalJSON`, as `DeliveryLabel` does. A key with
`.`, `[` or `]` does not fit in a path: what holds it is compared whole.

`WholeFields("Delivery")` prevents reverting by **chunks of text**; with a `PathOpener`, the parts
are still reverted one by one.

## Permissions and validation

What the user may not edit is only compared, with a note, and stays as it is; what they may not
read is not shown. On submit everything is checked again, in this order: the permission of the
record, the signature of the form, the permission of each field sent, `Read` and the setter, the
validation of the form of the record, the save. An error at any step saves nothing.

## What a revert posts

Whoever calls the action over HTTP, or tests it, sends:

| Key | What it says |
|---|---|
| `hash` | the revision to go back to |
| `field` | this value only (`Delivery.Label`); without it, all that differ |
| `kept.<path>` | `1`: do not revert this one |
| `edited.<path>` | the value typed in place of the revision's: the text, or the JSON when it is not a text |
| `pending.<path>` | JSON with the keys of a `FormKeys` editor, for the setter to read |
| `__formSign`, `__revertSign` | the signatures, taken from the preview |

The preview and the submit must be of the same request: with `field` in the submit, open the
preview with `field`. A path that is not in the revert is refused.

## Testing

Check at least: the labels in the preview, one part kept while the others are reverted, a typed
value and a refused one. `TestJSONFieldExample` does all four. For the `PathOpener` alone:

```go
n := fb.PathNode(&presets.ToComponentOptions{SkipPermVerify: true}, nil, obj, presets.FieldModeStack{presets.EDIT}, ctx).At("Delivery")
days := n.At("Days") // Label, Value, Detail(), Editor("field.value"), Read(…)
```

If the type gains a field the schema does not have, it shows with no label and no editor: walk the
keys of the JSON and require a node for each, as `admin/seo/parts_test.go` does.

## Troubleshooting

| Symptom | Cause |
|---|---|
| the field does not show | it is not versioned: `ExtraFields` is missing, or the save does not go through the `Saver` |
| it shows as JSON, with no parts | the `PathOpener` is missing, or returned `nil` (`field.Value()` is of another type) |
| the name of the field instead of its label | `FieldInfo` does not answer for that path |
| the node has an editor, and the tree shows its parts | it is a plain struct: give it a `MarshalJSON` |
| my `Detail` does not show | the type has a drawing of its own (`bool`): `Diff` with `presets.ValueDiffComponentFunc` |
| reverting one part erases the others | the setter builds a new value instead of writing only the keys that came |
| "is not in this revert" | the path does not differ, or the preview was of another request |
