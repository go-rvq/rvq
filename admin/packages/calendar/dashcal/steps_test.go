package dashcal

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/packages/calendar/steps"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/google/uuid"
)

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestStep(t *testing.T) {
	ctx := request().Context()
	for _, c := range []struct {
		step     Step
		day      string
		base, by int
		from, to string
		name     string
	}{
		{Step{N: 1, Unit: Days}, "2027-02-10", 2027, 0, "2027-02-10", "2027-02-11", "Feb 10, 2027"},
		{Step{N: 10, Unit: Days}, "2027-05-10", 2027, 0, "2027-05-01", "2027-05-11", "May 1–10, 2027"},
		{Step{N: 10, Unit: Days}, "2027-05-10", 2027, -1, "2027-04-21", "2027-05-01", "Apr 21–30, 2027"},
		{Step{N: 10, Unit: Days}, "2026-12-31", 2027, 0, "2026-12-22", "2027-01-01", "Dec 22–31, 2026"},
		// a leap year, and the next: never counted again
		{Step{N: 60, Unit: Days}, "2028-03-01", 2028, 0, "2028-03-01", "2028-04-30", "Mar 1 – Apr 29, 2028"},
		{Step{N: 366, Unit: Days}, "2029-01-01", 2028, 0, "2029-01-01", "2030-01-02", "Jan 1, 2029 – Jan 1, 2030"},
		// from the week of January 1, 2027, a Friday
		{Step{N: 1, Unit: Weeks}, "2027-01-01", 2027, 0, "2026-12-27", "2027-01-03", "Dec 27, 2026 – Jan 2, 2027"},
		{Step{N: 1, Unit: Weeks}, "2027-05-10", 2027, 1, "2027-05-16", "2027-05-23", "May 16–22, 2027"},
		{Step{N: 2, Unit: Weeks}, "2027-05-10", 2027, 0, "2027-05-02", "2027-05-16", "May 2–15, 2027"},
		{Step{N: 2, Unit: Weeks}, "2026-12-26", 2027, 0, "2026-12-13", "2026-12-27", "Dec 13–26, 2026"},
		// halves of a month
		{Step{N: 1, Unit: Halves}, "2027-05-15", 2027, 0, "2027-05-01", "2027-05-16", "May 1–15, 2027"},
		{Step{N: 1, Unit: Halves}, "2027-02-16", 2027, 0, "2027-02-16", "2027-03-01", "Feb 16–28, 2027"},
		{Step{N: 1, Unit: Halves}, "2028-02-29", 2028, 0, "2028-02-16", "2028-03-01", "Feb 16–29, 2028"},
		{Step{N: 1, Unit: Halves}, "2027-01-01", 2027, -1, "2026-12-16", "2027-01-01", "Dec 16–31, 2026"},
		{Step{N: 3, Unit: Halves}, "2027-01-20", 2027, 1, "2027-02-16", "2027-04-01", "Feb 16 – Mar 31, 2027"},
		{Step{N: 3, Unit: Halves}, "2026-12-31", 2027, 0, "2026-11-16", "2027-01-01", "Nov 16 – Dec 31, 2026"},
		{Step{N: 1, Unit: Months}, "2027-02-10", 2027, 0, "2027-02-01", "2027-03-01", "Feb 27"},
		{Step{N: 2, Unit: Months}, "2027-02-10", 2027, 0, "2027-01-01", "2027-03-01", "Jan–Feb 2027"},
		{Step{N: 3, Unit: Months}, "2027-01-01", 2027, -1, "2026-10-01", "2027-01-01", "Oct–Dec 2026"},
		{Step{N: 12, Unit: Months}, "2027-08-01", 2027, 0, "2027-01-01", "2028-01-01", "2027"},
		{Step{N: 24, Unit: Months}, "2027-08-01", 2027, 0, "2027-01-01", "2029-01-01", "2027–2028"},
		{Step{N: 24, Unit: Months}, "2027-08-01", 2026, 0, "2026-01-01", "2028-01-01", "2026–2027"},
		{Step{N: 24, Unit: Months}, "2027-08-01", 2027, -1, "2025-01-01", "2027-01-01", "2025–2026"},
		// that divide no year
		{Step{N: 5, Unit: Months}, "2027-05-10", 2027, 0, "2027-01-01", "2027-06-01", "Jan–May 2027"},
		{Step{N: 5, Unit: Months}, "2027-05-10", 2027, 2, "2027-11-01", "2028-04-01", "Nov 2027 – Mar 2028"},
		{Step{N: 5, Unit: Months}, "2027-05-10", 2027, -1, "2026-08-01", "2027-01-01", "Aug–Dec 2026"},
	} {
		from := c.step.At(day(c.day), c.by, c.base, time.Sunday)
		if got, to, name := from.Format(time.DateOnly), c.step.End(from).Format(time.DateOnly), StepName(ctx, c.step, from); got != c.from || to != c.to || name != c.name {
			t.Errorf("%+v: %s %s %q", c, got, to, name)
		}
	}
	// each step begins where the one before it ends, whatever the base
	for _, u := range steps.Units {
		for _, n := range []int{1, 2, 3, 5, 7, u.Max()} {
			s := Step{N: n, Unit: u}
			for by := -60; by < 60; by++ {
				if from := s.At(day("2027-03-17"), by, 2024, time.Monday); !s.End(from).Equal(s.At(day("2027-03-17"), by+1, 2024, time.Monday)) {
					t.Fatalf("%+v %d: ends %s", s, by, s.End(from))
				}
			}
			if at, d := s.At(day("2027-03-17"), 0, 2024, time.Monday), day("2027-03-17"); at.After(d) || !s.End(at).After(d) {
				t.Errorf("%+v: the day is not in %s", s, at)
			}
		}
	}
	for by, want := range map[string]Step{"day": {N: 1, Unit: Days}, "week": {N: 1, Unit: Weeks}, "month": {N: 1, Unit: Months}, "year": {N: 12, Unit: Months}, "halves:1": {N: 1, Unit: Halves}, "months:600": {N: 600, Unit: Months}} {
		if got, ok := steps.Of(by); !ok || got != want {
			t.Errorf("%q: %+v", by, got)
		}
		if s, ok := steps.Of(want.By()); !ok || s != want || len(want.By()) > 10 {
			t.Errorf("%+v: kept as %q", want, want.By())
		}
	}
	for _, by := range []string{"", "list", "months", "months:0", "months:-1", "months:x", "months:601", "days:367", "weeks:54", "halves:25", "ages:1"} {
		if s, ok := steps.Of(by); ok {
			t.Errorf("%q: %+v", by, s)
		}
	}
}

