package vuetifyx

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// The formats of a content (VXContentEditor.Format).
const (
	ContentRich     = "rich"
	ContentMarkdown = "markdown"
)

// VXContentEditorBuilder is vx-content-editor: the editor of a content
// (go-rvq/rvq#37) — rich text (vx-tiptap-editor) or Markdown
// (vx-markdown-editor) by its format, in the same host of panels. Its other
// attributes go to the editor: the common ones here; a rich one's (Plugins,
// citations, annotations) or a Markdown one's (preview, upload) by Attr.
type VXContentEditorBuilder struct {
	v.VTagBuilder[*VXContentEditorBuilder]
}

func VXContentEditor(children ...h.HTMLComponent) *VXContentEditorBuilder {
	return v.VTag(&VXContentEditorBuilder{}, "vx-content-editor", children...)
}

// Format is the format of the content: ContentMarkdown, the Markdown editor;
// else (ContentRich, the default), the rich text one.
func (b *VXContentEditorBuilder) Format(f string) *VXContentEditorBuilder {
	return b.Attr("format", f)
}

func (b *VXContentEditorBuilder) Label(v string) *VXContentEditorBuilder {
	return b.Attr("label", v)
}

func (b *VXContentEditorBuilder) Hint(v string) *VXContentEditorBuilder {
	return b.Attr("hint", v)
}

func (b *VXContentEditorBuilder) ErrorMessages(v []string) *VXContentEditorBuilder {
	return b.Attr(":error-messages", v)
}

// Fill makes the editor the height of its area, its text scrolled in it.
func (b *VXContentEditorBuilder) Fill(v bool) *VXContentEditorBuilder {
	return b.Attr(":fill", fmt.Sprint(v))
}

// PanelsFloatWide says its panels float over the text in a wide area too
// (the default); false, beside it.
func (b *VXContentEditorBuilder) PanelsFloatWide(v bool) *VXContentEditorBuilder {
	return b.Attr(":panels-float-wide", fmt.Sprint(v))
}
