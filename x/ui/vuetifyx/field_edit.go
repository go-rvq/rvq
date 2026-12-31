package vuetifyx

import (
	"context"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXFieldEditBuilder is vx-field-edit: a field of a comparison edited by its
// own input, beside its old value. What the input says is kept as text in the
// page's form (Edited), as the merge view of a VXDiffBrowser keeps it.
type VXFieldEditBuilder struct {
	v.VTagBuilder[*VXFieldEditBuilder]
}

// VXFieldEdit is the comparison of old, as it is shown, and input: bound to
// "field.value", or — with Submit — with its values under its own keys of
// "form".
func VXFieldEdit(old, input h.HTMLComponent) *VXFieldEditBuilder {
	slots := []h.HTMLComponent{web.Slot(input).Name("default").Scope("{ field, form }")}
	if old != nil {
		slots = append(slots, web.Slot(old).Name("old"))
	}
	return v.VTag(&VXFieldEditBuilder{}, "vx-field-edit", slots...)
}

// Edited keeps the text of the value in form[name].
func (b *VXFieldEditBuilder) Edited(form, name string) *VXFieldEditBuilder {
	return b.Attr(":edited", form, "name", name)
}

// Texts are the texts of the two values; isText, they are texts themselves,
// not JSON.
func (b *VXFieldEditBuilder) Texts(old, current string, isText bool) *VXFieldEditBuilder {
	return b.Attr(":old", h.JSONString(old), ":value", h.JSONString(current), ":text", h.JSONString(isText))
}

// OldEmpty: the old value says nothing, whatever its text (a record of blanks).
func (b *VXFieldEditBuilder) OldEmpty(v bool) *VXFieldEditBuilder {
	if v {
		b.Attr(":old-empty", "true")
	}
	return b
}

// Kept is the name, in the form, that says the value is not chosen: written in,
// it is.
func (b *VXFieldEditBuilder) Kept(name string) *VXFieldEditBuilder {
	return b.Attr("kept", name)
}

// Shown are the values as the input shows them — what they do not say, its
// default —, as text ("", as they are).
func (b *VXFieldEditBuilder) Shown(old, current string) *VXFieldEditBuilder {
	if old == "" && current == "" {
		return b
	}
	return b.Attr(":old-shown", h.JSONString(old), ":shown", h.JSONString(current))
}

// Labels are the labels of the sides, and the title of the button that takes
// the old value.
func (b *VXFieldEditBuilder) Labels(old, current, take string) *VXFieldEditBuilder {
	return b.Attr("old-label", old, "new-label", current, "take-title", take)
}

// Submit is of an input whose value the server makes: its keys are kept, as
// JSON, in form[pending] and submit — JavaScript, with state — asks for their
// text (state.done(text), state.fail(error)); redraw asks for the input again,
// its text changed out of it.
func (b *VXFieldEditBuilder) Submit(pending, submit, redraw string) *VXFieldEditBuilder {
	return b.Attr("pending", pending, ":submit", "(state) => { "+submit+" }", ":redraw", "() => { "+redraw+" }")
}

// DiffEmpty is a side of a comparison with nothing: hatched, saying so in its
// middle.
func DiffEmpty(ctx context.Context) h.HTMLComponent {
	return h.Div(h.Span("").Children(h.Tag("i").Class("mdi mdi-circle-off-outline"), h.Text(GetMessages(ctx).DiffEmptySide))).
		Class("vx-diff-empty").Attr("data-diff-empty", true)
}
