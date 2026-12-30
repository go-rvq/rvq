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
		web.Slot(old).Name("old"), web.Slot(current).Name("current").Scope("{ side }"))
}

// EditorCompareBind is the JavaScript expression the current's editor is bound to
// with Edited.
const EditorCompareBind = "side.value"

// Edited keeps the text of the current in form[name] while it is not value; its
// editor is bound to EditorCompareBind. Each change has a checkbox: one not
// checked is shown, and is the old's in the text kept. kept is the name that
// says the text is not chosen ("": none).
func (b *VXEditorCompareBuilder) Edited(form, name, kept, old, value string) *VXEditorCompareBuilder {
	return b.Attr(":edited", form, "name", name, "kept", kept, ":old", h.JSONString(old), ":value", h.JSONString(value))
}

// PartTitles are the titles of the checkbox of a change, and of the buttons that
// give the current all of the old side, and its first text again.
func (b *VXEditorCompareBuilder) PartTitles(part, takeOld, restore string) *VXEditorCompareBuilder {
	return b.Attr("part-title", part, "take-old-title", takeOld, "restore-title", restore)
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
