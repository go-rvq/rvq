package helper

import (
	"context"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"html"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
)

// Read only, the select of a dialog is the one edited, readonly — its chip
// (the one chosen), its open; nothing sent with a form, no change, no
// removal —, in the detail as in a form's field read only; nothing chosen,
// nothing drawn. The autocomplete (SelectAutocomplete) keeps its text.
func TestModelSelector_ReadonlyIsTheSelect(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	db.Create(&selSimpleType{ID: 2, Name: "two"})
	db.Create(&[]selSimpleOwner{{ID: 10, TypeID: 2}, {ID: 11}})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Permission(perm.New().AllowAll())
	tb := b.Model(&selSimpleType{}).URIName("types")
	tb.Detailing("ID", "Name")
	mb := b.Model(&selSimpleOwner{}).URIName("owners")
	mb.Detailing("Type")
	sel := NewModelSelectorBuilder(mb, "Type").SetForeignModel(tb).Build()
	b.Build()

	detail := func(id string) string {
		t.Helper()
		r := multipartestutils.NewMultipartBuilder().PageURL("/admin/owners?" + url.Values{presets.ParamID: {id}}.Encode()).
			EventFunc(actions.Detailing).BuildEventFuncRequest()
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return html.UnescapeString(strings.NewReplacer(`<`, "<", `>`, ">", `&`, "&", `\"`, `"`).Replace(w.Body.String()))
	}
	body := detail("10")
	if !strings.Contains(body, "vx-advanced-select label") || !strings.Contains(body, ":readonly='true'") ||
		!strings.Contains(body, "two") || !strings.Contains(body, "item-href") {
		t.Fatalf("read only: not the select, readonly, its chip and its open\n%.1500s", body)
	}
	if strings.Contains(body, "TypeID") {
		t.Error("read only: a value of the form")
	}
	if body = detail("11"); strings.Contains(body, "vx-advanced-select label") {
		t.Error("read only, nothing chosen: a select drawn")
	}

	sel.SetSelectMode(SelectAutocomplete)
	if body = detail("10"); strings.Contains(body, "vx-advanced-select label") || !strings.Contains(body, "Sel Simple Type#2") {
		t.Errorf("an autocomplete, read only: not its text\n%.1500s", body)
	}

}

// In a listing's cell, several records are their titles as text, a bullet
// (ListSeparator) between them — not run together.
func TestModelSelector_ManyInListingSeparated(t *testing.T) {
	b := &ModelSelectorBuilder{many: true}
	recs := []*selSimpleType{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
	got := h.MustString(b.ReadonlyComponentOfRecord(recs, []string{"one", "two"}, &web.EventContext{R: postFormRequest(nil)}, false), context.Background())
	if !strings.Contains(got, "one"+ListSeparator+"two") || !strings.Contains(got, "v-pre") {
		t.Errorf("several in a cell: %s", got)
	}
}
