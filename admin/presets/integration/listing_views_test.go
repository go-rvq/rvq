package integration_test

import (
	"fmt"
	"html"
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
		return html.UnescapeString(strings.NewReplacer("\\u003c", "<", "\\u003e", ">", "\\u0026", "&", "\\u0027", "'", `\"`, `"`).Replace(w.Body.String()))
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
	// their icons their own (a tooltip in the button takes the place of an
	// icon prop)
	for _, icon := range []string{"mdi-table", "mdi-format-list-bulleted", "mdi-cards"} {
		if !strings.Contains(body, "<v-icon :icon='\""+icon+"\"'") && !strings.Contains(body, `<v-icon :icon='"`+icon+`"'`) {
			t.Errorf("the switcher: no icon %s", icon)
		}
	}
	// the list by the request: the titles (the first text of its fields),
	// a click opening the record
	body = fire(actions.ReloadList, url.Values{presets.ParamView: {"list"}})
	if !strings.Contains(body, "data-listing-view='list'") || !strings.Contains(body, "data-listing-item='1'") || !strings.Contains(body, "zz-one") {
		t.Fatalf("the list: %.600s", body)
	}
	// a line between the items (three: two)
	if list := body[strings.Index(body, "data-listing-view='list'"):]; strings.Count(list, "<v-divider") != 2 {
		t.Errorf("the list: %d lines between its 3 items", strings.Count(list, "<v-divider"))
	}
	// each item's actions at its end, as the table's row: its menu (Delete)
	if !strings.Contains(body, "data-listing-item-actions='1'") || !strings.Contains(body, "mdi-dots-horizontal") {
		t.Errorf("the list: no actions of its items\n%.600s", body)
	}
	// its icon by default the model's — or the one of each record, or a
	// start of its own
	l.ListItemIcon(func(_ *web.EventContext, obj any) string { return fmt.Sprintf("mdi-icon-%d", obj.(*SelNote).ID) })
	if body = fire(actions.ReloadList, url.Values{presets.ParamView: {"list"}}); !strings.Contains(body, "mdi-icon-1") || !strings.Contains(body, "mdi-icon-2") {
		t.Error("the list: the icon of each record not drawn")
	}
	l.ListItemPrepend(func(_ *web.EventContext, obj any) h.HTMLComponent {
		return h.Span("").Attr("data-avatar", obj.(*SelNote).ID)
	})
	if body = fire(actions.ReloadList, url.Values{presets.ParamView: {"list"}}); !strings.Contains(body, "data-avatar='1'") || strings.Contains(body, "mdi-icon-1") {
		t.Error("the list: the start of its own not drawn in place of the icon")
	}
	l.ListItemIcon(nil).ListItemPrepend(nil)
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
	// one replacing another: said at the top, its cancel; the others fixed
	// (disabled), not chosen again
	// (the id of the one replaced: its title read here, as text)
	body = fire(actions.OpenListingDialogForSelection, url.Values{presets.SelectedEventParamName: {"pickNote"},
		presets.ParamSelectReplacing: {"2"}, presets.ParamSelectedDisabledIds: {"1"}})
	if !strings.Contains(body, "data-listing-selection-replacing") || !strings.Contains(body, "Replacing: ") ||
		!strings.Contains(body, "rvq-listing-selection__cancel") || !strings.Contains(body, "v-pre") {
		t.Errorf("replacing: no banner\n%.600s", body)
	}
	// a text of the client's (a template, say) in place of the id: no banner,
	// nothing of it drawn
	body = fire(actions.OpenListingDialogForSelection, url.Values{presets.SelectedEventParamName: {"pickNote"},
		presets.ParamSelectReplacing: {"{{ 7*7 }}"}})
	if strings.Contains(body, "data-listing-selection-replacing") || strings.Contains(body, "7*7") {
		t.Error("replacing: a text of the client's drawn")
	}
	// a record named as a template: its title as text (v-pre), not evaluated
	db.Create(&SelNote{ID: 9, Name: "{{ 6*7 }}", Kind: "a"})
	body = fire(actions.ReloadList, url.Values{presets.ParamView: {"list"}})
	if i := strings.Index(body, "{{ 6*7 }}"); i < 0 || !strings.Contains(body[max(0, i-40):i], "v-pre") {
		t.Errorf("a title as a template: not v-pre\n%.300s", body[max(0, i-200):max(0, i)])
	}
	db.Delete(&SelNote{ID: 9})
	// several: a box each, the marked checked, the fixed disabled
	sel = url.Values{presets.SelectedEventParamName: {"pickNotes"}, presets.ParamSelectMany: {"1"},
		presets.ParamSelectedIds: {"1"}, presets.ParamSelectedDisabledIds: {"3"}}
	body = fire(actions.OpenListingDialogForSelection, sel)
	if !strings.Contains(body, "v-checkbox-btn") || !strings.Contains(body, "selected_ids") {
		t.Fatalf("opened to choose several: %.800s", body)
	}
	// no handler that begins as a function called at once: Vue takes it for
	// the handler, and calls it as it draws — the marks changed, the dialog
	// drawn again, forever
	if strings.Contains(body, ")(true)") || strings.Contains(body, ")(false)") || strings.Contains(body, "(($event) =>") {
		t.Error("a handler of the list called as it is drawn")
	}
	// select all, as the table: the page's free ones (not the fixed 3) —
	// some marked, indeterminate, marked all —; all marked, unmarked
	if !strings.Contains(body, "data-listing-select-all") || !strings.Contains(body, "Select all") ||
		!strings.Contains(body, `{value: ["2"], add: true, remove: false}`) || !strings.Contains(body, ":indeterminate='true'") {
		t.Errorf("opened to choose several: no select all of the page\n%.600s", body[max(0, strings.Index(body, "data-listing-select-all")-600):])
	}
	sel.Set(presets.ParamSelectedIds, "1,2")
	if body = fire(actions.OpenListingDialogForSelection, sel); !strings.Contains(body, `{value: ["2","1"], add: false, remove: true}`) {
		t.Error("all marked: select all does not unmark them")
	}
	// marked twice (a page marked all again): each once, counted once
	sel.Set(presets.ParamSelectedIds, "1,2,1,2")
	if body = fire(actions.OpenListingDialogForSelection, sel); !strings.Contains(body, "Selected (2)") {
		t.Error("the marked twice: counted twice")
	}
	// all fixed: none to mark
	sel.Set(presets.ParamSelectedDisabledIds, "1,2,3")
	if body = fire(actions.OpenListingDialogForSelection, sel); strings.Contains(body, "data-listing-select-all") {
		t.Error("all fixed: a select all")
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

// The marked of a selection put in order (selectOrderable=1): their tab a
// list dragged, in the order given (not the listing's), all of them (no
// pages); a drop gives the marks in the new order, a removal unmarks one;
// the dialog on the whole screen of a phone.
func TestListingSelectedOrder(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:selorder_%d?mode=memory&cache=shared", atomic.AddInt64(&selSeq, 1))), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&SelNote{}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 30; i++ {
		db.Create(&SelNote{ID: uint(i), Name: fmt.Sprintf("zz-%02d", i)})
	}
	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.Permission(perm.New().AllowAll())
	p.DataOperator(gorm2op.DataOperator(db))
	nm := p.Model(&SelNote{}).URIName("notes")
	nm.Listing("ID", "Name").PerPage(10)

	fire := func(event string, q url.Values) string {
		t.Helper()
		r := multipartestutils.NewMultipartBuilder().PageURL("/admin/notes?" + q.Encode()).EventFunc(event).BuildEventFuncRequest()
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", event, w.Code, w.Body.String())
		}
		return html.UnescapeString(strings.NewReplacer("\\u003c", "<", "\\u003e", ">", "\\u0026", "&", "\\u0027", "'", `\"`, `"`).Replace(w.Body.String()))
	}
	// 25 marked, in an order of their own (the last first)
	var ids []string
	for i := 25; i >= 1; i-- {
		ids = append(ids, fmt.Sprint(i))
	}
	sel := url.Values{presets.SelectedEventParamName: {"pick"}, presets.ParamSelectMany: {"1"},
		presets.ParamSelectOrderable: {"1"}, presets.ParamSelectedView: {"1"}, presets.ParamSelectedIds: {strings.Join(ids, ",")}}
	body := fire(actions.OpenListingDialogForSelection, sel)
	i := strings.Index(body, "data-listing-selection-order")
	if i < 0 {
		t.Fatalf("the marked put in order: no list dragged\n%.600s", body)
	}
	// its attributes (the items, the drop) before the mark
	start := strings.LastIndex(body[:i], "vx-sortable-list")
	if start < 0 {
		t.Fatalf("no vx-sortable-list\n%.600s", body[max(0, i-600):i])
	}
	// its attributes and its item's slot (the removal)
	list := body[start:min(len(body), i+3000)]
	// in the order given, all 25 (no page of 10)
	if a, b := strings.Index(list, `"zz-25"`), strings.Index(list, `"zz-01"`); a < 0 || b < 0 || a > b || !strings.Contains(list, `"zz-13"`) {
		t.Errorf("the order given, all of them: %.600s", list)
	}
	if !strings.Contains(list, "$event.join(',')") || !strings.Contains(list, "remove: true") {
		t.Error("a drop (the marks in its order), a removal (unmarked): not there")
	}
	// on a phone, the whole screen: a vx-dialog (fullscreenOnMobile, by
	// default), not turned off
	if !strings.Contains(body, "<vx-dialog") || strings.Contains(body, "fullscreen-on-mobile") {
		t.Error("the dialog of the selection not on the whole screen of a phone")
	}
	// all of them on one page: no pagination to turn
	if strings.Contains(body, "Rows per page") {
		t.Error("the marked put in order: a pagination")
	}
	// not put in order: the marked in the order of the listing (its view),
	// paged
	sel.Del(presets.ParamSelectOrderable)
	if body = fire(actions.OpenListingDialogForSelection, sel); strings.Contains(body, "data-listing-selection-order") {
		t.Error("not put in order: a list dragged")
	}
	if !strings.Contains(body, "Rows per page") {
		t.Error("not put in order: no pagination")
	}
}
