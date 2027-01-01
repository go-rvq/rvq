package dashcal

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/calendar/steps"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// A step of a chart (steps.Step), and its units.
type (
	Step = steps.Step
	Unit = steps.Unit
)

const (
	Days   = steps.Days
	Weeks  = steps.Weeks
	Halves = steps.Halves
	Months = steps.Months
)

// StepName is the name of the step s that begins on from: "Jan 27", "Jan–Mar 2027",
// "2027", "2026–2027", "Sep 2026 – Jan 2027", "Jan 1–15, 2027", "May 1 – May
// 10, 2027".
func StepName(ctx context.Context, s Step, from time.Time) string {
	last, names := s.End(from).AddDate(0, 0, -1), i18n.GetMessages(ctx).AbbrMonthNames
	month := func(t time.Time) string { return names[t.Month()] }
	year := func(t time.Time) string { return t.Format("2006") }
	day := func(t time.Time) string { return month(t) + " " + strconv.Itoa(t.Day()) }
	if s.Unit != Months {
		switch {
		case from.Equal(last):
			return day(from) + ", " + year(from)
		case from.Year() == last.Year() && from.Month() == last.Month():
			return day(from) + "–" + strconv.Itoa(last.Day()) + ", " + year(from)
		case from.Year() == last.Year():
			return day(from) + " – " + day(last) + ", " + year(from)
		}
		return day(from) + ", " + year(from) + " – " + day(last) + ", " + year(last)
	}
	switch {
	case from.Month() == time.January && s.N == 12:
		return year(from)
	case from.Month() == time.January && s.N%12 == 0:
		return year(from) + "–" + year(last)
	case s.N == 1:
		return month(from) + " " + from.Format("06")
	case from.Year() == last.Year():
		return month(from) + "–" + month(last) + " " + year(from)
	}
	return month(from) + " " + year(from) + " – " + month(last) + " " + year(last)
}

// NamedStep is a step, and its name: 24 Months, "Biennial".
type NamedStep struct {
	Step
	Name string
}

// Steps are the steps the charts may be by, in place of the ones every chart
// has, for the user and in the scope of ctx (dashboard.ScopeOf; while a chart
// is configured, the scope of its panel): the periods an organization names,
// say. None, the ones of every chart. A chart keeps the step, not its name: it
// goes on by one no longer there.
func (b *ChartBuilder) Steps(f func(ctx *web.EventContext) []NamedStep) *ChartBuilder {
	b.k.steps = f
	return b
}

// StepName names the steps of the charts in place of the function StepName: the one of s
// that begins on from ("1st quarter of 2027"); "", as it would be.
func (b *ChartBuilder) StepName(f func(ctx context.Context, s Step, from time.Time) string) *ChartBuilder {
	b.k.stepName = f
	return b
}

// nameOf is the name of the step from of the chart o; short, as in its axis.
func (k *kit) nameOf(ctx context.Context, o *Chart, from time.Time, short bool) string {
	s := o.step()
	if k.stepName != nil {
		if name := k.stepName(ctx, s, from); name != "" {
			return name
		}
	}
	words := calendar.GetMessages(ctx)
	switch {
	case s.N > 1 || s.Unit == Halves:
		return StepName(ctx, s, from)
	case short:
		return words.ShortPeriodName(ctx, calendar.Level(s.By()), from)
	}
	return words.PeriodName(ctx, calendar.Level(s.By()), from)
}

// step is the step of o: a month, when it says none.
func (o *Chart) step() Step {
	if s, ok := steps.Of(o.By); ok {
		return s
	}
	return Step{N: 1, Unit: Months}
}

// stepItems are the steps to choose: by is the one chosen, there even when no
// longer named.
func (k *kit) stepItems(ctx *web.EventContext, by string) (out []item) {
	m, words := GetMessages(ctx.Context()), calendar.GetMessages(ctx.Context())
	has := func(v string) bool { return slices.ContainsFunc(out, func(i item) bool { return i.Value == v }) }
	if k.steps != nil {
		c := *ctx
		if s, ok := k.t.FormScope(ctx); ok {
			c.R = dashboard.WithScope(ctx.R, s)
		}
		for _, s := range k.steps(&c) {
			if s.Valid() && !has(s.By()) {
				out = append(out, item{s.Name, s.By()})
			}
		}
	}
	if len(out) == 0 {
		out = []item{
			{words.LevelName(calendar.Day), string(calendar.Day)},
			{words.LevelName(calendar.Week), string(calendar.Week)},
			{m.HalfMonth, Step{N: 1, Unit: Halves}.By()},
			{words.LevelName(calendar.Month), string(calendar.Month)},
			{m.TwoMonths, Step{N: 2, Unit: Months}.By()}, {m.Quarter, Step{N: 3, Unit: Months}.By()}, {m.HalfYear, Step{N: 6, Unit: Months}.By()},
			{words.LevelName(calendar.Year), Step{N: 12, Unit: Months}.By()},
		}
	}
	if s, ok := steps.Of(by); ok && !has(s.By()) {
		unit := map[Unit]string{Days: words.LevelName(calendar.Day), Weeks: words.LevelName(calendar.Week), Halves: m.HalfMonth, Months: words.LevelName(calendar.Month)}[s.Unit]
		if s.N > 1 {
			unit = fmt.Sprintf("%d × %s", s.N, unit)
		}
		out = append(out, item{unit, s.By()})
	}
	return
}
