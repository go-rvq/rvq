package web

import (
	"errors"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// What an event says is added to what it said: a message alone, then a list;
// the errors of a form first; nothing of an empty one.
func TestShowMessage(t *testing.T) {
	ctx := &EventContext{}
	if ctx.ShowMessage(""); ctx.Flash != nil {
		t.Errorf("an empty message: %v", ctx.Flash)
	}
	m := ctx.ShowMessage("saved")
	if ctx.Flash != m || m.Text != "saved" || m.Color != "" {
		t.Errorf("the first: %#v", ctx.Flash)
	}
	ctx.ShowMessage("slow", "warning")
	ctx.ShowError(errors.New("refused"))
	ctx.ShowMessage(h.RawHTML("<b>x</b>"))
	ms, _ := ctx.Flash.(FlashMessages)
	if len(ms) != 4 || ms[0] != m || ms[1].Color != "warning" || ms[2].Text != "refused" || ms[2].Color != "error" || ms[3].HtmlText != "<b>x</b>" {
		t.Errorf("the list: %#v", ctx.Flash)
	}

	// a text of before, kept
	ctx = &EventContext{Flash: "before"}
	ctx.ShowMessage("after")
	if ms, _ = ctx.Flash.(FlashMessages); len(ms) != 2 || ms[0].Text != "before" {
		t.Errorf("a text there: %#v", ctx.Flash)
	}

	verr := &ValidationErrors{}
	verr.FieldError("Name", "required")
	ctx = &EventContext{Flash: verr}
	if ctx.ShowMessage("saved"); ctx.Flash != verr {
		t.Errorf("over the errors of a form: %#v", ctx.Flash)
	}
	// the errors of fields, said
	ctx = &EventContext{}
	if m := ctx.ShowError(verr); m.Text == "" || m.Color != "error" || ctx.Flash != m {
		t.Errorf("the errors of fields: %#v", m)
	}
}
