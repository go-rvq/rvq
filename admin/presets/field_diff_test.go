package presets

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

type diffDoc struct {
	ID    uint
	Title string
	Note  string
}

func TestDiffingLayout(t *testing.T) {
	mb := New(i18n.New()).Model(&diffDoc{})
	d := mb.Diffing()
	names := func(mode FieldMode) []string { return d.LayoutOf(mode, nil, nil).Names() }
	// set after Diffing: asked at the request
	mb.Editing("Note", "Title")
	for _, mode := range []FieldMode{COMPARE, REVERT} {
		if got := names(mode); !slices.Equal(got, []string{"Note", "Title"}) {
			t.Errorf("mode %v: %v, not the layout of Editing", mode, got)
		}
	}
	d.LayoutFunc(func(*FieldContext, *web.EventContext) FieldsLayout { return FieldsLayout{"Title"} })
	if got := names(REVERT); !slices.Equal(got, []string{"Title"}) {
		t.Errorf("a revert, by the layout of Diffing: %v", got)
	}
	d.Reverting().LayoutFunc(func(*FieldContext, *web.EventContext) FieldsLayout { return FieldsLayout{"Note"} })
	if c, r := names(COMPARE), names(REVERT); !slices.Equal(c, []string{"Title"}) || !slices.Equal(r, []string{"Note"}) {
		t.Errorf("each its own: %v, %v", c, r)
	}
}

func TestDiffComponentOf(t *testing.T) {
	type Mode string
	type Own struct{ A string }
	b := New(i18n.New())
	mark := func(s string) FieldComponentFunc {
		return func(*FieldContext, *web.EventContext) h.HTMLComponent { return h.Text(s) }
	}
	same := func(f FieldComponentFunc, v any, mode FieldMode) bool {
		return reflect.ValueOf(b.DiffComponent(reflect.TypeOf(v), mode)).Pointer() == reflect.ValueOf(f).Pointer()
	}
	str, own, rev := mark("str"), mark("own"), mark("rev")
	b.FieldDefaults(DIFF).FieldType("").ComponentFunc(str)
	b.FieldDefaults(DIFF).FieldType(Own{}).ComponentFunc(own)
	b.FieldDefaults(REVERT).FieldType(Own{}).ComponentFunc(rev)
	if !same(str, Mode("x"), COMPARE) {
		t.Error("a type of a string is not drawn as a string")
	}
	if !same(own, &Own{}, COMPARE) || !same(own, Own{}, COMPARE) {
		t.Error("a type, and a pointer to it, by the component given to it")
	}
	if b.diffType(reflect.TypeOf(Own{}), REVERT, func(ft *FieldDefaultBuilder) bool { return ft.compFunc != nil }) == nil {
		t.Error("a revert by its own")
	}
	if FieldMode(DIFF) != COMPARE|REVERT || !COMPARE.IsDiff() || COMPARE.IsRevert() || !REVERT.IsRevert() || EDIT.IsDiff() {
		t.Error("the modes")
	}
}

func TestDiffValue(t *testing.T) {
	val := func(raw string, v any) DiffValue {
		return DiffValue{Raw: json.RawMessage(raw), Type: reflect.TypeOf(v)}
	}
	for raw, want := range map[string]bool{`null`: true, `""`: true, `[]`: true, `"a"`: false} {
		if got := val(raw, "").Empty(); got != want {
			t.Errorf("%s empty: %v", raw, got)
		}
	}
	if val("false", false).Empty() || val("0", 0).Empty() {
		t.Error("a switch that is off and a 0 are values")
	}
	b := New(i18n.New())
	if !b.DiffSame(reflect.TypeOf(1.5)).Same(val(`1.5`, 1.5), val(`1.50`, 1.5)) {
		t.Error("1.5 and 1.50")
	}
	if b.DiffSame(reflect.TypeOf("")).Same(val(`"a"`, ""), val(`null`, "")) {
		t.Error("none is not a text")
	}
}
