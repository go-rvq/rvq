package presets

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/zeroer"
	"github.com/go-rvq/rvq/x/i18n"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// FieldDiff are the two versions of a value a component of the mode DIFF draws
// (FieldContext.Diff): in COMPARE both read, in REVERT the current one edited.
type FieldDiff struct {
	// Path is the value's in the record ("Options.Look.Color")
	Path string
	// Old is the version before — of a revert, the value there is —; Current,
	// the one after
	Old, Current DiffSide
	// Key is where the page keeps the text of the current as it is edited
	// (form[Key]); "", it is only read
	Key string
	// IsText: the text of the value is itself, not its JSON
	IsText bool
	// Lines: an HTML edited is kept a block a line
	Lines bool
	// TakeOld, TakeCurrent are the titles of the buttons of a change: the
	// old's into the current, the current's into the old side
	TakeOld, TakeCurrent string
	// TakePart is the title of the checkbox of a change; TakeAllOld and
	// TakeAllCurrent, of the buttons that give the current all of the old, and
	// its first text again
	TakePart, TakeAllOld, TakeAllCurrent string
	// Keep is the name, in the form, that says the value is not chosen, beside
	// Key
	Keep string
	// Submit makes the server read an input of its own keys of the form
	// (PathNode.FormKeys); nil, none does
	Submit func(b *vx.VXFieldEditBuilder)

	// Merged is the two in one, what was taken out and put in marked; set by the
	// component that draws it
	Merged h.HTMLComponent
	// SameDrawn: the two are drawn the same (Sides)
	SameDrawn bool
	// Live: what is drawn follows what is edited by itself (Editors)
	Live bool
}

// DiffSide is one of the versions of a value.
type DiffSide struct {
	Label string
	Value DiffValue
	// Node is the value in its record; nil, nothing of the form says it
	Node *PathNode
	// Text is it as text; Shown, as its form shows it (its default), as text
	Text, Shown string
	// Absent: there is nothing, nor a default of it
	Absent bool
	// Detail is it drawn as the detail does; nil, nothing does
	Detail func() h.HTMLComponent
}

// DiffValue is a version of a value.
type DiffValue struct {
	// Raw is its JSON; nil, there is none
	Raw json.RawMessage
	// Type is its Go type; nil, not known (one inside a map)
	Type reflect.Type
}

// Null says there is no value.
func (v DiffValue) Null() bool {
	s := string(bytes.TrimSpace(v.Raw))
	return s == "" || s == "null"
}

// Empty says there is nothing in it: none, an empty text or list, or what its
// type says is none (zeroer: an ID, a date, a record with nothing in it). A
// switch that is off and a 0 are values.
func (v DiffValue) Empty() bool {
	switch string(bytes.TrimSpace(v.Raw)) {
	// (the last ones: an editor of rich texts with nothing written)
	case "", "null", "[]", "{}", `""`, `"<p></p>"`, `"\u003cp\u003e\u003c/p\u003e"`:
		return true
	}
	t := v.Type
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() == reflect.Interface {
		return false
	}
	p := reflect.New(t)
	if json.Unmarshal(v.Raw, p.Interface()) != nil {
		return false
	}
	if _, says := p.Interface().(zeroer.Zeroer); !says {
		if k := t.Kind(); k == reflect.Bool || k >= reflect.Int && k <= reflect.Complex128 {
			return false
		}
	}
	return zeroer.IsZero(p.Elem().Interface())
}

// DiffSameFunc says two values of a type are the same, their JSON different.
type DiffSameFunc func(old, current DiffValue) bool

// Same is f of the two, neither none; a nil f, their JSON's.
func (f DiffSameFunc) Same(old, current DiffValue) bool {
	if old.Null() || current.Null() {
		return old.Null() && current.Null()
	}
	return bytes.Equal(bytes.TrimSpace(old.Raw), bytes.TrimSpace(current.Raw)) || f != nil && f(old, current)
}

// SameNumber: 1.5 and 1.50.
func SameNumber(old, current DiffValue) bool {
	a, okA := new(big.Rat).SetString(strings.Trim(string(old.Raw), `" `))
	b, okB := new(big.Rat).SetString(strings.Trim(string(current.Raw), `" `))
	return okA && okB && a.Cmp(b) == 0
}

