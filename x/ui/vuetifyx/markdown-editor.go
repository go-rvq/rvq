package vuetifyx

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXMarkdownEditorBuilder is vx-markdown-editor: a text in Markdown — rvq
// mdkit's editor: tables, footnotes, files included, pictures, preview, help
// —, its words vx's (Mdkit…).
type VXMarkdownEditorBuilder struct {
	v.VTagBuilder[*VXMarkdownEditorBuilder]
	tabs []MarkdownEditorTab
}

// MarkdownEditorTab is a tab beside the editor's in the middle of its dock
// (VXMarkdownEditorBuilder.Tab).
type MarkdownEditorTab struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
	// Count: a number on its label (none, 0)
	Count int `json:"count,omitempty"`
}

func VXMarkdownEditor(children ...h.HTMLComponent) *VXMarkdownEditorBuilder {
	return v.VTag(&VXMarkdownEditorBuilder{}, "vx-markdown-editor", children...)
}

func (b *VXMarkdownEditorBuilder) Label(v string) *VXMarkdownEditorBuilder {
	return b.Attr("label", v)
}

// HelpHref is the address of the guide of the editor: a ? beside its label
// (none: no ?).
func (b *VXMarkdownEditorBuilder) HelpHref(v string) *VXMarkdownEditorBuilder {
	return b.Attr("help-href", v)
}

// SheetsHelpHref is the address of the guide of the Sheets (the tables of
// formulas of the table builder): its help in the menu of a Sheet (none:
// no help there).
func (b *VXMarkdownEditorBuilder) SheetsHelpHref(v string) *VXMarkdownEditorBuilder {
	return b.Attr("sheets-help-href", v)
}

// FormulasHelpHref is the address of the guide of the formulas (LaTeX): the
// Guide of the formula panel and the help of its palette (none: KaTeX's).
func (b *VXMarkdownEditorBuilder) FormulasHelpHref(v string) *VXMarkdownEditorBuilder {
	return b.Attr("formulas-help-href", v)
}

// HelpDoc is where the guide of the editor is asked as data (rvq userdocs
// DocHandler): the ? opens it in a dialog (none: the ? links HelpHref).
func (b *VXMarkdownEditorBuilder) HelpDoc(v string) *VXMarkdownEditorBuilder {
	return b.Attr("help-doc", v)
}

func (b *VXMarkdownEditorBuilder) Hint(v string) *VXMarkdownEditorBuilder {
	return b.Attr("hint", v)
}

func (b *VXMarkdownEditorBuilder) Placeholder(v string) *VXMarkdownEditorBuilder {
	return b.Attr("placeholder", v)
}

func (b *VXMarkdownEditorBuilder) Rows(v int) *VXMarkdownEditorBuilder {
	return b.Attr(":rows", v)
}

// Tab puts a tab beside the editor's (its source) in the middle of its dock,
// comp drawn in it: a review of the text, say. The editor stays while it is
// shown.
func (b *VXMarkdownEditorBuilder) Tab(t MarkdownEditorTab, comp h.HTMLComponent) *VXMarkdownEditorBuilder {
	b.tabs = append(b.tabs, t)
	b.Attr(":main-tabs", b.tabs)
	return b.AppendChild(web.Slot(comp).Name("tab-" + t.ID))
}

// TabsKey is where the tab chosen is kept (the browser's), by editor; none,
// not kept.
func (b *VXMarkdownEditorBuilder) TabsKey(key string) *VXMarkdownEditorBuilder {
	return b.Attr("tabs-key", key)
}

// PanelsFloatWide says its panels (the structure, the preview) float over the
// text in a wide area too (the default); false, beside it.
func (b *VXMarkdownEditorBuilder) PanelsFloatWide(v bool) *VXMarkdownEditorBuilder {
	return b.Attr(":panels-float-wide", fmt.Sprint(v))
}

// Fill makes the editor the height of its area, its text scrolled in it.
func (b *VXMarkdownEditorBuilder) Fill(v bool) *VXMarkdownEditorBuilder {
	return b.Attr(":fill", fmt.Sprint(v))
}

func (b *VXMarkdownEditorBuilder) Disabled(v bool) *VXMarkdownEditorBuilder {
	return b.Attr(":disabled", v)
}

func (b *VXMarkdownEditorBuilder) ErrorMessages(v []string) *VXMarkdownEditorBuilder {
	return b.Attr(":error-messages", v)
}

// Preview is what renders the preview: a script of a function of the text
// giving its HTML (a promise), or an address (POST {format, body} → {html}).
func (b *VXMarkdownEditorBuilder) Preview(script string) *VXMarkdownEditorBuilder {
	return b.Attr(":preview", script)
}

// Upload is what sends a picture: a script of a function of the FormData
// (its "file") giving { url } or { message } (a promise); none, no picture.
func (b *VXMarkdownEditorBuilder) Upload(script string) *VXMarkdownEditorBuilder {
	return b.Attr(":upload", script)
}
