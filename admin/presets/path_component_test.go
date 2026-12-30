package presets

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

type pathOptions struct{ Layout, Color string }

type pathDoc struct {
	ID      uint
	Title   string
	Options *pathOptions
}

// One field by its path: a nested struct's drawn alone, its key and its
// permissions the record's; nothing else the builder draws.
func TestPathComponent(t *testing.T) {
	b := New(i18n.New())
	mb := b.Model(&pathDoc{})
	options := b.Model(&pathOptions{})
	text := func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
		return h.Div(h.Text(field.FormKey + "=" + field.StringValue() + "[" + field.Label + field.GetOrLoadHint() + "]"))
	}
	nested := NewFieldsBuilder(b).Model(&pathOptions{}).Defaults(NewFieldDefaults(DETAIL)).Only("Layout", "Color")
	nested.Field("Layout").ComponentFunc(text)
	nested.Field("Color").ComponentFunc(text)
	fb := NewFieldsBuilder(b).Model(&pathDoc{}).Defaults(NewFieldDefaults(DETAIL)).Only("Title", "Options")
	fb.Field("Title").ComponentFunc(text)
	fb.Field("Options").Nested(NestedStruct(options, nested))
	fb.beginComponentFuncs = append(fb.beginComponentFuncs, func(*ModelInfo, any, FieldModeStack, string, *web.EventContext) h.HTMLComponent {
		return h.Text("notice")
	})

	var setup []FieldContextSetup
	draw := func(obj any, path ...string) string {
		ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
		c := fb.PathComponent(&ToComponentOptions{}, mb.Info(), obj, path, FieldModeStack{DETAIL}, ctx, setup...)
		if c == nil {
			return ""
		}
		return h.MustString(c, web.ContextWithEventContext(context.Background(), ctx))
	}
	doc := &pathDoc{ID: 1, Title: "one", Options: &pathOptions{Layout: "grid", Color: "red"}}
	if s := draw(doc, "Options", "Layout"); !strings.Contains(s, "Options.Layout=grid[Layout]") || strings.Contains(s, "Color") || strings.Contains(s, "notice") {
		t.Errorf("a nested field: %s", s)
	}
	if s := draw(doc, "Title"); !strings.Contains(s, "Title=one") || strings.Contains(s, "notice") {
		t.Errorf("a field: %s", s)
	}
	for _, path := range [][]string{nil, {"Nope"}, {"Title", "X"}, {"Options", "Nope"}} {
		if s := draw(doc, path...); s != "" {
			t.Errorf("%v: %s", path, s)
		}
	}
	if s := draw(&pathDoc{ID: 1}, "Options", "Layout"); s != "" {
		t.Errorf("no value: %s", s)
	}
	fb.Field("Title").ComponentFunc(func(*FieldContext, *web.EventContext) h.HTMLComponent { panic("a failure") })
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for omit, want := range map[bool]bool{false: true, true: false} {
		c := fb.PathComponent(&ToComponentOptions{OmitErrors: omit}, mb.Info(), doc, []string{"Title"}, FieldModeStack{DETAIL}, ctx)
		if s := h.MustString(c, web.ContextWithEventContext(context.Background(), ctx)); strings.Contains(s, "a failure") != want {
			t.Errorf("an error, omitted %v: %s", omit, s)
		}
	}
	setup = append(setup, func(f *FieldContext) {
		f.Hint = "a hint"
		f.HiddenLabel, f.HiddenHint = true, true
	})
	if s := draw(doc, "Options", "Layout"); !strings.Contains(s, "=grid[]") {
		t.Errorf("no label nor hint: %s", s)
	}
}
