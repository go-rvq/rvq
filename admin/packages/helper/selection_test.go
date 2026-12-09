package helper

import (
	"encoding/json"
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

	fn := selectionFunc(mb, nil, true, true)
	for _, want := range []string{"window.vxOpenRecordSelection(plaid(), ", `"/admin/types"`, `"` + actions.OpenListingDialogForSelection + `"`, `"` + EventRecordsChosen + `"`,
		presets.ParamSelectOrderable, presets.ParamSelectedDisabledIds} {
		if !strings.Contains(fn, want) {
			t.Errorf("the function that opens the listing: no %s", want)
		}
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
	// a model none, or a config forged: nothing
	if body = chosen(chosenConfig{Model: "nope", UID: "vxs1"}, url.Values{presets.ParamSelectedIds: {"1"}}); strings.Contains(body, "__vxSelects") {
		t.Errorf("a model none: %s", body)
	}
}
