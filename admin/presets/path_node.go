package presets

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// PathKind is what a node of a record holds.
type PathKind uint8

const (
	// PathValue: one value, by its field
	PathValue PathKind = iota
	// PathStruct: a record, by its form
	PathStruct
	// PathChoice: one of some records, by the one chosen
	PathChoice
	// PathList: a list; its items are opened by their index ("[2]")
	PathList
)

// PathNode is what is at a path of a record ("Options.Look.Color",
// "Links[2].URL"), that draws itself: a value, by its field; what holds others,
// by its form — read (Detail) or written (Editor). What it says is what the
// form of the record says, in the language of the request.
//
// A path goes from a record to its fields and into each by what it is: a nested
// struct or slice, or what the field says (FieldBuilder.PathOpener: a field with
// a form of its own, a schemaform's).
type PathNode struct {
	Kind PathKind
	// Name is its name in what it is in ("Color", "[2]"); Path, from the record
	Name, Path string
	Label      string
	// Value is its value; nil, none
	Value any
	// Type is its Go type; nil, it is not one of a struct
	Type reflect.Type
	// Absent: what it is in has no value
	Absent bool
	// ReadOnly: it is not to be written
	ReadOnly bool
	// Detail draws it as it is read; nil when nothing does
	Detail func() h.HTMLComponent
	// Editor draws what writes it, bound to a JavaScript expression ("field.value")
	// — or, FormKeys, by its own keys of the form, read by the setter of its
	// field —; nil, nothing does
	Editor   func(bind string) h.HTMLComponent
	FormKeys bool
	// Read is what Editor says, as JSON gives it, as it is kept (nil, none); the
	// error says what is wrong with it. nil: as it is
	Read func(value any) (any, error)
	// Shown is its value as its form shows it: what the record does not say, the
	// default; a nil func, Value
	Shown func() any
	// Diff is what draws two versions of it in a mode (COMPARE, REVERT) when
	// something other than its type says it; nil, its type's
	Diff func(mode FieldMode) FieldComponentFunc
	// Same says two values of it are the same, their JSON different; nil, by its
	// Go type (Builder.DiffSame)
	Same DiffSameFunc
	// Names are the names of what is in it, in order; Open opens one of them, or
	// an item ("[2]"); nil, there is no such one
	Names func() []string
	Open  func(name string) *PathNode
	// Field is its field, as the form has it; nil, a value inside one
	Field *FieldContext
	// Parent is the node it is in; nil, the record
	Parent *PathNode
}

// PathOpener gives the node of the value of a field, for a path to go on inside
// it: its Open, its Names, how it is drawn alone. nil, the field's own.
type PathOpener func(field *FieldContext, ctx *web.EventContext) *PathNode

// PathOpener sets how a path goes on inside the field.
func (b *FieldBuilder) PathOpener(f PathOpener) *FieldBuilder {
	b.open = f
	return b
}

// GetPathOpener is the PathOpener of the field; nil, none.
func (b *FieldBuilder) GetPathOpener() PathOpener { return b.open }

// PathSegments are the names of a path, each index one of its own: "a.b[2].c"
// is a, b, [2], c.
func PathSegments(path string) (out []string) {
	for _, seg := range strings.Split(path, ".") {
		for seg != "" {
			i := strings.IndexByte(seg, '[')
			if i < 0 {
				out = append(out, seg)
				break
			}
			if i > 0 {
				out = append(out, seg[:i])
			}
			j := strings.IndexByte(seg, ']')
			if j < i {
				return append(out, seg[i:])
			}
			out, seg = append(out, seg[i:j+1]), seg[j+1:]
		}
	}
	return
}

// PathIndex is the index of the segment of an item ("[2]").
func PathIndex(seg string) (int, bool) {
	if len(seg) < 3 || seg[0] != '[' || seg[len(seg)-1] != ']' {
		return 0, false
	}
	i, err := strconv.Atoi(seg[1 : len(seg)-1])
	return i, err == nil && i >= 0
}

// At is the node at path in n ("", n itself); nil, there is none.
func (n *PathNode) At(path string) *PathNode {
	for _, seg := range PathSegments(path) {
		if n = n.child(seg); n == nil {
			return nil
		}
	}
	return n
}

func (n *PathNode) child(name string) *PathNode {
	if n == nil || n.Open == nil {
		return nil
	}
	c := n.Open(name)
	if c == nil {
		return nil
	}
	c.Name, c.Parent = name, n
	c.Path = n.Path + name
	if n.Path != "" && name[0] != '[' {
		c.Path = n.Path + "." + name
	}
	return c
}

// Children are the nodes in n, in order.
func (n *PathNode) Children() (out []*PathNode) {
	if n == nil || n.Names == nil {
		return nil
	}
	for _, name := range n.Names() {
		if c := n.child(name); c != nil {
			out = append(out, c)
		}
	}
	return
}

// Labels are the labels of the path, from the top.
func (n *PathNode) Labels() (out []string) {
	for ; n != nil && n.Name != ""; n = n.Parent {
		l := n.Label
		if l == "" {
			l = n.Name
		}
		out = append([]string{l}, out...)
	}
	return
}

// PathNode is the node of the record obj, whose fields are b's: drawn in mode
// (DETAIL, or EDIT), the permissions of the record asked at each step. setup
// changes how a field, not what is inside it, is drawn (HiddenLabel, HiddenHint).
func (b *FieldsBuilder) PathNode(opts *ToComponentOptions, info *ModelInfo, obj any, mode FieldModeStack, ctx *web.EventContext, setup ...FieldContextSetup) *PathNode {
	p := &pathWalk{opts: opts, mode: mode, ctx: ctx, setup: setup}
	return p.record(b, info, obj, nil, false)
}

