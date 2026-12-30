//go:build !formscore

package schemaform

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// DynamicOptionsTimeout bounds what a page waits for the values of its fields
// of options of a function (`[options=(this, parents) => …]`) as it is drawn:
// past it, a value is shown as it is.
var DynamicOptionsTimeout = 3 * time.Second

// dynOptions are the values of the fields of options of a function by a value
// of the form: asked once, as the first of them is drawn.
type dynOptions struct {
	b      *Builder
	ctx    *web.EventContext
	schema *Schema
	data   any

	read   bool
	byPath map[string]*dynItems // by the path of the value: links[0].city
	merged map[string]*dynItems // by the field's: links.city
}

type dynItems struct {
	field *Field
	items []EnumItem
	err   error
}

// dynOptions is the reader of schema's; nil when it has none.
func (b *Builder) dynOptions(ctx *web.EventContext, schema *Schema, data any) *dynOptions {
	if schema == nil || !schema.dynamic() {
		return nil
	}
	return &dynOptions{b: b, ctx: ctx, schema: schema, data: data}
}

func (o *dynOptions) load() {
	if o.read {
		return
	}
	o.read = true
	o.byPath, o.merged = map[string]*dynItems{}, map[string]*dynItems{}
	parent := context.Background()
	if o.ctx != nil && o.ctx.R != nil {
		parent = o.ctx.R.Context()
	}
	timeout, cancel := context.WithTimeout(parent, DynamicOptionsTimeout)
	defer cancel()
	d := o.b.Decoder(o.schema)
	d.Ctx = timeout
	d.eachOptions(o.data, func(f *Field, path string, items []EnumItem, err error) {
		it := &dynItems{f, withLabels(items), err}
		o.byPath[path] = it
		p := SchemaPath(path)
		m := o.merged[p]
		if m == nil {
			c := *it
			o.merged[p] = &c
			return
		}
		m.items = append(append([]EnumItem{}, m.items...), it.items...)
		if m.err == nil {
			m.err = err
		}
	})
}

// of are the values of the field at path in the schema, of any item of a list
// it is in: what labels them.
func (o *dynOptions) of(path string) ([]EnumItem, error) {
	if o == nil {
		return nil, nil
	}
	o.load()
	return o.merged[path].get()
}

// at are the values of the field at the path of its value.
func (o *dynOptions) at(path string) ([]EnumItem, error) {
	if o == nil {
		return nil, nil
	}
	o.load()
	return o.byPath[path].get()
}

func (i *dynItems) get() ([]EnumItem, error) {
	if i == nil {
		return nil, nil
	}
	return i.items, i.err
}

// optionsAnswer is what the page has of a field's options.
type optionsAnswer struct {
	Items []map[string]any `json:"items"`
	Error string           `json:"error,omitempty"`
}

func (i *dynItems) answer(ctx *web.EventContext) optionsAnswer {
	a := optionsAnswer{Items: []map[string]any{}}
	if i == nil {
		return a
	}
	if i.err != nil {
		a.Error = fmt.Sprintf(messagesOf(ctx).ItemsUnavailable, i.field.Name, i.err)
		return a
	}
	for _, it := range i.items {
		m := map[string]any{"value": itemValue(i.field, it.Name), "title": it.Label}
		if it.Hint != "" {
			m["subtitle"] = it.Hint
		}
		a.Items = append(a.Items, m)
	}
	return a
}

// optionsVar is the variable of the page of the options of the form whose
// errors are in errVar, by the keys of the form.
func optionsVar(errVar string) string { return "sfOpt" + strings.TrimPrefix(errVar, "sfErr") }

// valueKey is the key of the value at path of the form of formKey.
func valueKey(formKey, path string) string {
	switch {
	case path == "" || formKey == "" || strings.HasPrefix(path, "["):
		return formKey + path
	}
	return formKey + "." + path
}

// setup is the script of the scope that gives the page the options by the
// values the form begins with.
func (o *dynOptions) setup(errVar, formKey string) string {
	if o == nil {
		return ""
	}
	o.load()
	out := map[string][]map[string]any{}
	for path, it := range o.byPath {
		out[valueKey(formKey, path)] = it.answer(o.ctx).Items
	}
	b, _ := json.Marshal(out)
	return fmt.Sprintf("; vars.%s = %s", optionsVar(errVar), b)
}

// answerOptions answers the page asking the options of a field of the form of
// formKey, by the values posted (presets.FieldAsk).
func (b *Builder) answerOptions(ctx *web.EventContext, schema *Schema, formKey string) bool {
	ask := presets.FieldAskOf(ctx)
	if ask == nil {
		return false
	}
	path, ok := strings.CutPrefix(ask.Key, formKey)
	if !ok || path == "" || formKey != "" && path[0] != '.' && path[0] != '[' {
		return false
	}
	o := b.dynOptions(ctx, schema, Nest(ctx.R.Form, formKey))
	if o == nil {
		return false
	}
	o.load()
	it := o.byPath[strings.TrimPrefix(path, ".")]
	if it == nil {
		return false
	}
	ask.Answer(it.answer(ctx))
	return true
}

// dynamicSelect is the select of a field of options of a function: the values
// by what the form began with, asked again as it opens — by what is answered by
// then. Drawn alone (FieldForm), those of the value it is given.
func dynamicSelect(c *Context) h.HTMLComponent {
	items, err := c.EnumItems()
	if c.errVar == "" || c.Key == "" {
		if err != nil {
			return errorComponent(fmt.Sprintf(c.Messages().ItemsUnavailable, c.Field.Name, err))
		}
		return enumSelect(c, (&dynItems{field: c.Field, items: items}).answer(c.Event).Items, true, false)
	}
	opts, errs := "vars."+optionsVar(c.errVar), "vars."+c.errVar
	sel := enumSelect(c, nil, true, false)
	sel.Attr(":items", fmt.Sprintf("(%s || {})[%s] || []", opts, c.Key))
	if c.Form == nil {
		return sel
	}
	if ask := c.Form.AskEvent("k"); ask != nil {
		sel.Attr("@update:menu", fmt.Sprintf("(open) => { if (!open) return; const k = %[1]s; "+
			"%[2]s.then(r => { const a = r && r.data; if (!a) return; %[3]s = {...%[3]s, [k]: a.items}; "+
			"if (a.error) %[4]s = {...%[4]s, [k]: [a.error]} }) }", c.Key, ask.Go(), opts, errs)).
			Attr("data-schemaform-options", strconv.FormatBool(true))
	}
	return sel
}

// plainValue is v as JSON holds it: a field kept as a struct of the
// application, its fields by their names.
func plainValue(v any) any {
	switch v.(type) {
	case nil, map[string]any, []any, Record:
		return v
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	_ = json.Unmarshal(raw, &out)
	return out
}
