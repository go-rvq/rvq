package web

import (
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// The base of the events: its url, its query, its reload, its plaid in its
// slot.
func TestEventBase(t *testing.T) {
	s := h.MustString(EventBase("/admin/page?x=1", h.Text("c")).Query(map[string]string{"portal_id": "dlg--page"}).
		Reload("presets_PageDialog", map[string]string{"target_portal": "dlg"}), nil)
	for _, w := range []string{`<go-plaid-event-base url='/admin/page?x=1'`, `v-slot='{ plaid }'`, `:query='{"portal_id":"dlg--page"}'`,
		`reload-event='presets_PageDialog'`, `:reload-query='{"target_portal":"dlg"}'`, ">c</go-plaid-event-base>"} {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in %s", w, s)
		}
	}
}
