package vuetifyx

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

type selectionRow struct{ ID string }

// The bar of the selection: the count, the actions on the records marked —
// the first three as buttons, the others in its menu —, the clear; shown
// only while one is marked.
func TestSelectionBar(t *testing.T) {
	tb := DataTable([]*selectionRow{{ID: "1"}, {ID: "2"}}).
		Selectable(true).
		SelectedCountLabel("{count} selecionados").
		ClearSelectionLabel("limpar seleção").
		SelectionActions(h.Text("ACAO-1"), h.Text("ACAO-2"), h.Text("ACAO-3"), h.Text("ACAO-4"))
	ctx := web.ContextWithEventContext(context.Background(), &web.EventContext{R: httptest.NewRequest("GET", "/x", nil)})
	out := h.MustString(tb, ctx)
	i := strings.Index(out, "rvq-selection-bar")
	j := strings.Index(out, "<v-table")
	if i < 0 || j < i {
		t.Fatalf("no bar of the selection over the table: %s", out)
	}
	bar := out[i:j]
	if !strings.Contains(out[:j], `v-show='locals.selected_count > 0'`) {
		t.Error("the bar shown with none marked")
	}
	menu := strings.Index(bar, "<v-menu")
	for k, want := range []string{"ACAO-1", "ACAO-2", "ACAO-3", "ACAO-4", "limpar seleção"} {
		at := strings.Index(bar, want)
		switch {
		case at < 0:
			t.Errorf("the bar without %s", want)
		case k < 3 && (menu >= 0 && at > menu):
			t.Errorf("%s in the menu, want a button", want)
		case k == 3 && (menu < 0 || at < menu):
			t.Errorf("%s not in the menu", want)
		}
	}
}
