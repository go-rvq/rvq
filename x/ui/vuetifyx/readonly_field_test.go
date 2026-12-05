package vuetifyx

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// A value of the read-only field is text, never a Vue template: a "{{ … }}"
// in it is drawn in a v-pre, escaped.
func TestReadonlyFieldValueNotATemplate(t *testing.T) {
	for _, color := range []string{"", "primary"} {
		s := h.MustString(VXReadonlyField().Label("Title").Value("{{ constructor.constructor('alert(1)')() }} <b>").Color(color),
			context.Background())
		if !strings.Contains(s, "v-pre") || strings.Contains(s, "<b>") {
			t.Errorf("color %q: %s", color, s)
		}
	}
}
