package vuetifyx

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// A bar of actions: each one an item of it — a list, an item each; none,
// none; one already an item kept (pinned, grow) —, its menu's title.
func TestVXActionBar(t *testing.T) {
	bar := VXActionBar(h.Text("a"), nil, h.HTMLComponents{h.Text("b"), h.Text("c")},
		VXActionBarItem(h.Text("d")).Pinned(true), VXActionBarItem(h.Text("e")).Grow(true).Priority(2)).
		MoreLabel("Mais")
	if bar.Len() != 5 {
		t.Errorf("its items: %d", bar.Len())
	}
	out := h.MustString(bar, context.Background())
	if n := strings.Count(out, "<vx-action-bar-item"); n != 5 {
		t.Errorf("%d items in %s", n, out)
	}
	for _, want := range []string{"<vx-action-bar more-label='Mais'", `:pinned='true'`, `:grow='true'`, `:priority='2'`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
}
