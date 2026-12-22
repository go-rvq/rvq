//go:build !formscore

package schemaform

import (
	"fmt"
	"sort"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// The picker of a dirChoice (`picker="grid"`): the choice shown drawn in
// its own style (DirChoiceStyle: a family of fonts, in its font), a button
// that opens a dialog of every option as a card — the sample text (the
// field's `sample`, changed there by the user: for every picker of the
// page), drawn in the option's style at a size chosen —, searched by name,
// filtered by its hint (where it is from); a card clicked, chosen. An
// optional field has a card of nothing (it inherits) and a ✕.

// MetaPicker is the meta of a dirChoice drawn as a picker ("grid").
const MetaPicker = "picker"

// The vars of the page every picker shares: the sample text, its size (in
// px; PickerSizeDefault when unset). Another view of samples of the page
// (an application's list of fonts) shares them too.
const (
	PickerSampleVar   = "vars.sfPickerSample"
	PickerSizeVar     = "vars.sfPickerSize"
	PickerSizeDefault = 28
)

// isPicker says the field is drawn as a picker.
func isPicker(f *Field) bool {
	p, _ := f.Meta[MetaPicker].(string)
	return f.DirChoice != nil && p == "grid"
}

// picker draws the dirChoice of c as a picker of its items (their CSS in
// css).
func picker(c *Context, items []EnumItem, css string, readOnly bool) h.HTMLComponent {
	m := c.Messages()
	type opt struct {
		Value any    `json:"value"`
		Title string `json:"title"`
		Hint  string `json:"hint,omitempty"`
		Style string `json:"style,omitempty"`
	}
	opts := make([]opt, len(items))
	titles, styles := map[string]string{}, map[string]string{}
	hintSet := map[string]bool{}
	for i, it := range items {
		opts[i] = opt{Value: itemValue(c.Field, it.Name), Title: it.Label, Hint: it.Hint, Style: it.Style}
		if opts[i].Title == "" {
			opts[i].Title = it.Name
		}
		titles[it.Name], styles[it.Name] = opts[i].Title, it.Style
		if it.Hint != "" {
			hintSet[it.Hint] = true
		}
	}
	var hints []string
	for k := range hintSet {
		hints = append(hints, k)
	}
	sort.Strings(hints)
	sample, _ := c.Field.Meta[MetaDirSample].(string)
	if sample == "" {
		sample = "Aa Bb Cc 123"
	}
	sampleJS := fmt.Sprintf("(%s ?? %s)", PickerSampleVar, h.JSONString(sample))
	sizeJS := fmt.Sprintf("(%s ?? %d)", PickerSizeVar, PickerSizeDefault)
	// the value chosen: its path (a {path, fields} too)
	chosen := fmt.Sprintf("(typeof %[1]s === 'string' ? %[1]s : (%[1]s && %[1]s.path))", c.Value)

	var out h.HTMLComponents
	if css != "" {
		out = append(out, styleTag(css))
	}

	// the field: its label, the choice in its style, its buttons
	choice := h.Div(
		h.Div(safeText(c.Label())).Class("text-caption text-medium-emphasis"),
		h.Div(
			h.Div().Class("flex-grow-1 text-truncate text-h6").
				Attr(":style", fmt.Sprintf("(%s)[%s] || {}", h.JSONString(styles), chosen)).
				Attr("v-text", fmt.Sprintf("(%s)[%s] || %s", h.JSONString(titles), chosen, h.JSONString(m.PickerNothing))),
			h.If(!readOnly, v.VBtn(m.PickerChoose).Size(v.SizeSmall).Variant(v.VariantTonal).Class("text-none ms-2").
				PrependIcon("mdi-format-font").Attr("@click", "locals.open = true").Attr("data-schemaform-picker-open", c.Path)),
			h.If(!readOnly && !c.Field.Required(), v.VBtn("").Icon("mdi-close").Size(v.SizeSmall).Variant(v.VariantText).
				Attr(":disabled", fmt.Sprintf("!%s", chosen)).Attr("@click", c.Value+" = null").
				Attr("data-schemaform-picker-clear", c.Path)),
		).Class("d-flex align-center"),
		h.If(c.Hint() != "", h.Div(safeText(c.Hint())).Class("text-caption text-medium-emphasis")),
	).Class("mb-4").Attr("data-schemaform-picker", c.Path)
	out = append(out, choice)
	if readOnly {
		return h.Div(out...)
	}

	// the dialog
	shown := fmt.Sprintf("(%s).filter(it => (!locals.q || it.title.toLowerCase().includes(locals.q.toLowerCase())) && (!locals.hint || it.hint === locals.hint))",
		h.JSONString(opts))
	pick := func(value string) string {
		return fmt.Sprintf("%s = %s; locals.open = false", c.Value, value)
	}
	// card is an option: selected its expression of being the one chosen,
	// click what choosing it does, the attribute that names it (attr: value)
	card := func(body h.HTMLComponent, selected, click, attr, value string) h.HTMLComponent {
		return v.VCard(body).Variant(v.VariantFlat).Class("pa-3 border rounded-lg").Attr("role", "button").Attr("tabindex", "0").
			Attr(":class", fmt.Sprintf("{'border-primary border-opacity-100': %s}", selected)).
			Attr("@click", click).Attr("@keydown.enter", click).Attr(attr, value)
	}
	chips := []h.HTMLComponent{v.VChip(h.Text(m.PickerAll)).Value("").Size(v.SizeSmall).Filter(true)}
	for _, hn := range hints {
		chips = append(chips, v.VChip(safeText(hn)).Value(hn).Size(v.SizeSmall).Filter(true))
	}
	grid := h.Div(
		h.If(!c.Field.Required(), card(
			h.Div(h.Text(m.PickerEmpty)).Class("text-body-2 text-medium-emphasis"),
			"!"+chosen, pick("null"), "data-schemaform-picker-item", "")),
		h.Tag("template").Attr("v-for", "it in "+shown).Attr(":key", "it.value").Children(
			card(h.HTMLComponents{
				h.Div(
					h.Span("").Class("text-body-2 font-weight-medium").Attr("v-text", "it.title"),
					h.Span("").Class("text-caption text-medium-emphasis ms-2").Attr("v-text", "it.hint"),
				),
				h.Div().Class("mt-1").Style("overflow-wrap: anywhere; line-height: 1.25").
					Attr(":style", fmt.Sprintf("[it.style, {fontSize: %s + 'px'}]", sizeJS)).Attr("v-text", sampleJS),
			}, chosen+" === it.value", pick("it.value"), ":data-schemaform-picker-item", "it.value"),
		),
	).Class("d-grid ga-3").Style("display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 12px")
	dialog := v.VDialog(
		v.VCard(
			v.VCardTitle(
				safeText(c.Label()),
				v.VSpacer(),
				v.VBtn("").Icon("mdi-close").Variant(v.VariantText).Size(v.SizeSmall).Attr("@click", "locals.open = false"),
			).Class("d-flex align-center"),
			v.VCardText(
				h.Div(
					v.VTextField().Label(m.PickerSample).Variant(v.FieldVariantUnderlined).Density(v.DensityCompact).HideDetails(true).
						Attr(":model-value", sampleJS).Attr("@update:model-value", "(x) => "+PickerSampleVar+" = x").
						Class("flex-grow-1").Attr("data-schemaform-picker-sample", c.Path),
					v.VSlider().Label(m.PickerSize).Min(12).Max(72).Step(1).HideDetails(true).Density(v.DensityCompact).
						Attr(":model-value", sizeJS).Attr("@update:model-value", "(x) => "+PickerSizeVar+" = x").
						Style("min-width: 200px; max-width: 280px"),
				).Class("d-flex flex-wrap align-center ga-4"),
				h.Div(
					v.VTextField().Label(m.PickerSearch).Variant(v.FieldVariantUnderlined).Density(v.DensityCompact).HideDetails(true).
						PrependInnerIcon("mdi-magnify").Clearable(true).Attr("v-model", "locals.q").Style("max-width: 280px"),
					h.If(len(hints) > 1, v.VChipGroup(chips...).Attr("v-model", "locals.hint").Mandatory(false)),
				).Class("d-flex flex-wrap align-center ga-4 mb-4"),
				grid,
			).Style("max-height: 70vh; overflow-y: auto"),
		),
	).Attr("v-model", "locals.open").MaxWidth("1100").Scrollable(true).Attr("data-schemaform-picker-dialog", c.Path)
	out = append(out, dialog)
	return web.Scope(out...).LocalsInit("{ open: false, q: '', hint: '' }")
}

// styleTag is a <style> of css Vue draws (one in a template it drops), its
// text bound as a string — data, never compiled: no `{{ … }}` of a font's
// name (of who sent its file) runs.
func styleTag(css string) h.HTMLComponent {
	return h.Tag("component").Attr("is", "style").Attr("v-text", h.JSONString(css))
}
