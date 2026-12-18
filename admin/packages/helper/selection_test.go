package helper

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
)

// The choice by the listing of the records: the function that opens it (the
// listing of the model to choose, the event that gives back), and the event
// EventRecordsChosen — the records chosen read again (one not reached, or
// forged, out), given to the select of the page by its uid, the one
// replaced too.
func TestRecordsChosen(t *testing.T) {
	db := newSelDB(t, &selSimpleType{})
	db.Create(&[]selSimpleType{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Permission(perm.New().AllowAll())
	mb := b.Model(&selSimpleType{}).URIName("types")
	mb.Listing("ID", "Name")

	fn := selectionFunc(mb, nil, true, true, "Label", nil)
	for _, want := range []string{"window.vxOpenRecordSelection(plaid(), ", `"/admin/types"`, `"` + actions.OpenListingDialogForSelection + `"`, `"` + EventRecordsChosen + `"`,
		presets.ParamSelectOrderable, presets.ParamSelectedDisabledIds} {
		if !strings.Contains(fn, want) {
			t.Errorf("the function that opens the listing: no %s", want)
		}
	}
	// by the searcher of a select: its URL, its queries and its parents (a
	// filter, a parent of the field's own), opened by POST; no URL of the
	// selection
	searcher := web.GET().EventFunc(actions.ListData).URL("/admin/{parent_0_id}/types").
		Parent(0, "7").Query("f_kind", "x")
	byS := selectionFunc(mb, nil, false, false, "", searcher)
	for _, want := range []string{`url("/admin/{parent_0_id}/types")`, `parent(0, "7")`, `query("f_kind", "x")`, `method("POST")`, `"url":""`} {
		if !strings.Contains(byS, want) {
			t.Errorf("the function by a searcher: no %s: %s", want, byS)
		}
	}
	if strings.Contains(byS, `"p":[`) {
		t.Errorf("the function by a searcher: the parents of the page in its config: %s", byS)
	}
	if strings.Contains(byS, "vxOpenRecordSelection(plaid(), ") {
		t.Errorf("the function by a searcher: a bare plaid: %s", byS)
	}
	b.Build()

	chosen := func(cfg chosenConfig, q url.Values) string {
		t.Helper()
		c, _ := json.Marshal(cfg)
		q.Set(presets.SelectedEventConfigParamName, string(c))
		r := multipartestutils.NewMultipartBuilder().PageURL("/admin/types?" + q.Encode()).EventFunc(EventRecordsChosen).BuildEventFuncRequest()
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w.Body.String()
	}
	// the id of an item given back, as the JSON of the response has it
	item := func(id string) string { return `\"ID\":\"` + id + `\"` }
	// several: the ones reached, in their order — the forged (99) out
	body := chosen(chosenConfig{Model: mb.MenuID(), UID: "vxs1", Replace: -1}, url.Values{presets.ParamSelectedIds: {"2,99,1"}})
	if !strings.Contains(body, "__vxSelects[") || !strings.Contains(body, "vxs1") || strings.Contains(body, item("99")) ||
		!strings.Contains(body, item("2")) || strings.Index(body, item("2")) > strings.Index(body, item("1")) || !strings.Contains(body, "], -1)") {
		t.Errorf("several chosen: %s", body)
	}
	// one, replacing the second: its index given back
	body = chosen(chosenConfig{Model: mb.MenuID(), UID: "vxs1", Replace: 1}, url.Values{presets.ParamSelectedID: {"1"}})
	if !strings.Contains(body, item("1")) || !strings.Contains(body, "], 1)") {
		t.Errorf("one replacing the second: %s", body)
	}
	// the key of the title configured (the select's item-text): there too —
	// and in the function that opens the listing
	if !strings.Contains(fn, `"t":"Label"`) {
		t.Errorf("the key of the text not in the selection: %s", fn)
	}
	body = chosen(chosenConfig{Model: mb.MenuID(), UID: "vxs1", Replace: -1, TextKey: "Label"}, url.Values{presets.ParamSelectedID: {"1"}})
	if !strings.Contains(body, `\"Label\":\"`) || !strings.Contains(body, `\"Text\":\"`) {
		t.Errorf("the title in the key configured: %s", body)
	}
	// a model none, or a config forged: nothing
	if body = chosen(chosenConfig{Model: "nope", UID: "vxs1"}, url.Values{presets.ParamSelectedIds: {"1"}}); strings.Contains(body, "__vxSelects") {
		t.Errorf("a model none: %s", body)
	}
}

// selOrg and selCurrency: a model under a parent (a currency of an
// organization), chosen from a page deeper (a record of a project of the
// organization).
type selOrg struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

type selCurrency struct {
	ID       uint `gorm:"primaryKey"`
	SelOrgID uint
	Name     string
}

// The choice from a page deeper than the model chosen: its parents, not the
// page's — the record chosen given back (it was not: the parents of the
// page, more than the model's, were refused).
func TestRecordsChosenFromDeeper(t *testing.T) {
	db := newSelDB(t, &selOrg{}, &selCurrency{})
	db.Create(&selOrg{ID: 7, Name: "acme"})
	db.Create(&selCurrency{ID: 3, SelOrgID: 7, Name: "BRL"})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Permission(perm.New().AllowAll())
	orgs := b.Model(&selOrg{}).URIName("orgs")
	orgs.Listing("ID", "Name")
	cur := presets.NewModelBuilder(b, &selCurrency{}, presets.ModelConfig().SetId("currencies"))
	orgs.AddChild(cur)
	cur.URIName("currencies")
	cur.Listing("ID", "Name")
	b.Build()

	org, _ := orgs.ParseRecordID("7")
	project, _ := orgs.ParseRecordID("9")
	sel := NewRecordSelection(cur, []model.ID{org, project}, false, false)
	if len(sel.Config.Parents) != 1 || sel.Config.Parents[0] != "7" {
		t.Fatalf("the parents of the model: %v", sel.Config.Parents)
	}
	cfg, _ := json.Marshal(chosenConfig{Model: sel.Config.Model, Parents: sel.Config.Parents, UID: "vxs1", Replace: -1})
	q := url.Values{presets.SelectedEventConfigParamName: {string(cfg)}, presets.ParamSelectedID: {"3"}}
	r := multipartestutils.NewMultipartBuilder().PageURL("/admin/orgs/7/currencies?" + q.Encode()).EventFunc(EventRecordsChosen).BuildEventFuncRequest()
	w := httptest.NewRecorder()
	b.ServeHTTP(w, r)
	if body := w.Body.String(); !strings.Contains(body, `\"ID\":\"3\"`) {
		t.Errorf("chosen from deeper: %s", body)
	}
}
