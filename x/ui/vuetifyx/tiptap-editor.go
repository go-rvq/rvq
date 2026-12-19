package vuetifyx

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

type VXTipTapEditorBuilder struct {
	v.VTagBuilder[*VXTipTapEditorBuilder]
}

func VXTipTapEditor(children ...h.HTMLComponent) *VXTipTapEditorBuilder {
	return v.VTag(&VXTipTapEditorBuilder{}, "vx-tiptap-editor", children...)
}

func (b *VXTipTapEditorBuilder) Label(v string) *VXTipTapEditorBuilder {
	return b.Attr("label", v)
}

// HelpHref is the address of the guide of the editor: a ? beside its label
// (none: no ?).
func (b *VXTipTapEditorBuilder) HelpHref(v string) *VXTipTapEditorBuilder {
	return b.Attr("help-href", v)
}

// SheetsHelpHref is the address of the guide of the Sheets (the tables of
// formulas of the table builder): its help in the menu of a Sheet (none:
// no help there).
func (b *VXTipTapEditorBuilder) SheetsHelpHref(v string) *VXTipTapEditorBuilder {
	return b.Attr("sheets-help-href", v)
}

// FormulasHelpHref is the address of the guide of the formulas (LaTeX): the
// Guide of the formula panel and the help of its palette (none: KaTeX's).
func (b *VXTipTapEditorBuilder) FormulasHelpHref(v string) *VXTipTapEditorBuilder {
	return b.Attr("formulas-help-href", v)
}

// HelpDoc is where the guide of the editor is asked as data (rvq userdocs
// DocHandler): the ? opens it in a dialog (none: the ? links HelpHref).
func (b *VXTipTapEditorBuilder) HelpDoc(v string) *VXTipTapEditorBuilder {
	return b.Attr("help-doc", v)
}

func (b *VXTipTapEditorBuilder) Hint(v string) *VXTipTapEditorBuilder {
	return b.Attr("hint", v)
}

func (b *VXTipTapEditorBuilder) Error(v bool) *VXTipTapEditorBuilder {
	return b.Attr("error", v)
}

func (b *VXTipTapEditorBuilder) Lang(v string) *VXTipTapEditorBuilder {
	return b.Attr("lang", v)
}

func (b *VXTipTapEditorBuilder) Output(v string) *VXTipTapEditorBuilder {
	return b.Attr("output", v)
}

func (b *VXTipTapEditorBuilder) Dense(v bool) *VXTipTapEditorBuilder {
	return b.Attr("dense", v)
}

func (b *VXTipTapEditorBuilder) HideToolbar(v bool) *VXTipTapEditorBuilder {
	return b.Attr("hide-toolbar", v)
}

func (b *VXTipTapEditorBuilder) DisableToolbar(v bool) *VXTipTapEditorBuilder {
	return b.Attr("disable-toolbar", v)
}

func (b *VXTipTapEditorBuilder) Readonly(v bool) *VXTipTapEditorBuilder {
	return b.Attr("readonly", v)
}

func (b *VXTipTapEditorBuilder) ReadonlyClass(v string) *VXTipTapEditorBuilder {
	return b.Attr("readonly-class", v)
}

func (b *VXTipTapEditorBuilder) ErrorMessages(v []string) *VXTipTapEditorBuilder {
	return b.Attr(":error-messages", v)
}

func (b *VXTipTapEditorBuilder) Headings(v []int) *VXTipTapEditorBuilder {
	return b.Attr("headings", v)
}

func (b *VXTipTapEditorBuilder) MaxWidth(v int) *VXTipTapEditorBuilder {
	return b.Attr("max-width", v)
}

func (b *VXTipTapEditorBuilder) MaxHeight(v int) *VXTipTapEditorBuilder {
	return b.Attr("max-height", v)
}

// Fill makes the editor take the height of its area (a form that fills it:
// presets EditingBuilder.Fill, FieldBuilder.Fill — go-rvq/rvq#41): no max
// height, the scroll in the text.
func (b *VXTipTapEditorBuilder) Fill(v bool) *VXTipTapEditorBuilder {
	return b.Attr(":fill", fmt.Sprint(v))
}

// PanelsFloatWide says its panels (the structure, the annotations) float
// over the text in a wide area too (the default); false, beside it — in a
// narrow area they are folded, floating when opened, always.
func (b *VXTipTapEditorBuilder) PanelsFloatWide(v bool) *VXTipTapEditorBuilder {
	return b.Attr(":panels-float-wide", fmt.Sprint(v))
}

func (b *VXTipTapEditorBuilder) Translator(v any) *VXTipTapEditorBuilder {
	return b.Attr("translator", v)
}

// Plugins are the plugins of the editor, by name — rvq's: "footnotes" (the
// footnotes builder of mdkit), "tables" (its table builder, a sheet),
// "cards" (its link cards: a page of the site, a record of the admin),
// "math" (formulas: LaTeX, KaTeX), "diagrams" (Mermaid), "details" (sections
// that fold); an
// application's (window.vxRegisterTiptapPlugin) —.
func (b *VXTipTapEditorBuilder) Plugins(names ...string) *VXTipTapEditorBuilder {
	return b.Attr(":plugins", names)
}

// Citation is a reference a text may cite (the plugin citations): its key,
// its title (what the dialog shows).
type Citation struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

// Citations are the references the text may cite, the choices of the
// dialog of the plugin citations (Pandoc's [@key, locator]); the HTML kept a
// span[data-type=citation] each, its data-key, data-locator, data-prefix and
// data-suffix.
func (b *VXTipTapEditorBuilder) Citations(items ...Citation) *VXTipTapEditorBuilder {
	if items == nil {
		items = []Citation{}
	}
	return b.Attr(":citations", items)
}

func (b *VXTipTapEditorBuilder) Template(v bool) *VXTipTapEditorBuilder {
	return b.Attr("template", v)
}

func (b *VXTipTapEditorBuilder) PreviewSlot(comp h.HTMLComponent) *VXTipTapEditorBuilder {
	return b.AppendChild(web.Slot(comp).Name("preview").Scope("{editor}"))
}

func (b *VXTipTapEditorBuilder) HelpSlot(comp h.HTMLComponent) *VXTipTapEditorBuilder {
	return b.AppendChild(web.Slot(comp).Name("help").Scope("{editor}"))
}