// The steps to choose are those of the application, of the panel the chart is
// configured in, named as it names them.
func TestStepsOfTheApplication(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	has(t, "the ones of every chart", a.chartForm(ana, actions.New, nil), "Fortnight", "Two months", "Quarter", "Half-year")
	var panel string
	a.steps = func(ctx *web.EventContext) []NamedStep {
		panel = dashboard.ScopeOf(ctx).Panel
		return []NamedStep{{Step: Step{N: 1, Unit: Months}, Name: "Monthly"}, {Step: Step{N: 3, Unit: Months}, Name: "Quarterly"}, {Step: Step{N: 24, Unit: Months}, Name: "Biennial"}, {Step: Step{N: 24, Unit: Months}, Name: "Again"}, {Step: Step{N: 9999, Unit: Months}, Name: "Too long"}}
	}
	p := a.chartForm(ana, actions.New, nil)
	has(t, "its steps", p, "Monthly", "Quarterly", "Biennial", "months:24")
	hasNot(t, "its steps", p, "Fortnight", "Again", "Too long")
	if panel != "home" {
		t.Errorf("of the panel %q", panel)
	}

	fields := func(by string) url.Values {
		return all(url.Values{"Title": {by}, "By": {by}, "Before": {"1"}, "After": {"0"}, "Shape": {"bars"}, "Connections": {"a"}},
			conn("a", "Listing", "teams.tasks", "All", "true", "Filter", "f_status=open"))
	}
	a.db.Create([]dcTask{{5, 1, "Before", at("2026-10-01 00:00"), nil, "open"}, {6, 1, "Long before", at("2024-12-31 23:59"), nil, "open"},
		{7, 1, "End of the quarter", at("2027-03-31 23:59"), nil, "open"}})
	for by, want := range map[string][3]string{
		"months:3":  {"-1.5,-6", "Jan–Mar 2027", "2027-01-01"},
		"months:24": {"-1.5,-6", "2027–2028", "2027-01-01"},
	} {
		a.chartForm(ana, actions.Create, fields(by))
		var c Chart
		if a.db.Where("by = ?", by).Limit(1).Find(&c); c.By != by {
			t.Fatalf("%s: not saved", by)
		}
		id := "general/calendar-chart~" + c.ID.String()
		p := a.load(ana, "/admin", "home", id)
		sameSeries(t, by, p, map[string]string{"a": want[0]})
		has(t, by, p, want[1])
		has(t, by+", opened", a.openStep(ana, url.Values{"panel": {"home"}, "widget": {id}}, want[2], "2028-01-01", "teams:1"), want[1], "Blue")
		if by != "months:24" {
			continue
		}
		// moved: to begin in 2026, a step back; the address of the page keeps it
		move := func(state string) string {
			return a.event(ana, "/admin", dashboard.EventLoad, url.Values{"panel": {"home"}, "widget": {id}, "refresh": {"1"}, "widget_state": {state}, "widget_state_set": {"1"}}, nil)
		}
		p = move("2026-03-10")
		sameSeries(t, "begins in 2026", p, map[string]string{"a": "-1.5,-7.5"})
		has(t, "begins in 2026", p, "2026–2027", "replaceState", "data-dashcal-start='2026-03-10'", "2026-03-10~1", "2026-03-10~-1",
			// a date typed is asked when it is left, not at each digit of it
			"@blur=", "checkValidity()", "dataset.typed || (")
		has(t, "a step back", move("~-1"), "2025–2026", "data-dashcal-at='~-1'")
		if got := move(`"});alert(1)//`); !strings.Contains(got, "2027–2028") {
			t.Errorf("no state: %.300s", got)
		}
		// of the names of the application
		a.stepName = func(_ context.Context, s Step, from time.Time) string {
			return "The two years of " + from.Format("2006")
		}
		has(t, "named", a.load(ana, "/admin", "home", id), "The two years of 2027")
		a.stepName = nil
	}
	// one no longer there stays as it was
	a.steps = nil
	var got []string
	k := &kit{t: a.chart, p: a.p}
	for _, i := range k.stepItems(&web.EventContext{R: request()}, "months:24") {
		got = append(got, i.Title)
	}
	equal(t, "no longer there", got, "Day", "Week", "Fortnight", "Month", "Two months", "Quarter", "Half-year", "Year", "24 × Month")
}
