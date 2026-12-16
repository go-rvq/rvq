package presets

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A choice as a group of chips (AsChipGroup): vx-advanced-select in its mode
// chip-group, its options, the one chosen bound to the form; required and
// chosen, one marked always, " *" after its label (aria-required).
func TestSelectChipGroup(t *testing.T) {
	type rec struct{ Kind string }
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	f := &FieldBuilder{mode: ALL}
	f.name = "Kind"
	f.required = true
	f.SetData(selectFieldDataConfigor, &SelectConfig{
		AvailableKeysFunc: func(*FieldContext) []string { return []string{"a", "b"} },
		KeyLabelsFunc: func(_ *FieldContext, ks []string) []string {
			out := make([]string, len(ks))
			for i, k := range ks {
				out[i] = "Label " + k
			}
			return out
		},
	})
	field := &FieldContext{Field: f, Obj: &rec{Kind: "b"}, Name: "Kind", FormKey: "Kind", Label: "Tipo",
		EventContext: ctx, Required: true, Mode: FieldModeStack{EDIT}}
	out := h.MustString(SelectChipGroupComponentFunc(field, ctx), context.Background())
	for _, want := range []string{"<vx-advanced-select", `:chip-group='true'`, `:mandatory='true'`, "Label a", "Label b",
		`aria-required='true'`, "Tipo", `"Kind"`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
	// none chosen yet: not mandatory (its validation says it)
	field.Obj = &rec{}
	if out = h.MustString(SelectChipGroupComponentFunc(field, ctx), context.Background()); strings.Contains(out, `:mandatory='true'`) {
		t.Errorf("none chosen, mandatory: %s", out)
	}
}
