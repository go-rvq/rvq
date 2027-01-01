package dashcal

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/google/uuid"
)

const chartID = "general/calendar-chart~months"

// series are the values of each connection of the chart drawn, by its id.
func series(s string) map[string]string {
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`"values":\s*\[([^\]]*)\],\s*"id":\s*"([^"]*)"`).FindAllStringSubmatch(strings.ReplaceAll(s, `\`, ""), -1) {
		out[m[2]] = strings.Join(strings.Fields(m[1]), "")
	}
	return out
}

func sameSeries(t *testing.T, name, body string, want map[string]string) {
	t.Helper()
	got := series(body)
	if len(got) != len(want) {
		t.Errorf("%s: %v, not %v in %.3000s", name, got, want, body)
		return
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %s: %q, not %q", name, k, got[k], v)
		}
	}
}

func (a *app) openStep(u uuid.UUID, ref url.Values, from, to, place string) string {
	q := url.Values{paramArgs: {ref.Encode()}, paramFrom: {from}, paramTo: {to}}
	if place != "" {
		q.Set(paramPlace, place)
	}
	return a.event(u, a.chart.Model().Info().ListingHref(), eventOpen, q, nil)
}

// The chart of a panel of a team: of each connection, what its records sum in
// each month — the calendar's of that month —, of that team alone.
func TestChartOfThePanel(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	a.db.Create([]dcTask{{5, 1, "Next", at("2027-02-01 00:00"), nil, "open"}, {6, 1, "Before", at("2026-12-31 23:59"), nil, "open"}})
	p := a.load(ana, "/admin/teams/1/painel", "team", chartID)
	sameSeries(t, "a team", p, map[string]string{"tasks": "-1.5,-3,-1.5", "done": "0,2,0", "meetings": "0,1,0"})
	has(t, "it", p, `:mark='1'`, "mark-label='today'", "total='Total'", "Dec 26", "January 2027", "storage-key='rvq.chart:"+ana.String())
	hasNot(t, "in the browser", p, "f_status", "status=open")
	sameSeries(t, "another team", a.load(ana, "/admin/teams/2/painel", "team", chartID), map[string]string{"tasks": "0,-1.5,0", "done": "0,0,0", "meetings": "0,1,0"})

	// a step opened: the calendar of its days
	ref := url.Values{"panel": {"team"}, "panel_record": {"1"}, "widget": {chartID}}
	p = a.openStep(ana, ref, "2027-01-01", "2027-02-01", "")
	equal(t, "its records", records(p), "done:2", "meetings:1", "tasks:1", "tasks:4")
	has(t, "its title", p, "January 2027", "data-dashcal-close")
	hasNot(t, "its place alone", p, "data-dashcal-by-place", "data-dashcal-back")
	// and the events of that calendar are of the same days
	args := url.Values{paramFrom: {"2027-01-01"}, paramTo: {"2027-02-01"}}
	for k, v := range ref {
		args[k] = v
	}
	ev := func(args url.Values) string {
		return a.event(ana, a.chart.Model().Info().ListingHref(), calendar.Event, url.Values{
			"cal_id": {"w1"}, "cal_source": {source}, "cal_args": {args.Encode()}, "cal_level": {"list"}, "cal_date": {""}}, nil)
	}
	equal(t, "its event", records(ev(args)), "done:2", "meetings:1", "tasks:1", "tasks:4")

	// what the browser sends is checked
	args.Set(paramTo, "2026-01-01")
	has(t, "days out of order", ev(args), "data-calendar-error")
	for name, bad := range map[string]url.Values{
		"a team not the user's": {"panel": {"team"}, "panel_record": {"3"}, "widget": {chartID}},
		"another widget":        {"panel": {"team"}, "panel_record": {"1"}, "widget": {week}},
		"none":                  {},
	} {
		p := a.openStep(ana, bad, "2027-01-01", "2027-02-01", "")
		hasNot(t, name, p, "data-dashcal-detail")
		equal(t, name, records(p))
	}
	hasNot(t, "no days", a.openStep(ana, ref, "x", "2027-02-01", ""), "data-dashcal-detail")

	// who may not list a listing does not see it
	a.denied["nomeetings"] = true
	p = a.load(ana, "/admin/teams/1/painel", "team", chartID)
	sameSeries(t, "no meetings", p, map[string]string{"tasks": "-1.5,-3,-1.5", "done": "0,2,0"})
	hasNot(t, "no meetings", p, "Talks")
}

// A connection of all the records above its listing adds up those the user
// may list; a step, first what each one has.
func TestChartOfAll(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	a.db.Create([]dcTask{{7, 3, "Of a closed team", at("2027-01-05 00:00"), nil, "open"}})
	form := func(extra url.Values) string {
		return a.chartForm(ana, actions.Create, all(
			url.Values{"Title": {"All"}, "By": {"month"}, "Before": {"1"}, "After": {"0"}, "Shape": {"bars"}, "Total": {"true"}, "Connections": {"a"}},
			conn("a", "Listing", "teams.tasks", "All", "true", "Name", "To do", "Filter", "f_status=open", "Tab", "", "On", "true"), extra))
	}
	made := form(nil)
	var rows []Chart
	a.db.Find(&rows)
	if len(rows) != 1 || !rows[0].Connections[0].All || !rows[0].Total || rows[0].Before != 1 || rows[0].Shape != Bars {
		t.Fatalf("made: %+v: %.3000s", rows, made)
	}
	id := "general/calendar-chart~" + rows[0].ID.String()
	ref := url.Values{"panel": {"home"}, "widget": {id}}
	sameSeries(t, "of every team", a.load(ana, "/admin", "home", id), map[string]string{"a": "0,-4.5"})

	p := a.openStep(ana, ref, "2027-01-01", "2027-02-01", "")
	has(t, "by team", p, "data-dashcal-by-place='2'", "data-dashcal-place='teams:1'", "data-dashcal-place='teams:2'", "Blue", "Red", "-3.0", "-1.5", "-4.5")
	hasNot(t, "by team", p, "Old", "teams:3")
	p = a.openStep(ana, ref, "2027-01-01", "2027-02-01", "teams:2")
	equal(t, "of a team", records(p), "a:3")
	has(t, "of a team", p, "January 2027 · Red", "data-dashcal-back")
	hasNot(t, "a team not theirs", a.openStep(ana, ref, "2027-01-01", "2027-02-01", "teams:3"), "data-dashcal-detail")

	// of those chosen: as the form sends them
	made = form(url.Values{"OnlyAsked": {"1"}, "Only[0]": {"2"}, "Only[1]": {"1"}})
	var chosen Chart
	if a.db.Where("only_records <> ''").Limit(1).Find(&chosen); chosen.Only != "2,1" {
		t.Errorf("those chosen: %q: %.2000s", chosen.Only, made)
	}
	a.db.Model(&Chart{}).Where("id = ?", rows[0].ID).Update("only_records", "2")
	p = a.load(ana, "/admin", "home", id)
	sameSeries(t, "only of one", p, map[string]string{"a": "0,-1.5"})
	equal(t, "only of one", records(a.openStep(ana, ref, "2027-01-01", "2027-02-01", "")), "a:3")
	a.db.Model(&Chart{}).Where("id = ?", rows[0].ID).Update("only_records", "3")
	has(t, "only of one not theirs", a.load(ana, "/admin", "home", id), "data-dashboard-empty")

	// no right over the teams: nothing
	a.denied["noteams"] = true
	hasNot(t, "no right", a.load(ana, "/admin", "home", id), "To do")
}

func (a *app) chartForm(u uuid.UUID, event string, fields url.Values) string {
	return a.event(u, a.chart.Model().Info().ListingHref(), event, url.Values{"panel": {"home"}, "overlay": {actions.RightDrawer.String()}}, fields)
}

// The form asks how it is drawn, and a connection of a listing under another
// whether it is of all of them; what is not good is not saved.
func TestChartForm(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	has(t, "a new one", a.chartForm(ana, actions.New, nil), "New Chart", "data-dashcal-by", "data-dashcal-shape", "data-dashcal-total", "Connected listings")
	ev := func(op string, fields url.Values) string {
		return a.event(ana, a.chart.Model().Info().ListingHref(), eventForm,
			url.Values{"panel": {"home"}, "overlay": {actions.RightDrawer.String()}, paramOp: {op}, paramConn: {"a"}}, fields)
	}
	one := all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks"))
	p := ev(opListing, one)
	has(t, "a nested listing", p, "Teams: all of them, added up", "data-dashcal-parent='a-0'")
	hasNot(t, "a nested listing", p, "data-dashcal-only")
	p = ev(opAll, all(one, conn("a", "All", "true")))
	has(t, "of all of them", p, "data-dashcal-only='teams'", "data-dashcal-filters='a'")
	hasNot(t, "of all of them", p, "data-dashcal-parent=")

	for name, c := range map[string]struct {
		fields url.Values
		want   string
	}{
		"none":           {url.Values{"By": {"month"}, "Connections": {""}}, "No listing is connected"},
		"no team":        {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks")), "Team: choose the record."},
		"too many steps": {all(url.Values{"By": {"day"}, "Before": {"100"}, "After": {"100"}, "Connections": {"a"}}, conn("a", "Listing", "meetings")), "no more than 120"},
		"a filter":       {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks", "All", "true", "Filter", "f_status=other")), "chosen filters"},
	} {
		has(t, name, a.chartForm(ana, actions.Create, c.fields), c.want)
		var n int64
		if a.db.Model(&Chart{}).Count(&n); n != 0 {
			t.Errorf("%s: saved", name)
			a.db.Where("1 = 1").Delete(&Chart{})
		}
	}
}

// The steps around today, and around where the chart was moved to.
func TestChartDays(t *testing.T) {
	a := newApp(t)
	cal := calendar.Of(a.p.GetModelByID("meetings"))
	ctx := &web.EventContext{R: request()}
	for _, c := range []struct{ by, state, want string }{
		// the step it is at, that of today, the first day and the one after the last
		{"", "", "3 3 2026-10-01 2027-08-01"},
		{"month", "", "1 1 2026-12-01 2027-03-01"},
		{"week", "", "1 1 2027-01-03 2027-01-24"},
		{"day", "", "1 1 2027-01-11 2027-01-14"},
		{"year", "", "1 1 2026-01-01 2029-01-01"},
		{"halves:1", "", "1 1 2026-12-16 2027-02-01"},
		// counted from January of this year
		{"months:2", "", "1 1 2026-11-01 2027-05-01"},
		{"months:24", "", "1 1 2025-01-01 2031-01-01"},
		// moved: a step, more than those shown, the day it begins at
		{"month", "~1", "1 0 2027-01-01 2027-04-01"},
		{"month", "~-5", "1 -1 2026-07-01 2026-10-01"},
		{"months:24", "2026-05-10", "1 1 2024-01-01 2030-01-01"},
		{"months:24", "2026-05-10~1", "1 0 2026-01-01 2032-01-01"},
		{"month", "nothing", "1 1 2026-12-01 2027-03-01"},
	} {
		days, at, today := (&Chart{By: c.by, Before: 1, After: 1}).withDefaults().days(ctx, cal, movedOf(c.state))
		if got := fmt.Sprint(at, " ", today, " ", days[0].Format(time.DateOnly), " ", days[len(days)-1].Format(time.DateOnly)); got != c.want {
			t.Errorf("%q %q: %s, not %s", c.by, c.state, got, c.want)
		}
	}
}

func measured(c *calendar.Builder) *calendar.Builder {
	return c.TotalBase("status", "status").
		Measure("SUM(CASE WHEN status = 'open' THEN -1.5 ELSE 2 END)", func(*web.EventContext, string) calendar.Unit {
			return calendar.Unit{Number: vuetifyx.VXChartNumber{Decimals: 1}}
		})
}

func chartOfTeam() *Chart {
	return &Chart{By: string(calendar.Month), Before: 1, After: 1, Total: true, Connections: Connections{
		{ID: "tasks", Listing: "teams.tasks", Name: "To do", Filter: "f_status=open"},
		{ID: "done", Listing: "teams.tasks", Name: "Done", Filter: "f_status=done"},
		{ID: "meetings", Listing: "meetings", Name: "Talks"},
	}}
}

var _ dashboard.Instance = (*Chart)(nil)

// The page of a group shows the widgets of its templates too: the program's,
// in their order, as the user configured them.
func TestInstancesInTheGroupPage(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	page := func(u uuid.UUID) string { return a.do(u, httptest.NewRequest("GET", "/admin/teams/1/area", nil)) }
	p := page(ana)
	has(t, "the page", p, "data-dashboard-widget='"+week+"'", "data-dashboard-widget='"+chartID+"'")
	if strings.Index(p, "data-dashboard-widget='"+chartID+"'") > strings.Index(p, "data-dashboard-widget='"+week+"'") {
		t.Error("the chart is of an order before the calendar's")
	}
	a.form(ana, actions.Create, "team", "1", url.Values{"registered": {"week"}}, all(
		url.Values{"Title": {"My week"}, "Level": {"day"}, "Connections": {"m"}}, conn("m", "Listing", "meetings", "On", "true")))
	has(t, "ana's", page(ana), "My week")
	hasNot(t, "another's", page(uuid.New()), "My week")
}
