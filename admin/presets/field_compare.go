package presets

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// FieldCompare are two versions of a text of a field, compared in its editor
// (FieldBuilder.CompareComponentFunc).
type FieldCompare struct {
	Old, Current           string
	OldLabel, CurrentLabel string
	// Key is where the page keeps the current as it is edited (form[Key], none
	// while it is not); "", it is only read
	Key string
	// Lines: an HTML edited is kept a block a line
	Lines bool
	// TakeOld, TakeCurrent are the titles of the buttons of a change: the
	// old's into the current, the current's into the old side
	TakeOld, TakeCurrent string
}

// Component is the comparison of the two editors, each made with the
// attributes of its value.
func (c *FieldCompare) Component(editor func(value ...any) h.HTMLComponent) h.HTMLComponent {
	current := []any{":model-value", h.JSONString(c.Current)}
	if c.Key != "" {
		at := "form[" + h.JSONString(c.Key) + "]"
		current = []any{":model-value", at + " ?? " + h.JSONString(c.Current), "@update:model-value", at + " = $event"}
	}
	return vx.VXEditorCompare(editor(":model-value", h.JSONString(c.Old)), editor(current...)).
		Labels(c.OldLabel, c.CurrentLabel).Titles(c.TakeOld, c.TakeCurrent).Editable(c.Key != "").Lines(c.Lines)
}

// FieldCompareFunc draws two versions of the text of a field in its editor.
type FieldCompareFunc func(field *FieldContext, in *FieldCompare, ctx *web.EventContext) h.HTMLComponent

// CompareComponentFunc sets how two versions of the text of the field are
// compared — and edited — in the editor it is written in; none, as texts.
func (b *FieldBuilder) CompareComponentFunc(f FieldCompareFunc) *FieldBuilder {
	b.compare = f
	return b
}

func (b *FieldBuilder) GetCompareComponentFunc() FieldCompareFunc { return b.compare }
