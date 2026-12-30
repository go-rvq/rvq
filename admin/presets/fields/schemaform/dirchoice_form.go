//go:build !formscore

package schemaform

import (
	"fmt"
	"strings"

	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// dirChoiceForm draws a dirChoice of its own fields (HasDirFields): a select
// of the directories, each by its label with its path under it, and under
// it the form of the fields of the one chosen. Choosing another starts its
// fields empty — as its form is —, choosing the one there keeps them, and
// clearing it (an optional field) leaves nothing.
func (b *Builder) dirChoiceForm(c *Context) h.HTMLComponent {
	opts, err := b.DirChoices(c.Field)
	if err != nil {
		return errorComponent(fmt.Sprintf(c.Messages().ItemsUnavailable, c.Field.Name, err))
	}
	if len(opts) == 0 {
		return errorComponent(fmt.Sprintf(c.Messages().NoItems, c.Field.Name))
	}
	chosen := fmt.Sprintf("(%s || {}).%s", c.Value, DirValuePath)
	fieldsValue := fmt.Sprintf("%s.%s", c.Value, DirValueFields)
	fieldsPath := join(c.Path, DirValueFields)

	items := make([]map[string]string, len(opts))
	// the fields of each a record begins with, its class's defaults: a JS
	// object by path
	var empties []string
	forms := make([]h.HTMLComponent, 0, len(opts))
	for i, o := range opts {
		items[i] = map[string]string{"value": o.Path, "title": o.Label, "subtitle": o.Path}
		if o.Fields == nil {
			continue
		}
		empties = append(empties, fmt.Sprintf("%s: %s", h.JSONString(o.Path), emptyItemJS(o.Fields)))
		fc := &Context{
			Field: &Field{Name: DirValueFields, Type: FormType, Schema: o.Fields},
			Value: fieldsValue,
			Path:  fieldsPath,
			Form:  c.Form,
			Event: c.Event, Portal: c.Portal, dyn: c.dyn,
			Builder: b,
			errVar:  c.errVar,
		}
		if c.Key != "" {
			fc.Key = c.Key + fmt.Sprintf(" + %q", "."+DirValueFields)
		}
		forms = append(forms, h.Div(b.record(o.Fields, fc, fc.Value, fc.Path)).
			Class(nestedRecordClass).
			Attr("v-if", fmt.Sprintf("%s === %q && %s", chosen, o.Path, fieldsValue)))
	}

	sel := v.VSelect().
		Label(c.Label()).
		Variant(v.FieldVariantUnderlined).
		Items(items).
		ItemTitle("title").
		ItemValue("value").
		Attr(":item-props", "true").
		Hint(c.Hint()).
		PersistentHint(c.Hint() != "").
		Clearable(!c.Field.Required()).
		Attr(":model-value", chosen).
		Attr("@update:model-value", fmt.Sprintf(
			"(v) => { const o = %[1]s || {}; %[1]s = v ? {%[2]q: v, %[3]q: o.%[2]s === v && o.%[3]s || (%[4]s)[v] || {}} : null }",
			c.Value, DirValuePath, DirValueFields, "{"+strings.Join(empties, ", ")+"}"))

	return h.Div(append([]h.HTMLComponent{sel}, forms...)...).Class("mb-3")
}

// showDirChoice shows the value of a dirChoice: the label of the directory
// chosen (its path when it is not offered any more) and, of one of its own
// fields, what they hold — set in, as a record inside the record is.
func (b *Builder) showDirChoice(c *Context) h.HTMLComponent {
	dir, data := DirValue(c.Data)
	if dir == "" {
		return emptyDisplay(c)
	}
	label := dir
	var o *DirOption
	if opts, err := b.DirChoices(c.Field); err == nil {
		for i := range opts {
			if opts[i].Path == dir {
				o, label = &opts[i], opts[i].Label
			}
		}
	}
	if c.Compact || o == nil || o.Fields == nil {
		return safeText(label)
	}
	fc := b.fieldContext(c, &Field{Name: DirValueFields, Type: FormType, Schema: o.Fields}, data)
	return h.Div(
		h.Div(safeText(label)).Class("text-body-2 mb-2"),
		h.Div(b.showRecord(o.Fields, fc, data)).Class(nestedRecordClass),
	)
}
