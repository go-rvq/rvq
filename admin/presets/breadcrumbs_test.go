package presets

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// A label of the trail is text, never a Vue template: a record's title with
// "{{ … }}" — the page itself, a step of the way — drawn in a v-pre.
func TestBreadcrumbsLabelNotATemplate(t *testing.T) {
	evil := "{{ constructor.constructor('alert(1)')() }}"
	var b BreadcrumbsBuilder
	b.Append(&Breadcrumb{Label: "Home", URI: "/admin"}, &Breadcrumb{Label: evil, URI: "/admin/x/1"}, &Breadcrumb{Label: evil})
	s := h.MustString(b.Component("Você está aqui"), context.Background())
	// (in an attribute — the title of a link — Vue reads it as text)
	if n, pre := strings.Count(s, ">{{ constructor"), strings.Count(s, "v-pre>{{ constructor"); n != 2 || pre != 2 {
		t.Errorf("%d labels, %d in a v-pre: %s", n, pre, s)
	}
}
