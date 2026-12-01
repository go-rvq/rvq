package presets

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A required field: in a form, its input marked aria-required (the admin's
// style shows " *" after its label) and its label's text as it is; in a
// detail, no mark.
func TestRequiredField(t *testing.T) {
	type rec struct{ Name string }
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	render := func(mode FieldMode) (string, string) {
		f := &FieldBuilder{mode: ALL, compFunc: TextFieldComponentFunc}
		f.name = "Name"
		f.Required(true)
		fc := &FieldContext{Field: f, Obj: &rec{}, Name: "Name", FormKey: "Name", Label: "Nome",
			EventContext: ctx, Mode: FieldModeStack{mode}}
		f.ConfigureContext(fc)
		return h.MustString(f.ToComponent(fc), context.Background()), fc.Label
	}
	out, label := render(EDIT)
	if !strings.Contains(out, `aria-required='true'`) || label != "Nome" || strings.Contains(out, "Nome *") {
		t.Errorf("edit: label %q, %s", label, out)
	}
	out, label = render(DETAIL)
	if strings.Contains(out, "aria-required") || label != "Nome" {
		t.Errorf("detail: label %q, %s", label, out)
	}
}
