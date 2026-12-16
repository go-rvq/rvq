package examples_vuetifyx

// @snippet_begin(VuetifyxAdvancedSelect)

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/docs/docsrc/examples"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// advancedSelectFruits are the options of the examples: each a value (ID)
// and its text.
var advancedSelectFruits = []map[string]string{
	{"ID": "apple", "Text": "Apple"},
	{"ID": "banana", "Text": "Banana"},
	{"ID": "cherry", "Text": "Cherry"},
	{"ID": "grape", "Text": "Grape"},
}

// VuetifyxAdvancedSelect shows the modes of vx-advanced-select, each bound to
// a field of the form (web.VField): the value chosen below them.
func VuetifyxAdvancedSelect(ctx *web.EventContext) (pr web.PageResponse, err error) {
	sel := func(label, field string, value any) *vx.VXAdvancedSelectBuilder {
		return vx.VXAdvancedSelect().Label(label).Items(advancedSelectFruits).
			ItemValue("ID").ItemText("Text").
			Attr(web.VField(field, value)...)
	}
	pr.Body = VContainer(web.Scope(
		h.H3("One, by an autocomplete (the default)"),
		sel("Fruit", "One", "banana"),

		h.H3("Several, as chips"),
		sel("Fruits", "Many", []string{"apple", "grape"}).Many(true).Chips(true),

		h.H3("Several, as chips put in order by dragging them"),
		sel("Fruits in order", "Ordered", []string{"cherry", "apple"}).Many(true).Chips(true).Orderable(true),

		h.H3("Chosen in a dialog: its search, its list, its pages"),
		sel("Fruit", "InDialog", "").Dialog(true).Chips(true).
			DialogTexts("Choose a fruit", "Choose", "Change", "Search", "No fruit", "Close"),

		h.H3("A group of chips: one, one marked always"),
		sel("Kind", "Kind", "cherry").ChipGroup(true).Mandatory(true),

		h.H3("A group of chips: several"),
		sel("Kinds", "Kinds", []string{"apple"}).ChipGroup(true).Many(true),

		h.H3("Read only"),
		sel("Fruit", "ReadOnly", "grape").Chips(true).Readonly(true),

		h.H3("The form"),
		h.Pre("{{ JSON.stringify(form, null, 2) }}").Class("bg-grey-lighten-4 pa-2"),
	).FormInit())
	return
}

var VuetifyxAdvancedSelectPB = web.Page(VuetifyxAdvancedSelect)

var VuetifyxAdvancedSelectPath = examples.URLPathByFunc(VuetifyxAdvancedSelect)

// @snippet_end
