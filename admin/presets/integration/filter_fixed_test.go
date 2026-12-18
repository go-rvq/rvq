package integration_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type FXNote struct {
	ID   uint
	Name string
	Kind string
}

var fxSeq int64

// A filter fixed by the URL of a listing (f_!key locked, f_!!key hidden):
// applied over the user's value of its key and over the tab's; locked in the
// filter bar, or out of it. A tab fixed (!id): its tab alone, not clicked;
// hidden (!!id), no tabs.
func TestFilterFixed(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:filterfixed_%d?mode=memory&cache=shared", atomic.AddInt64(&fxSeq, 1))), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&FXNote{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&[]FXNote{{Name: "zz-text-note", Kind: "text"}, {Name: "zz-system-note", Kind: "system"}})

	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.Permission(perm.New().AllowAll())
	p.DataOperator(gorm2op.DataOperator(db))
	l := p.Model(&FXNote{}).URIName("notes").Listing("ID", "Name")
	l.FilterDataFunc(func(ctx *web.EventContext) vx.FilterData {
		return []*vx.FilterItem{{Key: "kind", Label: "Kind", ItemType: vx.ItemTypeString, SQLCondition: `kind %s ?`}}
	})
	l.FilterTabsFunc(func(ctx *web.EventContext) []*presets.FilterTab {
		return []*presets.FilterTab{
			{ID: "all", Label: "AllTab"},
			{ID: "texts", Label: "TextsTab", Query: url.Values{"kind": {"text"}}},
		}
	})

	get := func(query string) string {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/notes?"+query, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: %d", query, w.Code)
		}
		// the page in a JSON string: its quotes escaped
		return strings.NewReplacer("&#34;", `"`, `\"`, `"`, "&#39;", "'").Replace(w.Body.String())
	}
	only := func(body, name string) bool {
		return strings.Contains(body, name) && !strings.Contains(body, map[string]string{"zz-text-note": "zz-system-note", "zz-system-note": "zz-text-note"}[name])
	}

	// locked: over the user's value; in the bar, locked
	body := get(url.Values{"f_!kind": {"system"}, "f_kind": {"text"}}.Encode())
	if !only(body, "zz-system-note") {
		t.Error("locked: not the fixed value")
	}
	if !strings.Contains(body, `"locked":true`) || !strings.Contains(body, `"key":"f_kind"`) {
		t.Error("locked: not locked in the bar")
	}
	// hidden: applied, out of the bar
	body = get(url.Values{"f_!!kind": {"system"}}.Encode())
	if !only(body, "zz-system-note") {
		t.Error("hidden: not applied")
	}
	if strings.Contains(body, `"key":"f_kind"`) {
		t.Error("hidden: in the bar")
	}
	// over the tab's
	if body = get(url.Values{"active_filter_tab": {"texts"}, "f_!!kind": {"system"}}.Encode()); !only(body, "zz-system-note") {
		t.Error("the fixed over the tab's: not the fixed")
	}
	// the tab fixed: its own alone, not clicked
	body = get(url.Values{"active_filter_tab": {"!texts"}}.Encode())
	if !only(body, "zz-text-note") || !strings.Contains(body, "TextsTab") || strings.Contains(body, "AllTab") {
		t.Error("the tab fixed: not its tab alone")
	}
	// the button of the bar: the count of the filters it shows applied (the
	// bar closed) — a hidden one not counted, none no count
	if body = get(url.Values{"f_kind": {"system"}}.Encode()); !strings.Contains(body, `data-listing-filters-count='1'`) {
		t.Error("a filter applied: no count on the button")
	}
	if body = get(""); strings.Contains(body, "data-listing-filters-count") || !strings.Contains(body, "data-listing-filters-toggle") {
		t.Error("no filter: a count, or no button")
	}
	if body = get(url.Values{"f_!!kind": {"system"}}.Encode()); strings.Contains(body, "data-listing-filters-count") {
		t.Error("a hidden filter counted")
	}
	// hidden: no tabs
	body = get(url.Values{"active_filter_tab": {"!!texts"}}.Encode())
	if !only(body, "zz-text-note") || strings.Contains(body, "TextsTab") || strings.Contains(body, "AllTab") {
		t.Error("the tab hidden: tabs shown")
	}
}
