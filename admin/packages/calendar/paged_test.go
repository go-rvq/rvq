package calendar

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
)

func paged(a *layersApp) {
	a.b.Levels(Month, Week, Day, Year, List, Table).Dates("DueAt", "Starts")
	a.mb.Listing("Title", "Amount").FilterDataFunc(func(ctx *web.EventContext) vuetifyx.FilterData {
		return vuetifyx.FilterData{
			{Key: "owner", ItemType: vuetifyx.ItemTypeSelect, SQLCondition: "owner {op} ?",
				Options: []*vuetifyx.SelectItem{{Text: "Ana", Value: "ana"}, {Text: "Bob", Value: "bob"}}},
			{Key: "title", ItemType: vuetifyx.ItemTypeString, SQLCondition: "title {op} ?"},
		}
	}).FilterTabsFunc(func(ctx *web.EventContext) []*presets.FilterTab {
		return []*presets.FilterTab{{ID: "all", Label: "All"}, {ID: "bobs", Label: "Bob's", Query: map[string][]string{"owner": {"bob"}}}}
	})
}

// The records of two listings in one list, in the order of their dates, by
// pages: none twice, none left out, whatever the layers of each page.
func TestListPages(t *testing.T) {
	a := newLayersApp(t, paged)
	var want []string
	day := at("2026-12-20 08:00")
	for i := 1; i <= 60; i++ {
		d := day.Add(time.Duration(i) * 7 * time.Hour)
		if i%3 == 0 {
			a.db.Create(&calMeeting{ID: uint(i), Title: fmt.Sprint("m", i), At: d})
		} else {
			o := "ana"
			if i%2 == 0 {
				o = "bob"
			}
			a.db.Create(&calTask{ID: uint(i), TeamID: 1, Title: fmt.Sprint("t", i), DueAt: d, Amount: -1, Currency: "BRL", Owner: o})
		}
		want = append(want, fmt.Sprint(i))
	}
	page := func(n int, choice string) string {
		return a.draw(List, "2027-01-12", choice, paramPage, fmt.Sprint(n))
	}
	var got []string
	for n := 1; n <= 3; n++ {
		p := page(n, "+bob")
		got = append(got, records(p)...)
		has(t, "its title", p, []string{"1–25 of 60", "26–50 of 60", "51–60 of 60"}[n-1])
	}
	if !slices.Equal(got, want) {
		t.Errorf("the pages: %v", got)
	}
	// past the last: the last
	if r := records(page(9, "+bob")); len(r) != 10 {
		t.Errorf("past the last: %v", r)
	}
	// of no page: the one of the day; of the days after all, the first
	has(t, "of the day", a.draw(List, "2026-12-29", "+bob"), "26–50 of 60")
	has(t, "after all", a.draw(List, "2028-01-01", "+bob"), "1–25 of 60")
	// where another level goes on from: the first seen
	has(t, "to the month", page(3, "+bob"), `query("cal_level", "month").query("cal_date", "2027-01-04")`)
	// a page drawn again is the same one
	if p := page(2, "+bob"); !strings.Contains(p, `query("cal_page", "2")`) && !strings.Contains(p, `query("cal_page", 2)`) {
		t.Error("drawn again: of no page")
	}
	// of several, no total summed; each in the list of the layers
	p := page(1, "+bob")
	has(t, "each", p, "data-calendar-layer-count='20'", "data-calendar-of='meet'", "data-calendar-of='ana'", "data-calendar-list-day='2026-12-20'")
	has(t, "nothing", a.draw(List, "2027-01-12", "-ana,-meet"), "data-calendar-empty")

	// the limits of a layer are of its list too
	a.layers[0].Source.To = Date(2026, 12, 25)
	for _, id := range records(a.draw(List, "2027-01-12", "-meet", paramPage, "1")) {
		if n := 0; func() bool { _, _ = fmt.Sscan(id, &n); return n > 14 }() {
			t.Errorf("out of the limits: %s", id)
		}
	}
}

