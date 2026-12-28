package presets

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// In the floating menu of the rail a selector of a record is its chip: the
// record chosen in its color (primary), a selector nested in it (a project
// of the organization) too, its click the choice; none chosen, "Select".
func TestRailItemsRecordSelector(t *testing.T) {
	projeto := (&MenuNode{Title: "Obra Centro", Value: "p:1", Props: map[string]any{"prependIcon": "mdi-folder"}}).
		SetChip(&MenuChip{Title: "Obra Centro", Color: "primary", Inline: true, Event: "choose", URL: "/admin/orgs/1/projetos"})
	org := (&MenuNode{Title: "Acme", Value: "o:1", Props: map[string]any{"prependIcon": "mdi-domain"},
		Children: []*MenuNode{projeto}}).
		SetChip(&MenuChip{Title: "Acme", Color: "primary", Inline: true, Event: "choose", URL: "/admin/orgs"})
	got := h.MustString(h.Components(railItems([]*MenuNode{org}, []string{"o:1"}, 0)...), context.Background())
	for _, want := range []string{"data-rail-record='o:1'", "Acme", "data-rail-record='p:1'", "Obra Centro", "primary", "v-pre", "choose"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	nenhum := (&MenuNode{Title: "Organizações", Value: "o:"}).SetChip(&MenuChip{Title: "Selecionar", Color: "grey", Icon: "mdi-swap-horizontal", Inline: true})
	if got := h.MustString(h.Components(railItems([]*MenuNode{nenhum}, nil, 0)...), context.Background()); !strings.Contains(got, "Selecionar") || !strings.Contains(got, "mdi-swap-horizontal") {
		t.Errorf("none chosen: %s", got)
	}
}

// The items of a floating menu indented by their level: a selector's items
// under it, a nested selector's under those.
func TestRailItemsIndent(t *testing.T) {
	item := &MenuNode{Title: "Movimentações", Value: "m", Props: map[string]any{"href": "/m"}}
	grupo := &MenuNode{Title: "Financeiro", Value: "g", Children: []*MenuNode{item}}
	got := h.MustString(h.Components(railItems([]*MenuNode{grupo}, nil, 0)...), context.Background())
	if !strings.Contains(got, "padding-inline-start: 16px") || !strings.Contains(got, "padding-inline-start: 32px") {
		t.Errorf("the levels not indented: %s", got)
	}
}
