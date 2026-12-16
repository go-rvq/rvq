package examples_vuetifyx

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// The example of vx-advanced-select draws its modes.
func TestVuetifyxAdvancedSelect(t *testing.T) {
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	pr, err := VuetifyxAdvancedSelect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out := h.MustString(pr.Body, context.Background())
	for _, want := range []string{"<vx-advanced-select", `:chip-group='true'`, `:mandatory='true'`, " many", " dialog", `:orderable='true'`,
		`:readonly='true'`, "Banana", "JSON.stringify(form"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s", want)
		}
	}
}
