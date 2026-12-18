package vuetifyx

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// The tabs beside the Markdown editor: each in :main-tabs and its slot
// tab-<id>; the key of the tab kept.
func TestMarkdownEditorTabs(t *testing.T) {
	b := VXMarkdownEditor().TabsKey("division").
		Tab(MarkdownEditorTab{ID: "review", Label: "Revisão", Icon: "mdi-comment", Count: 2}, h.Div(h.Text("como é lido"))).
		Tab(MarkdownEditorTab{ID: "notes", Label: "Notas"}, h.Div(h.Text("as notas")))
	s := strings.NewReplacer("&#34;", `"`, "&#39;", "'").Replace(h.MustString(b, context.Background()))
	for _, want := range []string{`:main-tabs='[{"id":"review","label":"Revisão","icon":"mdi-comment","count":2},{"id":"notes","label":"Notas"}]'`,
		`v-slot:tab-review`, `como é lido`, `v-slot:tab-notes`, `tabs-key='division'`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s: %s", want, s)
		}
	}
}
