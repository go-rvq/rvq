//go:build !formscore

package schemaform

import (
	"encoding/json"
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// Diff registers (or replaces) the component that draws two versions of a value
// of this type (Context.Diff), beside the ones that write it (Type) and show it
// (Display): compared, and — with no Revert of its own — put back. A type with
// none is drawn by its display on each side, its input after a revert.
func (b *Builder) Diff(name string, f ComponentFunc) *Builder {
	if b.diffs == nil {
		b.diffs = map[string]ComponentFunc{}
	}
	b.diffs[name] = f
	return b
}

// Revert registers the component of this type for a version put back alone
// (Diff): the value after it edited.
func (b *Builder) Revert(name string, f ComponentFunc) *Builder {
	if b.reverts == nil {
		b.reverts = map[string]ComponentFunc{}
	}
	b.reverts[name] = f
	return b
}

// DiffSame says when two values of this type are the same, their JSON different
// (1.5 and 1.50).
func (b *Builder) DiffSame(name string, f presets.DiffSameFunc) *Builder {
	if b.sames == nil {
		b.sames = map[string]func(old, current json.RawMessage) bool{}
	}
	b.sames[name] = sameOf(f)
	return b
}

// DiffFunc is the component registered for two versions of a value of a type in
// mode (presets.COMPARE, presets.REVERT); nil, none.
func (b *Builder) DiffFunc(name string, mode presets.FieldMode) ComponentFunc {
	if mode.IsRevert() {
		if f := b.reverts[name]; f != nil {
			return f
		}
	}
	return b.diffs[name]
}

func sameOf(f presets.DiffSameFunc) func(old, current json.RawMessage) bool {
	return func(old, current json.RawMessage) bool {
		return f(presets.DiffValue{Raw: old}, presets.DiffValue{Raw: current})
	}
}

// ValueDiffFunc draws two versions of a value by the display of its type and,
// after a revert, its input.
func ValueDiffFunc(c *Context) h.HTMLComponent {
	return presets.ValueDiffComponentFunc(c.Form, c.Event)
}

func defaultDiffs() map[string]ComponentFunc {
	out := map[string]ComponentFunc{
		// in words: the dash its display draws when off says none
		"bool": func(c *Context) h.HTMLComponent { return presets.BoolDiffComponentFunc(c.Form, c.Event) },
	}
	for _, name := range []string{DefaultType, "int", "uint", "color", "float", "decimal", "text", "html", "time",
		"date", "cdate", "cdtime", "ctime", RangeType, "duration", FileType, ImageType, AddressType, DirChoiceType, FormType} {
		out[name] = ValueDiffFunc
	}
	return out
}

func defaultSames() map[string]func(old, current json.RawMessage) bool {
	out := map[string]func(old, current json.RawMessage) bool{"time": sameOf(presets.SameTime)}
	for _, name := range []string{"int", "uint", "float", "decimal"} {
		out[name] = sameOf(presets.SameNumber)
	}
	return out
}

// PathNode is the node of value (presets.PathNode), what a path goes on into by
// the fields of schema — a record's, the class of a choice —: each drawn by the
// display and the input of its type, with the words and the options its form has
// in the language of the request. A list is one value.
func (b *Builder) PathNode(ctx *web.EventContext, schema *Schema, value any) *presets.PathNode {
	if schema == nil {
		return nil
	}
	schema = schema.In(languageOfEvent(ctx))
	return b.pathNode(ctx, schema, value, &Field{Type: FormType, Schema: schema}, "")
}

func (b *Builder) pathNode(ctx *web.EventContext, schema *Schema, value any, f *Field, path string) *presets.PathNode {
	n := &presets.PathNode{ReadOnly: f.ReadOnly, Value: value}
	// (Filled writes in what it is given: the value is the record's)
	filled := func() any { return schema.Filled(copyValue(value)) }
	if path != "" {
		n.Label = displayLabel(&Context{Field: f, Event: ctx, Builder: b, Path: path})
		n.Value = valueAt(value, path)
	}
	n.Shown = func() any { return FieldShown(schema, copyValue(value), path) }
	n.Detail = func() h.HTMLComponent {
		if path == "" {
			return b.DetailComponent(ctx, schema, filled())
		}
		show, portal := b.FieldDisplay(ctx, schema, filled())
		comp := show(path)
		if comp == nil {
			return nil
		}
		return h.Components(comp, portal)
	}
	if !f.ReadOnly {
		n.Editor = func(bind string) h.HTMLComponent {
			draw, portal := b.FieldForm(ctx, schema, filled())
			input := draw(path, bind)
			if input == nil {
				return nil
			}
			return h.Components(input, portal)
		}
		n.Read = func(v any) (any, error) {
			if f.OptionsFunc == nil {
				return b.FieldValue(ctx, schema, path, v)
			}
			items, err := b.dynOptions(ctx, schema, filled()).of(path)
			if err != nil && f.OptionsError != OptionsErrorWarn {
				return nil, fmt.Errorf("%s: %s: %w", n.Label, messagesOf(ctx).ItemsUnavailableOnSave, err)
			}
			return b.fieldValue(ctx, schema, path, v, map[string][]EnumItem{path: items})
		}
	}
	n.Diff = func(mode presets.FieldMode) presets.FieldComponentFunc {
		draw := b.DiffFunc(f.Type, mode)
		if draw == nil {
			return nil
		}
		return func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return draw(&Context{Field: f, Path: path, Form: field, Event: ctx, Builder: b, Diff: field.Diff})
		}
	}
	if same := b.sames[f.Type]; same != nil {
		n.Same = func(old, current presets.DiffValue) bool { return same(old.Raw, current.Raw) }
	}
	in := f.Schema
	switch {
	case in == nil:
		return n
	case in.Slice:
		n.Kind = presets.PathList
		return n
	case in.Choice:
		n.Kind = presets.PathChoice
	default:
		n.Kind = presets.PathStruct
	}
	n.Names = func() (out []string) {
		for _, x := range shownFields(in.Fields) {
			out = append(out, x.Name)
		}
		return
	}
	n.Open = func(name string) *presets.PathNode {
		x := fieldNamed(in.Fields, name)
		if x == nil || name == WarningsField {
			return nil
		}
		return b.pathNode(ctx, schema, value, x, join(path, name))
	}
	return n
}

// copyValue is a value of its own, its records and lists too.
func copyValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = copyValue(x)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = copyValue(x)
		}
		return out
	}
	return v
}

// valueAt is what value says at path; nil, nothing.
func valueAt(value any, path string) any {
	for _, name := range presets.PathSegments(path) {
		value = recordValue(value, name)
	}
	return value
}

// PathOpener is the presets.PathOpener of a field drawn by ComponentFunc(schema).
func (b *Builder) PathOpener(schema *Schema) presets.PathOpener {
	return func(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
		return b.PathNode(ctx, schema, b.readOnlyData(field))
	}
}