type pathWalk struct {
	opts  *ToComponentOptions
	mode  FieldModeStack
	ctx   *web.EventContext
	setup []FieldContextSetup
}

// record is the node of a record: its fields.
func (p *pathWalk) record(fb *FieldsBuilder, info *ModelInfo, obj any, parent *FieldContext, absent bool) *PathNode {
	n := &PathNode{Kind: PathStruct, Value: obj, Type: reflect.TypeOf(obj), Absent: absent}
	if fb == nil {
		return n
	}
	n.Open = func(name string) *PathNode { return p.field(fb, info, obj, parent, name, absent) }
	n.Names = func() (out []string) {
		for _, f := range fb.fields {
			out = append(out, f.name)
		}
		return
	}
	draw := func() h.HTMLComponent {
		return fb.toComponentWithModifiedIndexes(p.opts, info, obj, p.mode, parent, p.ctx)
	}
	if !absent {
		n.Detail = draw
		if p.mode.IsWrite() {
			n.Editor, n.FormKeys = func(string) h.HTMLComponent { return draw() }, true
		}
	}
	return n
}

// field is the node of the field name of obj.
func (p *pathWalk) field(fb *FieldsBuilder, info *ModelInfo, obj any, parent *FieldContext, name string, absent bool) *PathNode {
	f := fb.GetField(name)
	if f == nil {
		return nil
	}
	for _, hidden := range fb.hiddenFields {
		if hidden == name {
			return nil
		}
	}
	fctx := f.NewContext(info, p.ctx, parent, obj)
	fctx.Mode, fctx.ToComponentOptions = p.mode, p.opts
	readOnly := false
	if !p.opts.SkipsPermVerify() && info != nil {
		root, record, fqn := info.Root(), fctx.Root().Obj, fctx.Path.NoIndex().Fqn()
		if !fb.CanReadField(p.ctx.R, root, record, fqn) {
			return nil
		}
		readOnly = p.mode.IsWrite() && !fb.CanWriteField(p.ctx.R, root, record, fqn)
	}
	n := &PathNode{Label: fctx.Label, Type: f.rt, Absent: absent, ReadOnly: readOnly, Field: fctx}
	if info != nil && info.mb != nil {
		n.Diff = func(mode FieldMode) FieldComponentFunc { return info.mb.Diffing().component(name, mode) }
	}
	if !absent && (f.structField != nil || f.valueFunc != nil || f.nested != nil) {
		n.Value = fctx.Value()
	}
	draw := func() h.HTMLComponent {
		// it alone: not what the builder draws before its fields (a notice of the
		// record), nor the hidden ones
		one := fb.Only(name)
		one.beginComponentFuncs, one.hiddenFields = nil, nil
		one.FieldToComponentSetup = append(append(FieldContextSetups{}, one.FieldToComponentSetup...), p.setup...)
		return one.toComponentWithModifiedIndexes(p.opts, info, obj, p.mode, parent, p.ctx)
	}
	if !absent && (f.compFunc != nil || f.nested != nil) {
		n.Detail = draw
		if p.mode.IsWrite() && !readOnly {
			n.Editor, n.FormKeys = func(string) h.HTMLComponent { return draw() }, true
		}
	}
	if f.open != nil && !absent {
		if in := f.open(fctx, p.ctx); in != nil {
			in.Label, in.Type, in.Absent, in.Field = n.Label, n.Type, absent, fctx
			if in.Detail == nil {
				in.Detail = n.Detail
			}
			if in.Editor == nil {
				in.Editor, in.FormKeys = n.Editor, n.FormKeys
			}
			in.ReadOnly = in.ReadOnly || readOnly
			given, own := n.Diff, in.Diff
			in.Diff = func(mode FieldMode) FieldComponentFunc {
				if given != nil {
					if c := given(mode); c != nil {
						return c
					}
				}
				if own != nil {
					return own(mode)
				}
				return nil
			}
			return in
		}
	}
	switch nested := f.nested.(type) {
	case *NestedStructBuilder:
		value, none := n.Value, absent || isNilValue(n.Value)
		if none {
			value = nested.mb.NewModel()
		}
		in := p.record(nested.fb, nested.mb.Info().ChildOf(info, obj), value, fctx, none)
		n.Kind, n.Open, n.Names = PathStruct, in.Open, in.Names
	case *NestedSliceBuilder:
		n.Kind = PathList
		list := reflect.ValueOf(n.Value)
		size := 0
		if list.IsValid() && list.Kind() == reflect.Slice {
			size = list.Len()
		}
		n.Names = func() (out []string) {
			for i := range size {
				out = append(out, fmt.Sprintf("[%d]", i))
			}
			return
		}
		n.Open = func(seg string) *PathNode {
			i, ok := PathIndex(seg)
			if !ok || i >= size || isNilValue(list.Index(i).Interface()) {
				return nil
			}
			at := *fctx
			at.FormKey = fmt.Sprintf("%s[%d]", at.FormKey, i)
			at.Path = append(append(FieldPath{}, at.Path...), FieldPathIndex(i))
			itemInfo := nested.mb.Info().ChildOf(info, obj).ItemOf(n.Value, i)
			in := p.record(nested.fb, itemInfo, list.Index(i).Interface(), &at, false)
			in.Label = fmt.Sprintf("#%d", i+1)
			return in
		}
	}
	return n
}

func isNilValue(value any) bool {
	rv := reflect.ValueOf(value)
	return !rv.IsValid() || rv.Kind() == reflect.Pointer && rv.IsNil()
}