// SameTime: one instant, in two zones.
func SameTime(old, current DiffValue) bool {
	var a, b time.Time
	return json.Unmarshal(old.Raw, &a) == nil && json.Unmarshal(current.Raw, &b) == nil && a.Equal(b)
}

// Sides are the two versions side by side, each as show draws it; one with
// nothing says so.
func (d *FieldDiff) Sides(ctx *web.EventContext, show func(side *DiffSide) h.HTMLComponent) h.HTMLComponent {
	html := [2]string{}
	for i, s := range []*DiffSide{&d.Old, &d.Current} {
		if !s.Absent {
			html[i] = diffHTML(show(s), ctx)
		}
	}
	d.SameDrawn = html[0] == html[1]
	side := func(label, body, border string) h.HTMLComponent {
		if body == "" {
			return h.Div(
				h.Div(h.Text(label)).Class("vx-diff-side-label"),
				vx.DiffEmpty(ctx.Context()).(*h.HTMLTagBuilder).Style("flex:1 1 auto"),
			).Style("min-width:0;display:flex;flex-direction:column;" + border)
		}
		return h.Div(
			h.Div(h.Text(label)).Class("vx-diff-side-label"),
			h.Div(h.RawHTML(body)).Class("pa-3"),
		).Style("min-width:0;overflow-x:auto;" + border)
	}
	return h.Div(
		side(d.Old.Label, html[0], ""),
		side(d.Current.Label, html[1], "border-left:1px solid rgba(var(--v-border-color),var(--v-border-opacity))"),
	).Style("display:grid;grid-template-columns:1fr 1fr;min-height:100%")
}

func diffHTML(comp h.HTMLComponent, ctx *web.EventContext) string {
	if comp == nil {
		return ""
	}
	var buf bytes.Buffer
	if h.Fprint(&buf, comp, web.ContextWithEventContext(ctx.Context(), ctx)) != nil {
		return ""
	}
	return strings.TrimSpace(buf.String())
}

// Edit is the old version, as show draws it, beside input: what writes the
// current one, bound to DiffBind, or — keys — by its own keys of the form.
func (d *FieldDiff) Edit(ctx *web.EventContext, show func(side *DiffSide) h.HTMLComponent, input h.HTMLComponent, keys bool) h.HTMLComponent {
	var old h.HTMLComponent
	if !d.Old.Absent {
		if s := diffHTML(show(&d.Old), ctx); s != "" {
			old = h.RawHTML(s)
		}
	}
	b := vx.VXFieldEdit(old, input).
		Edited("form", d.Key).
		Texts(d.Old.Text, d.Current.Text, d.IsText).
		Shown(d.Old.Shown, d.Current.Shown).
		Labels(d.Old.Label, d.Current.Label, d.TakeOld).
		Kept(d.Keep).
		OldEmpty(d.Old.Absent)
	if keys && d.Submit != nil {
		d.Submit(b)
	}
	return b
}

// DiffBind is the JavaScript expression an input of FieldDiff.Edit is bound to.
const DiffBind = "field.value"

// Editors compares the two texts in the editor they are written in, each made
// with the attributes of its value.
func (d *FieldDiff) Editors(editor func(value ...any) h.HTMLComponent) h.HTMLComponent {
	d.Live = true
	current := []any{":model-value", h.JSONString(d.Current.Text)}
	if d.Key != "" {
		current = []any{"v-model", vx.EditorCompareBind}
	}
	b := vx.VXEditorCompare(editor(":model-value", h.JSONString(d.Old.Text)), editor(current...)).
		Labels(d.Old.Label, d.Current.Label).Titles(d.TakeOld, d.TakeCurrent).Editable(d.Key != "").Lines(d.Lines)
	if d.Key != "" {
		b.Edited("form", d.Key, d.Keep, d.Old.Text, d.Current.Text).PartTitles(d.TakePart, d.TakeAllOld, d.TakeAllCurrent)
	}
	return b
}

// DiffShowFunc draws one of the versions of a value.
type DiffShowFunc func(side *DiffSide, field *FieldContext, ctx *web.EventContext) h.HTMLComponent

