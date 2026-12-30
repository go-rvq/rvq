package schemaform

import (
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A field drawn while another holds one of a list of values, in the form and in
// the detail; "" is the one not said.
func TestWhenOneOf(t *testing.T) {
	s, err := New().Parse(`export class default {
	kind? str
	[when={kind: ["", "list"]}] title? str
	[when={kind: "grid"}] columns? int
}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := whenCondition(s.FieldAt("title"), "v"); got != `["","list"].includes((v || {})["kind"] ?? '')` {
		t.Error(got)
	}
	if got := whenCondition(s.FieldAt("columns"), "v"); got != `(v || {})["kind"] === "grid"` {
		t.Error(got)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for _, x := range []struct {
		data           map[string]any
		title, columns bool
	}{
		{map[string]any{}, true, false},
		{map[string]any{"kind": ""}, true, false},
		{map[string]any{"kind": "list"}, true, false},
		{map[string]any{"kind": "grid"}, false, true},
	} {
		out := h.MustString(New().DetailComponent(ctx, s, x.data), web.ContextWithEventContext(ctx.R.Context(), ctx))
		if strings.Contains(out, "Title") != x.title || strings.Contains(out, "Columns") != x.columns {
			t.Errorf("%v: %s", x.data, out)
		}
	}
}
