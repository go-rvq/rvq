package vuetify

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// A select of no items is of an empty list, never of null.
func TestItemsNone(t *testing.T) {
	var none []string
	for name, c := range map[string]h.HTMLComponent{
		"select": VSelect().Items(none), "autocomplete": VAutocomplete().Items(none), "combobox": VCombobox().Items(none),
	} {
		if got := h.MustString(c, context.Background()); !strings.Contains(got, ":items='[]'") {
			t.Errorf("%s: %s", name, got)
		}
	}
	if got := h.MustString(VSelect().Items([]string{"a"}), context.Background()); !strings.Contains(got, `:items='["a"]'`) {
		t.Error(got)
	}
}