// DiffInputFunc draws what writes a value no field of the form does, bound to a
// JavaScript expression.
type DiffInputFunc func(bind string, field *FieldContext, ctx *web.EventContext) h.HTMLComponent

// DiffComponentFunc is the component of the mode DIFF of a value drawn by show
// (nil: its detail) and, no field of the form writing it, written by input (nil:
// none, it is written as text): compared side by side; of a revert, the detail
// beside the editor of the value. nil of a revert when nothing writes it.
func DiffComponentFunc(show DiffShowFunc, input DiffInputFunc) FieldComponentFunc {
	return func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
		d := field.Diff
		draw := func(side *DiffSide) h.HTMLComponent {
			if show != nil {
				if comp := show(side, field, ctx); comp != nil {
					return comp
				}
			}
			if side.Detail != nil {
				return side.Detail()
			}
			return nil
		}
		if !field.Mode.IsRevert() || d.Key == "" {
			return d.Sides(ctx, draw)
		}
		if n := d.Current.Node; n != nil && n.Editor != nil {
			if in := diffHTML(n.Editor(DiffBind), ctx); in != "" {
				return d.Edit(ctx, draw, h.RawHTML(in), n.FormKeys)
			}
		}
		if input != nil {
			if in := input(DiffBind, field, ctx); in != nil {
				return d.Edit(ctx, draw, in, false)
			}
		}
		return nil
	}
}

// The components of the mode DIFF of the built-in types.
var (
	// ValueDiffComponentFunc: by its detail and its editor.
	ValueDiffComponentFunc = DiffComponentFunc(nil, nil)
	// BoolDiffComponentFunc: in words, by the icon of a box; a switch.
	BoolDiffComponentFunc = DiffComponentFunc(func(side *DiffSide, _ *FieldContext, ctx *web.EventContext) h.HTMLComponent {
		value := side.Shown
		if value == "" {
			value = string(bytes.TrimSpace(side.Value.Raw))
		}
		msgs := i18n.GetMessages(ctx.Context())
		icon, color, word := "mdi-checkbox-blank-outline", "grey", msgs.No
		if value == "true" {
			icon, color, word = "mdi-checkbox-marked", "primary", msgs.Yes
		}
		return h.Span("").Children(v.VIcon(icon).Color(color).Class("me-2"), h.Text(word))
	}, func(bind string, _ *FieldContext, _ *web.EventContext) h.HTMLComponent {
		return v.VSwitch().Color("primary").Density(v.DensityCompact).HideDetails(true).Attr("v-model", bind)
	})
	// NumberDiffComponentFunc: by its detail; a field of numbers.
	NumberDiffComponentFunc = DiffComponentFunc(nil, func(bind string, _ *FieldContext, _ *web.EventContext) h.HTMLComponent {
		return v.VTextField().Type("number").Variant(v.FieldVariantUnderlined).Attr("v-model.number", bind)
	})
)

// DiffingBuilder are the fields of a model in the mode COMPARE: two versions of
// a record, only read. A field with none is drawn by the one of its type
// (FieldDefaults(DIFF)).
type DiffingBuilder struct {
	mb *ModelBuilder
	FieldsBuilder
	layout    DiffLayoutFunc
	reverting *RevertingBuilder
}

// RevertingBuilder are the fields of a model in the mode REVERT
// (DiffingBuilder.Reverting).
type RevertingBuilder struct {
	FieldsBuilder
	layout DiffLayoutFunc
}

// DiffLayoutFunc is the layout of two versions of a record, asked at the
// request: field.Diff has the two.
type DiffLayoutFunc func(field *FieldContext, ctx *web.EventContext) FieldsLayout

// Diffing are the fields of the model as two versions of a record compare them.
func (mb *ModelBuilder) Diffing() *DiffingBuilder {
	if mb.diffing == nil {
		mb.diffing = &DiffingBuilder{mb: mb, FieldsBuilder: FieldsBuilder{model: mb.model}, reverting: &RevertingBuilder{FieldsBuilder: FieldsBuilder{model: mb.model}}}
	}
	return mb.diffing
}

