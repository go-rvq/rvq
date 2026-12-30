package vuetifyx

import (
	"strconv"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXEditorCompareBuilder is vx-editor-compare: two versions of a text side by
// side, each in its own editor (vx-tiptap-editor, vx-markdown-editor): the
// changes marked, at the same height; the current edited, or a change taken to
// either side, when Editable.
type VXEditorCompareBuilder struct {
	v.VTagBuilder[*VXEditorCompareBuilder]
}

// VXEditorCompare compares old and current, two editors of the same kind.
func VXEditorCompare(old, current h.HTMLComponent) *VXEditorCompareBuilder {
	return v.VTag(&VXEditorCompareBuilder{}, "vx-editor-compare",
		web.Slot(old).Name("old"), web.Slot(current).Name("current"))
}

// Labels are the labels of the sides.
func (b *VXEditorCompareBuilder) Labels(old, current string) *VXEditorCompareBuilder {
	return b.Attr("old-label", old, "new-label", current)
}

// Titles are the titles of the buttons that take a change to the current, and
// to the old side.
func (b *VXEditorCompareBuilder) Titles(toCurrent, toOld string) *VXEditorCompareBuilder {
	return b.Attr("to-new-title", toCurrent, "to-old-title", toOld)
}

// Lines says an HTML edited is given a block a line, to be compared as text
// too.
func (b *VXEditorCompareBuilder) Lines(v bool) *VXEditorCompareBuilder {
	return b.Attr(":lines", strconv.FormatBool(v))
}

func (b *VXEditorCompareBuilder) Editable(v bool) *VXEditorCompareBuilder {
	return b.Attr(":editable", strconv.FormatBool(v))
}
