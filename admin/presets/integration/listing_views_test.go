package integration_test

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// The views of a listing: the table by default; the list, of the listing
// opened to choose (a click picks one, a box marks several, the marked and
// the fixed shown); a view of the model (cards) by the request's view, its
// search prepared by it; a view not registered, the default; the switcher
// of the views, a button each, the one drawn marked; the default views
// configured.
func TestListingViews(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:views_%d?mode=memory&cache=shared", atomic.AddInt64(&selSeq, 1))), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&SelNote{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&[]SelNote{{ID: 1, Name: "zz-one", Kind: "a"}, {ID: 2, Name: "zz-two", Kind: "a"}, {ID: 3, Name: "zz-three", Kind: "b"}})

	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.Permission(perm.New().AllowAll())
	p.DataOperator(gorm2op.DataOperator(db))
	nm := p.Model(&SelNote{}).URIName("notes")
	nm.Detailing("ID", "Name")
	l := nm.Listing("ID", "Name")
	var prepared bool
	l.View("cards").Icon("mdi-cards").Component(func(vc *presets.ListingViewContext) (h.HTMLComponent, error) {
		var cards h.HTMLComponents
		for _, obj := range vc.Records() {
			id := vc.ID(obj)
			cards = append(cards, h.Div(h.Text("card "+vc.Title(obj))).Attr("data-card", id).Attr("@click", vc.Click(id, obj)))
		}
		return h.Div(cards...).Attr("data-cards", true), nil
	}).Prepare(func(_ *web.EventContext, sp *presets.SearchParams) {
		prepared = true
		sp.PerPage = 1000
	})

	fire := func(event string, q url.Values) string {
		t.Helper()
		r := multipartestutils.NewMultipartBuilder().PageURL("/admin/notes?" + q.Encode()).EventFunc(event).BuildEventFuncRequest()
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", event, w.Code, w.Body.String())
		}
		return strings.NewReplacer(`<`, "<", `>`, ">", `&`, "&", `\"`, `"`).Replace(w.Body.String())
	}

	// the listing: the table; the switcher of its three views, the table marked
	body := fire(actions.ReloadList, url.Values{})
	if strings.Contains(body, "data-listing-view='list'") || strings.Contains(body, "data-cards") || !strings.Contains(body, "zz-one") {
		t.Fatal("the listing: not its table")
	}
	for _, v := range []string{"table", "list", "cards"} {
		if !strings.Contains(body, "data-listing-view-switch='"+v+"'") {
			t.Errorf("the switcher: no %s", v)
		}
	}
	// the list by the request: the titles (the first text of its fields),
	// a click opening the record
	body = fire(actions.ReloadList, url.Values{presets.ParamView: {"list"}})
	if !strings.Contains(body, "data-listing-view='list'") || !strings.Contains(body, "data-listing-item='1'") || !strings.Contains(body, "zz-one") {
		t.Fatalf("the list: %.600s", body)
	}
	// a view of the model, its search prepared
	body = fire(actions.ReloadList, url.Values{presets.ParamView: {"cards"}})
	if !strings.Contains(body, "data-cards") || !strings.Contains(body, "card zz-two") || !prepared {
		t.Fatal("the cards: not drawn, or their search not prepared")
	}
	// a view not registered: the default
	body = fire(actions.ReloadList, url.Values{presets.ParamView: {"nope"}})
	if strings.Contains(body, "data-cards") || strings.Contains(body, "data-listing-view='list'") || !strings.Contains(body, "zz-one") {
		t.Fatal("a view not registered: not the table")
	}

	// opened to choose one: the list; a click picks it (its event), the one
	// chosen marked
	sel := url.Values{presets.SelectedEventParamName: {"pickNote"}, presets.ParamSelectedIds: {"2"}}
	body = fire(actions.OpenListingDialogForSelection, sel)
	if !strings.Contains(body, "data-listing-view='list'") || !strings.Contains(body, `"pickNote"`) || !strings.Contains(body, "mdi-check") {
		t.Fatalf("opened to choose one: %.800s", body)
	}
	// several: a box each, the marked checked, the fixed disabled
	sel = url.Values{presets.SelectedEventParamName: {"pickNotes"}, presets.ParamSelectMany: {"1"},
		presets.ParamSelectedIds: {"1"}, presets.ParamSelectedDisabledIds: {"3"}}
	body = fire(actions.OpenListingDialogForSelection, sel)
	if !strings.Contains(body, "v-checkbox-btn") || !strings.Contains(body, "selected_ids") {
		t.Fatalf("opened to choose several: %.800s", body)
	}

	// the defaults configured: the cards for the listing, the table to choose
	l.DefaultView("cards").SelectionView(presets.ListingViewTable)
	if body = fire(actions.ReloadList, url.Values{}); !strings.Contains(body, "data-cards") {
		t.Error("the default view configured: not the cards")
	}
	if body = fire(actions.OpenListingDialogForSelection, url.Values{presets.SelectedEventParamName: {"pickNote"}}); strings.Contains(body, "data-listing-view='list'") {
		t.Error("the view of the selection configured: not the table")
	}
	// the switcher hidden
	l.ViewSwitcher(false)
	if body = fire(actions.ReloadList, url.Values{}); strings.Contains(body, "data-listing-views") {
		t.Error("the switcher hidden: shown")
	}
}
