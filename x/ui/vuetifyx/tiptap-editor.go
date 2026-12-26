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
// "data" (its Sheets and charts: the application's, go-rvq/rvq#38; the
// presets Builder's DataProvider),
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
// MediaStores are the stores of media of the text (admin/mediastore's
// Registry.Editor: each a tab of the image, its files kept as
// "store:<name>/<path>"); a list of them, as JSON.
func (b *VXTipTapEditorBuilder) MediaStores(stores any) *VXTipTapEditorBuilder {
	return b.Attr(":media-stores", stores)
}

// UploadStore is the store of media an image sent to the editor (dropped,
// pasted, chosen) goes to: one of its MediaStores; none, kept in the text.
func (b *VXTipTapEditorBuilder) UploadStore(name string) *VXTipTapEditorBuilder {
	return b.Attr("upload-store", name)
}

func (b *VXTipTapEditorBuilder) Citations(items ...Citation) *VXTipTapEditorBuilder {
	if items == nil {
		items = []Citation{}
	}
	return b.Attr(":citations", items)
}

// TipTapField is a field of the plugin fields (go-rvq/rvq#45): what the
// application replaces when it draws the text — its name (kept in the HTML,
// span[data-field]), its label (its chip in the editor), its hint (its
// tooltip, the menu's), its sample (the preview's value).
type TipTapField struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Hint   string `json:"hint,omitempty"`
	Sample string `json:"sample,omitempty"`
}

// TipTapFieldGroup is a group of fields of the menu Inserir campo.
type TipTapFieldGroup struct {
	Label  string        `json:"label"`
	Fields []TipTapField `json:"fields"`
}

// Fields are the fields the plugin fields offers (Plugins("fields")): rvq
// knows none — the list, what each means and its replacing are the
// application's.
func (b *VXTipTapEditorBuilder) Fields(groups ...TipTapFieldGroup) *VXTipTapEditorBuilder {
	if groups == nil {
		groups = []TipTapFieldGroup{}
	}
	for i := range groups {
		if groups[i].Fields == nil {
			groups[i].Fields = []TipTapField{}
		}
	}
	return b.Attr(":fields", groups)
}

// FieldsVar are the fields of the JS expression expr (a var of the page): a
// list that changes, the editor's with it.
func (b *VXTipTapEditorBuilder) FieldsVar(expr string) *VXTipTapEditorBuilder {
	return b.Attr(":fields", expr)
}

// Toolbar makes the bar of a small editor: the names of its extensions
// (bold, italic, underline, textAlign, fontSize, history…) — the kit and
// the plugins' always; none, the whole bar.
func (b *VXTipTapEditorBuilder) Toolbar(names ...string) *VXTipTapEditorBuilder {
	if names == nil {
		names = []string{}
	}
	return b.Attr(":toolbar", names)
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