// Reverting are the fields in the mode REVERT — a version put back, the side
// after it edited —: one with none is the one of Diffing. Its SetterFunc reads
// what its input posts; none, the one of Editing.
func (b *DiffingBuilder) Reverting() *RevertingBuilder { return b.reverting }

// LayoutFunc sets the layout of both modes; none, the one Editing has at the
// request: a revision holds what was saved, and the editing says what is.
func (b *DiffingBuilder) LayoutFunc(f DiffLayoutFunc) *DiffingBuilder {
	b.layout = f
	return b
}

// LayoutFunc sets the layout of the mode REVERT; none, the one of Diffing.
func (b *RevertingBuilder) LayoutFunc(f DiffLayoutFunc) *RevertingBuilder {
	b.layout = f
	return b
}

// LayoutOf is the layout of mode (COMPARE, REVERT) at the request.
func (b *DiffingBuilder) LayoutOf(mode FieldMode, field *FieldContext, ctx *web.EventContext) FieldsLayout {
	if mode.Has(REVERT) && b.reverting.layout != nil {
		return b.reverting.layout(field, ctx)
	}
	if b.layout != nil {
		return b.layout(field, ctx)
	}
	return b.mb.Editing().CurrentLayout()
}

// component is what draws the field name in mode; nil, none was given.
func (b *DiffingBuilder) component(name string, mode FieldMode) FieldComponentFunc {
	if mode.Has(REVERT) {
		if f := b.reverting.GetField(name); f != nil && f.compFunc != nil {
			return f.compFunc
		}
	}
	if f := b.GetField(name); f != nil && f.compFunc != nil {
		return f.compFunc
	}
	return nil
}

// diffDefaults are the components of the mode DIFF by type: both modes', and
// those of one of them.
type diffDefaults struct{ both, compare, revert *FieldDefaults }

// DiffComponent is what draws two versions of a value of the type t in mode
// (COMPARE, REVERT): the component given to its type, else to what it points
// to, else to its kind (a type of a string, as a string).
func (b *Builder) DiffComponent(t reflect.Type, mode FieldMode) FieldComponentFunc {
	if ft := b.diffType(t, mode, func(ft *FieldDefaultBuilder) bool { return ft.compFunc != nil }); ft != nil {
		return ft.compFunc
	}
	return ValueDiffComponentFunc
}

// DiffSame is when two values of the type t are the same (SameFunc); nil, by
// their JSON.
func (b *Builder) DiffSame(t reflect.Type) DiffSameFunc {
	if ft := b.diffType(t, COMPARE, func(ft *FieldDefaultBuilder) bool { return ft.sameFunc != nil }); ft != nil {
		return ft.sameFunc
	}
	return nil
}

func (b *Builder) diffType(t reflect.Type, mode FieldMode, has func(*FieldDefaultBuilder) bool) *FieldDefaultBuilder {
	defs := []*FieldDefaults{b.diffDefaults.compare, b.diffDefaults.both}
	if mode.Has(REVERT) {
		defs[0] = b.diffDefaults.revert
	}
	find := func(t reflect.Type) *FieldDefaultBuilder {
		for _, d := range defs {
			if ft := d.fieldTypeByType(t); ft != nil && has(ft) {
				return ft
			}
		}
		return nil
	}
	for t != nil {
		if ft := find(t); ft != nil {
			return ft
		}
		if t.Kind() != reflect.Pointer {
			break
		}
		t = t.Elem()
	}
	if t == nil {
		return nil
	}
	if k, ok := kindTypes[t.Kind()]; ok {
		return find(k)
	}
	return nil
}

// kindTypes are the types of the kinds.
var kindTypes = func() map[reflect.Kind]reflect.Type {
	out := map[reflect.Kind]reflect.Type{}
	for _, x := range []any{false, "", int(0), int8(0), int16(0), int32(0), int64(0), uint(0), uint8(0), uint16(0), uint32(0), uint64(0), float32(0), float64(0)} {
		t := reflect.TypeOf(x)
		out[t.Kind()] = t
	}
	return out
}()

// SameFunc says when two values of the type are the same (FieldDefaults(DIFF)).
func (b *FieldDefaultBuilder) SameFunc(f DiffSameFunc) *FieldDefaultBuilder {
	b.sameFunc = f
	return b
}
