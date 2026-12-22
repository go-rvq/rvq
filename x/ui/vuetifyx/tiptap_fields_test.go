package vuetifyx

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// The fields of the editor (go-rvq/rvq#45): the groups as its prop, a
// sample of HTML escaped; a var as its expression; the small bar.
func TestTipTapFields(t *testing.T) {
	ed := VXTipTapEditor().Plugins("fields").Fields(TipTapFieldGroup{Label: "Página",
		Fields: []TipTapField{{Name: "page.number", Label: "Nº", Sample: "<b>12</b>"}}}, TipTapFieldGroup{Label: "Vazio"}).
		Toolbar("bold", "italic")
	s := h.MustString(ed, context.Background())
	for _, want := range []string{`"name":"page.number"`, `"label":"Vazio","fields":[]`, `:toolbar=`, `"bold"`} {
		if !strings.Contains(strings.ReplaceAll(s, "&#34;", `"`), want) {
			t.Errorf("no %q in %s", want, s)
		}
	}
	if strings.Contains(s, "<b>12</b>") {
		t.Error("a sample's HTML not escaped")
	}
	v := h.MustString(VXTipTapEditor().FieldsVar("vars.fields"), context.Background())
	if !strings.Contains(v, `:fields='vars.fields'`) && !strings.Contains(v, `:fields="vars.fields"`) {
		t.Errorf("the var: %s", v)
	}
}
