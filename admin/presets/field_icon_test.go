package presets

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A field of an icon's name: chosen in the dialog of the icons
// (vx-icon-input, bound to the form); read, the icon and its name.
func TestIconField(t *testing.T) {
	type rec struct{ Icon string }
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	f := &FieldBuilder{mode: ALL}
	f.name = "Icon"
	field := &FieldContext{Field: f, Obj: &rec{Icon: "mdi-web"}, Name: "Icon", FormKey: "Icon", Label: "Ícone", EventContext: ctx}
	out := h.MustString(IconFieldComponentFunc(field, ctx), context.Background())
	for _, want := range []string{"<vx-icon-input", "Ícone", `"Icon"`} {
		if !strings.Contains(out, want) {
			t.Errorf("edit: no %s in %s", want, out)
		}
	}
	out = h.MustString(iconViewComponentFunc(field, ctx), context.Background())
	if !strings.Contains(out, "mdi-web") || !strings.Contains(out, "v-icon") || !strings.Contains(out, "v-pre") {
		t.Errorf("read: %s", out)
	}
	// a value that is no icon's name refused (a Vue template among them);
	// empty, taken
	for v, bad := range map[string]bool{"mdi-web": false, "": false, "{{ 1+1 }}": true, "mdi-Web": true, "web": true} {
		field.Obj = &rec{Icon: v}
		if verr := validIconName(field); verr.HaveErrors() != bad {
			t.Errorf("%q: refused %v", v, verr.HaveErrors())
		}
	}
	field.Obj = &rec{Icon: "mdi-web"}
	// AsIcon: by the mode drawn in — a form's input, a detail's icon
	for mode, want := range map[FieldMode]string{EDIT: "<vx-icon-input", NEW: "<vx-icon-input", DETAIL: "<v-icon"} {
		field.Mode = FieldModeStack{mode}
		if out := h.MustString(IconComponentFunc(field, ctx), context.Background()); !strings.Contains(out, want) {
			t.Errorf("mode %v: no %s in %s", mode, want, out)
		}
	}
}
