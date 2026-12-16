package basics

import (
	. "github.com/go-rvq/docgo"
	"github.com/go-rvq/docgo/ch"
	"github.com/go-rvq/rvq/admin/docs/docsrc/examples/examples_vuetifyx"
	"github.com/go-rvq/rvq/admin/docs/docsrc/generated"
	"github.com/go-rvq/rvq/admin/docs/docsrc/utils"
)

var AdvancedSelect = Doc(
	Markdown(`
VXAdvancedSelect (vx-advanced-select) chooses one or several records — or
options — and shows the ones chosen. Its value is their values (ItemValue):
one, or a list of them (Many). Bound to a field of the form as any input:
Attr(web.VField(field, value)...).

**Its options**

- Items: the options given (a list of objects); ItemValue and ItemText, the
  keys of their value and their text (ItemImage, an avatar). Or searched:
  ItemsSearcher (an event answering the records of a keyword — of a page, in
  the dialog), SearchItemsFunc.

**Its modes**

- default: an autocomplete adds one; the chosen in a list (Chips, as chips).
- Many: several; Orderable, the chips put in order by dragging them.
- Dialog: the choice in a dialog — the search, the list, the pages —
  (DialogTexts: its title and the texts of its buttons); OpenSelectionFunc,
  another dialog of choice (the listing of a model: helper.RecordSelect).
- ChipGroup: every option a chip of a group, the choice the ones marked (the
  one marked filled); Many, several; Mandatory, one marked always. No search,
  no dialog: the options given.
- Readonly: the chosen alone; ItemHref, the address of the page of one (its
  open beside it), ItemTexts the tooltips of its open and its removal.

In a form of the presets, a field of a choice (RegisterSelectType) is drawn
as a group of chips by FieldBuilder.AsChipGroup, and a field of a record of
another model by helper.ModelSelectorBuilder (its dialog of the listing).
	`),
	ch.Code(generated.VuetifyxAdvancedSelect).Language("go"),
	utils.DemoWithSnippetLocation("Vuetifyx AdvancedSelect", examples_vuetifyx.VuetifyxAdvancedSelectPath, generated.VuetifyxAdvancedSelectLocation),
).Title("Advanced Select").
	Slug("vuetify-components/advanced-select")