// A table has the columns of the listing: of layers of one alone.
func TestTable(t *testing.T) {
	a := newLayersApp(t, paged)
	a.fill()
	a.layers[0].Source.Mark = func(*Context, any) Mark { return Mark{} }
	p := a.draw(Table, "2027-01-12", "+bob,-meet")
	has(t, "the table", p, "data-calendar-level='table'", "<th scope='col'><span v-pre>Title", "Amount", "data-calendar-record='1'",
		"data-calendar-record='3'", "data-do='1'", "data-calendar-open='1'", "data-calendar-mark='1'", "data-calendar-of='bob'")
	if r := records(p); !slices.Equal(r, []string{"1", "3", "2"}) {
		t.Errorf("its records: %v", r)
	}
	// of two listings: the list, and why
	p = a.draw(Table, "2027-01-12", "")
	has(t, "of two listings", p, "data-calendar-level='list'", "A table is of one listing")
}

// A filter of the listing as its address has it: its conditions, its tab; one
// it does not have is never ignored.
func TestSourceFilter(t *testing.T) {
	a := newLayersApp(t, paged)
	a.fill()
	show := func(filter string) string {
		a.layers = []*Layer{{ID: "one", Source: a.src(nil)}, {ID: "meet", Calendar: a.meetings}}
		a.layers[0].Source.Filter = filter
		return a.draw(Day, "2027-01-12", "-meet")
	}
	for filter, want := range map[string][]string{
		"":                       {"1", "3", "2"},
		"f_owner=bob":            {"3"},
		"active_filter_tab=bobs": {"3"},
		"active_filter_tab=all":  {"1", "3", "2"},
		"f_title.ilike=ent&keyword=ignored&page=4": {"1"},
	} {
		if strings.Contains(filter, "ilike") && a.db.Dialector.Name() == "sqlite" {
			continue // (it has no ILIKE)
		}
		if r := records(show(filter)); !slices.Equal(r, want) {
			t.Errorf("%q: %v", filter, r)
		}
	}
	for _, filter := range []string{"f_gone=1", "active_filter_tab=gone", "f_owner=carl", "f_gone.in=1&f_owner=ana"} {
		p := show(filter)
		has(t, filter, p, "data-calendar-layer-error='one'")
		if r := records(p); len(r) > 0 {
			t.Errorf("%q: shown without it: %v", filter, r)
		}
	}
	f, err := a.mb.Listing().FilterOf(&web.EventContext{R: newRequest()}, "f_gone=1&f_owner=ana&active_filter_tab=x", a.team)
	if err != nil || !slices.Equal(f.Unknown, []string{"active_filter_tab", "gone"}) || !f.Data[0].Selected {
		t.Errorf("the filter: %+v, %v", f, err)
	}
}

// What the calendar says for all its sources, and a source of its own.
func TestDefaultsOfTheBuilder(t *testing.T) {
	a := newLayersApp(t, func(a *layersApp) {
		a.b.Mark(func(*Context, any) Mark { return Mark{Reason: "of the calendar"} }).
			SelectionBar(func(*Context) h.HTMLComponent { return h.Div().Attr("data-bar", "calendar") })
	})
	a.fill()
	p := a.show("w", Day, "2027-01-12", nil)
	has(t, "a source", p, "of the calendar", "data-bar='calendar'")
	a.source.Mark = func(*Context, any) Mark { return Mark{Reason: "of the source"} }
	p = a.show("w", Day, "2027-01-12", nil)
	has(t, "its own", p, "of the source")
	hasNot(t, "its own", p, "of the calendar", "data-bar")
	has(t, "a layer", a.draw(Day, "2027-01-12", "-meet"), "of the calendar", "data-bar='calendar'")
	if got := a.b.DateFields(); !slices.Equal(got, []string{"DueAt"}) {
		t.Errorf("its dates: %v", got)
	}
	if Of(a.mb) != a.b || Of(a.mb.Parent()) != nil {
		t.Error("the calendar of a model")
	}
}

// One layer alone is not a list; one with a problem is said, never read.
func TestLayerAloneAndProblem(t *testing.T) {
	a := newLayersApp(t)
	a.fill()
	a.layers = []*Layer{{ID: "one", Off: true, Source: a.src(nil)}}
	p := a.draw(Day, "2027-01-12", "-one")
	hasNot(t, "alone", p, "data-calendar-layers")
	if len(records(p)) == 0 {
		t.Error("alone: turned off")
	}
	a.layers = []*Layer{{ID: "one", Label: "Gone", Problem: "its filter is gone <b>", Source: a.src(nil)}, {ID: "meet", Calendar: a.meetings}}
	a.searches = nil
	p = a.draw(Day, "2027-01-12", "")
	has(t, "a problem", p, "data-calendar-problem='one'", "Gone: its filter is gone")
	if len(a.searches) != 0 {
		t.Error("a problem: read")
	}
}
