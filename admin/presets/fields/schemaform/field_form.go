//go:build !formscore

package schemaform

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// FieldForm draws the fields of value one at a time, by their paths (as
// FieldDisplay; "", all of them), each as the form writes it — its picker, its select —, with
// no label nor hint: bound to bind, a JavaScript expression of a key of an object
// ("field.value"), whose value is the one kept. draw is nil of a path of no
// field, and of one whose input does not hold the value as it is kept (a file,
// a fixed point, one computed): it is written as text. portal is where what
// they open goes, to be drawn once beside them.
func (b *Builder) FieldForm(ctx *web.EventContext, schema *Schema, value any) (draw func(path, bind string) h.HTMLComponent, portal h.HTMLComponent) {
	if schema == nil {
		return func(string, string) h.HTMLComponent { return nil }, nil
	}
	schema = schema.In(languageOfEvent(ctx))
	root := &Context{
		Field:   &Field{Type: FormType, Schema: schema},
		Data:    value,
		Form:    &presets.FieldContext{Mode: presets.FieldModeStack{presets.EDIT}, EventContext: ctx},
		Event:   ctx,
		Builder: b,
		Portal:  NewPortalName(),
		dyn:     b.dynOptions(ctx, schema, value),
	}
	draw = func(path, bind string) h.HTMLComponent {
		c, s := root, schema
		if path == "" {
			// all of it: its form
			all := *root
			all.Value, all.noLabel, all.alone = bind, true, false
			input, ok := b.fieldFunc(&all)
			if !ok {
				return nil
			}
			return input(&all)
		}
		names := strings.Split(path, ".")
		for i, name := range names {
			f := fieldNamed(s.Fields, name)
			if f == nil {
				return nil
			}
			c = c.sub(f, c.Value, c.Path)
			if i < len(names)-1 {
				if f.Schema == nil || f.Schema.Slice {
					return nil
				}
				s = f.Schema
				continue
			}
			if f.ReadOnly || fixedPlaces(f) > 0 || f.Type == "file" || f.Type == "image" {
				return nil
			}
			c.Value, c.noLabel, c.alone = bind, true, true
			input, ok := b.fieldFunc(c)
			if !ok {
				return nil
			}
			return withReset(c, withHelp(c, input(c)))
		}
		return nil
	}
	return draw, web.Portal().Name(root.Portal)
}

// FieldValue is what the input of the field at path (FieldForm) says, value —
// as JSON gives it: a text, a number, a list… —, as the form of the schema
// reads it: of the type of the field, checked as it is on save (DecodeForm).
// Nil, none; else its JSON. The error says what is wrong with it.
func (b *Builder) FieldValue(ctx *web.EventContext, schema *Schema, path string, value any) (any, error) {
	return b.fieldValue(ctx, schema, path, value, nil)
}

// fieldValue is FieldValue, the values of a field of options of a function
// those of options, by path: the record it is of is not in what is read.
func (b *Builder) fieldValue(ctx *web.EventContext, schema *Schema, path string, value any, options map[string][]EnumItem) (any, error) {
	names := strings.Split(path, ".")
	// the schema of the fields of the path alone
	var only func(s *Schema, names []string) *Schema
	only = func(s *Schema, names []string) *Schema {
		f := fieldNamed(s.Fields, names[0])
		if f == nil || (len(names) > 1 && (f.Schema == nil || f.Schema.Slice)) {
			return nil
		}
		c := *s
		if len(names) > 1 {
			fc := *f
			if fc.Schema = only(f.Schema, names[1:]); fc.Schema == nil {
				return nil
			}
			f = &fc
		}
		// (what is said of the whole record is not of this value)
		c.Fields, c.Validations = []*Field{f}, nil
		return &c
	}
	s, key := schema, "v"
	at := key
	if path == "" {
		names = nil
	} else {
		if s = only(schema, names); s == nil {
			return nil, fmt.Errorf("schemaform: no field %q", path)
		}
		at += "." + path
	}
	form := url.Values{}
	var post func(k string, v any)
	post = func(k string, v any) {
		switch v := v.(type) {
		case nil:
			form.Set(k, "")
		case map[string]any:
			for name, x := range v {
				post(k+"."+name, x)
			}
		case []any:
			for i, x := range v {
				post(fmt.Sprintf("%s[%d]", k, i), x)
			}
		case bool:
			form.Set(k, strconv.FormatBool(v))
		default:
			form.Set(k, Text(v))
		}
	}
	post(at, value)
	out, err := b.decodeForm(ctx, s, form, key, options)
	if err != nil {
		var fe *FieldErrors
		if errors.As(err, &fe) {
			var lines []string
			for _, k := range slices.Sorted(maps.Keys(fe.Fields)) {
				lines = append(lines, fe.Fields[k]...)
			}
			if len(lines) > 0 {
				return nil, errors.New(strings.Join(lines, " "))
			}
		}
		return nil, err
	}
	// (its records by their JSON: as they are kept)
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		var m map[string]json.RawMessage
		if err = json.Unmarshal(raw, &m); err != nil {
			return nil, err
		}
		raw = m[name]
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	return json.RawMessage(raw), nil
}

// FieldShown is the value of the field at path ("", all) of value as its form
// shows it: what it does not say, the default of its class (Filled); nil, none.
func FieldShown(schema *Schema, value any, path string) any {
	v := schema.Filled(value)
	if path == "" {
		return v
	}
	for _, name := range strings.Split(path, ".") {
		m, _ := v.(map[string]any)
		v = m[name]
	}
	return v
}
