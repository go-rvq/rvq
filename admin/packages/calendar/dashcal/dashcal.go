// Package dashcal is a widget of a dashboard (admin/dashboard): a calendar of
// the listings its user connects to it — those of the models with a calendar
// (admin/packages/calendar) —, each a calendar over the others, with its
// color, its date and the filters of its listing —, and another, a chart of the
// same connections by month, week or day. See README.md.
package dashcal

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// Template is the name of the template in its group.
const Template = "calendar"

// The days a widget is of (Widget.Period).
const (
	// All are all days.
	All = ""
	// Overdue are those before today.
	Overdue = "overdue"
	// ThisWeek is the week of today, whole.
	ThisWeek = "week"
	// RestOfWeek is what is left of it, from today on; AfterWeek, every day
	// after it: with Overdue, each day is in one of the three.
	RestOfWeek = "rest-of-week"
	AfterWeek  = "after-week"
	// NextWeeks are the four weeks after it.
	NextWeeks = "next-weeks"
	// Days7 and Days30 are as many days, from today on.
	Days7  = "7days"
	Days30 = "30days"
	// Custom are those of From and To.
	Custom = "custom"
)

var periods = []string{All, Overdue, ThisWeek, RestOfWeek, NextWeeks, AfterWeek, Days7, Days30, Custom}

// Widget are the options of a calendar of a dashboard: the program's
// (dashboard.Panel.Instance), or those of its user.
type Widget struct {
	dashboard.InstanceBase
	// Period are the days it is of (All, Overdue, ThisWeek…); of Custom, From
	// and To, "2006-01-02", both of it; "", no limit.
	Period string `gorm:"size:20"`
	From   string `gorm:"size:10"`
	To     string `gorm:"size:10"`
	// Level is the one it opens at (calendar.Month, calendar.List…).
	Level string `gorm:"size:10"`
	// Connections are the listings connected to it.
	Connections Connections `gorm:"type:text"`
}

// TableName is the table of the calendars of the users.
func (Widget) TableName() string { return "dashboard_calendars" }

// Connection is a listing connected to a calendar: one of its layers.
type Connection struct {
	// ID tells it from the others (letters, digits, _ and -); of the
	// program's, by default its listing.
	ID string `json:"id,omitempty"`
	// Listing is the id of a model with a calendar (ModelBuilder.ID): of one
	// under another, "teams.tasks".
	Listing string `json:"listing"`
	// Name and Color are those of the layer: by default the model's name, a
	// color of its own.
	Name string `json:"name,omitempty"`
	// Label is the name of one of the program's with no Name, in the language
	// of who sees it; configured, it keeps the one it had then.
	Label func(ctx context.Context) string `json:"-"`
	Color string                           `json:"color,omitempty"`
	// Date is the field of the date, one of those of the calendar of the model
	// (calendar.Builder.Dates): by default the first.
	Date string `json:"date,omitempty"`
	// Filter is a filter of the listing, as its address has it:
	// "f_status=open&active_filter_tab=late".
	Filter string `json:"filter,omitempty"`
	// Parents are the records a nested listing is under, from the top, by
	// their ids; those of the panel are the panel's, whatever they say.
	Parents []string `json:"parents,omitempty"`
	// Off: it begins turned off.
	Off bool `json:"off,omitempty"`
	// All: of a chart, a listing under records not chosen is of every one of
	// them its user may list, added up.
	All bool `json:"all,omitempty"`
}

// name is its name for who sees it; "" none of its own.
func (c Connection) name(ctx context.Context) string {
	if c.Name == "" && c.Label != nil {
		return c.Label(ctx)
	}
	return c.Name
}

// Connections are kept as JSON, in a column of text.
type Connections []Connection

// Value is driver.Valuer's.
func (cs Connections) Value() (driver.Value, error) {
	if len(cs) == 0 {
		return "", nil
	}
	b, err := json.Marshal([]Connection(cs))
	return string(b), err
}

// Scan is sql.Scanner's.
func (cs *Connections) Scan(v any) error {
	*cs = nil
	var b []byte
	switch x := v.(type) {
	case nil:
	case string:
		b = []byte(x)
	case []byte:
		b = x
	default:
		return fmt.Errorf("dashcal: the connections: of %T", v)
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, (*[]Connection)(cs))
}

// named is a copy of cs, each with an id of its own.
func (cs Connections) named() Connections {
	out, seen := slices.Clone(cs), map[string]bool{}
	for i := range out {
		id := out[i].ID
		if id == "" {
			id = out[i].Listing
		}
		id = strings.Map(func(r rune) rune {
			if r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
				return r
			}
			return '_'
		}, id)
		if id == "" {
			id = "c"
		}
		base := id[:min(len(id), 80)]
		id = base
		for n := 2; seen[id]; n++ {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		out[i].ID, seen[id] = id, true
	}
	return out
}

// kit is the template installed.
type kit struct {
	t   *dashboard.TemplateBuilder
	p   *presets.Builder
	cal *calendar.Builder
	// chart: of the template of the charts (InstallChart)
	chart  bool
	notice func(ctx *web.EventContext, o *Chart) h.HTMLComponent
	// steps are the ones of the application, and their names
	// (ChartBuilder.Steps, StepName)
	steps    func(ctx *web.EventContext) []NamedStep
	stepName func(ctx context.Context, s Step, from time.Time) string
}

// connectionsOf are the connections of obj, the options of a template of the
// package.
func connectionsOf(obj any) *Connections {
	if c, ok := obj.(*Chart); ok {
		return &c.Connections
	}
	return &obj.(*Widget).Connections
}

// source is the name of the layers of the calendar.
const source = "widget"

// Install makes the template of the calendars in the group g, and gives it,
// for the panels born with one (dashboard.Panel.Instance). Any model with a
// calendar may be connected, installed before or after. The application makes
// its table, as any model's: Widget.
func Install(g *dashboard.GroupBuilder, configure ...func(t *dashboard.TemplateBuilder)) *dashboard.TemplateBuilder {
	k := &kit{}
	g.Template(Template, &Widget{}, func(t *dashboard.TemplateBuilder) {
		k.t, k.p = t, t.Model().Builder()
		ConfigureMessages(k.p.I18n())
		helper.EnsureMessages(k.p.I18n())
		t.Title(func(ctx context.Context) string { return GetMessages(ctx).Calendar }).
			Size(dashboard.Full).
			Anywhere().
			// (a calendar goes on from what it shows: never of a while ago)
			TTL(time.Nanosecond).
			Allowed(func(r *http.Request) bool { return len(k.listings(&web.EventContext{R: r})) > 0 }).
			AllowedFor(func(r *http.Request, obj dashboard.Instance) bool { return k.sees(r, obj.(*Widget).Connections) }).
			Load(k.load)
		k.form()
		for _, f := range configure {
			f(t)
		}
	})
	k.cal = newCalendar().Layers(source, k.layers)
	k.t.Model().Use(k.cal)
	return k.t
}

// newCalendar is the calendar of a template of the package: of layers alone.
func newCalendar() *calendar.Builder {
	return calendar.New().
		Levels(calendar.Month, calendar.Week, calendar.Day, calendar.Year, calendar.List, calendar.Table).
		// the other widgets of the page, each by its own button: they may be of
		// what was changed
		OnDone(`doc.querySelectorAll("[data-dashboard-widget]").forEach((w) => w.querySelector("[data-calendar-reload]") || w.querySelector("[data-dashboard-refresh]")?.click())`)
}

// load draws the calendar. What goes to the browser is which widget it is:
// its listings and their filters are read here each time (layers).
func (k *kit) load(ctx *web.EventContext, _ dashboard.Period) ([]dashboard.Block, error) {
	o := dashboard.OptionsOf[*Widget](ctx)
	if len(o.Connections) == 0 {
		return nil, dashboard.NeedsConfiguring(GetMessages(ctx.Context()).NoConnection)
	}
	ref := k.t.Ref(ctx)
	f := fnv.New64a()
	_, _ = f.Write([]byte(ref.Get("panel") + "|" + ref.Get("widget")))
	return []dashboard.Block{&dashboard.Custom{Component: k.cal.Component(ctx, calendar.Show{
		ID: fmt.Sprintf("w%x", f.Sum64()), Source: source, Args: ref, Level: calendar.Level(o.Level),
	})}}, nil
}

// layers are the connections of the widget args name, each a layer.
func (k *kit) layers(ctx *web.EventContext, args url.Values) (out []*calendar.Layer, err error) {
	rctx, err := k.t.Resolve(ctx, args)
	if err != nil {
		return nil, err
	}
	o, scope := dashboard.OptionsOf[*Widget](rctx), dashboard.ScopeOf(rctx)
	from, to := k.days(rctx, o)
	for _, c := range o.Connections.named() {
		if l := k.layer(rctx, scope, c); l != nil {
			if l.Source != nil {
				l.Source.From, l.Source.To = from, to
			}
			out = append(out, l)
		}
	}
	return
}

// days are the days of the widget.
func (k *kit) days(ctx *web.EventContext, o *Widget) (from, to time.Time) {
	today := k.cal.Today(ctx)
	switch o.Period {
	case Overdue:
		to = today
	case ThisWeek:
		from, to = k.cal.WeekOf(ctx, today)
	case RestOfWeek:
		_, to = k.cal.WeekOf(ctx, today)
		from = today
	case AfterWeek:
		_, from = k.cal.WeekOf(ctx, today)
	case NextWeeks:
		_, from = k.cal.WeekOf(ctx, today)
		to = from.AddDate(0, 0, 28)
	case Days7:
		from, to = today, today.AddDate(0, 0, 7)
	case Days30:
		from, to = today, today.AddDate(0, 0, 30)
	case Custom:
		from, _ = time.Parse(time.DateOnly, o.From)
		if d, err := time.Parse(time.DateOnly, o.To); err == nil {
			to = d.AddDate(0, 0, 1)
		}
	}
	return
}

// layer is the connection c for the user of ctx, in the scope s: nil, one
// they may not see; with a Problem, one no longer good — never shown without
// what is missing of it.
func (k *kit) layer(ctx *web.EventContext, s dashboard.Scope, c Connection) *calendar.Layer {
	return k.layerUnder(ctx, s, c, nil)
}

// layerUnder is layer under the records ps, read already (nil: to be read).
func (k *kit) layerUnder(ctx *web.EventContext, s dashboard.Scope, c Connection, ps *parents) *calendar.Layer {
	msgs := GetMessages(ctx.Context())
	l := &calendar.Layer{ID: c.ID, Label: c.name(ctx.Context()), Color: c.Color, Off: c.Off}
	mb := k.listing(c.Listing)
	if mb == nil {
		l.Problem = msgs.ListingGone
		if l.Label == "" {
			l.Label = c.Listing
		}
		return l
	}
	l.Calendar = calendar.Of(mb)
	if ps == nil {
		read := k.parents(ctx, s, mb, c.Parents)
		ps = &read
	}
	if l.Label == "" {
		l.Label = mb.TTitlePlural(ctx.Context())
		if n := len(ps.ids); n > ps.fixed {
			l.Label += " · " + mb.Parent().RecordTitle(ps.recs[n-1], ctx)
		}
	}
	switch {
	case ps.denied:
		return nil
	case ps.gone:
		l.Problem = put(msgs.ParentGone, mb.Parents()[len(ps.ids)].TTitle(ctx.Context()))
		return l
	case ps.missing:
		l.Problem = put(msgs.ParentMissing, mb.Parents()[len(ps.ids)].TTitle(ctx.Context()))
		return l
	case l.Calendar.Denied(ctx, ps.ids...):
		return nil
	case c.Date != "" && !slices.Contains(l.Calendar.DateFields(), c.Date):
		l.Problem = msgs.DateGone
		return l
	}
	if c.Filter != "" {
		if f, err := mb.Listing().FilterOf(ctx, c.Filter, ps.ids...); err != nil || len(f.Unknown) > 0 {
			log.Printf("dashcal: the connection %s: the filter %q: unknown %v, %v", c.ID, c.Filter, unknown(f), err)
			l.Problem = msgs.FilterGone
			return l
		}
	}
	l.Source = &calendar.Source{Date: c.Date, Filter: c.Filter, Parents: ps.ids}
	return l
}

func unknown(f *presets.ListingFilter) []string {
	if f == nil {
		return nil
	}
	return f.Unknown
}

// put is s with the title of a model.
func put(s, title string) string { return strings.ReplaceAll(s, "{title}", title) }

// listing is the model id with a calendar, nil none.
func (k *kit) listing(id string) *presets.ModelBuilder {
	for _, mb := range k.all() {
		if mb.ID() == id {
			return mb
		}
	}
	return nil
}

// all are the models with a calendar, those under others too.
func (k *kit) all() (out []*presets.ModelBuilder) {
	var add func(mbs []*presets.ModelBuilder)
	add = func(mbs []*presets.ModelBuilder) {
		for _, mb := range mbs {
			if calendar.Of(mb) != nil {
				out = append(out, mb)
			}
			add(mb.Children())
		}
	}
	add(k.p.Models())
	return
}

// listings are the models the user of ctx may connect: with a calendar,
// theirs to list — of a nested one, the first it is under; the others, said
// when they are chosen.
func (k *kit) listings(ctx *web.EventContext) []*presets.ModelBuilder {
	return slices.DeleteFunc(k.all(), func(mb *presets.ModelBuilder) bool {
		return mb.Root().Permissioner().Lister(ctx.R).Denied()
	})
}

// parents are the records a listing is under, read: as many as are good.
type parents struct {
	ids  []model.ID
	recs []any
	// fixed are how many of them are the panel's
	fixed int
	// why there is no more of them: the next one not chosen, chosen and no
	// longer there, or of records the user may not list
	missing, gone, denied bool
}

// parents reads the records mb is under, in the scope s: the panel's, then
// those given.
func (k *kit) parents(ctx *web.EventContext, s dashboard.Scope, mb *presets.ModelBuilder, given []string) (out parents) {
	panel, ids := k.t.ScopeRecords(s)
	for i, p := range mb.Parents() {
		if out.fixed == i && i < len(panel) && panel[i] == p {
			// read already, to open the panel
			out.ids, out.fixed = append(out.ids, ids[i]), i+1
			out.recs = append(out.recs, nil)
			continue
		}
		rs := helper.RecordSelect(p).Parents(out.ids...)
		switch {
		case !rs.Listable(ctx):
			out.denied = true
			return
		case i >= len(given) || given[i] == "":
			out.missing = true
			return
		}
		id, rec := rs.Value(given[i]).Chosen(ctx)
		if id == "" {
			out.gone = true
			return
		}
		pid, err := p.ParseRecordID(id)
		if err != nil {
			out.gone = true
			return
		}
		out.ids, out.recs = append(out.ids, pid), append(out.recs, rec)
	}
	return
}

// sees says the user of r may see some connection of cs: of one no longer
// good, what is wrong. (Asked of every widget of a page: no record is read.)
func (k *kit) sees(r *http.Request, cs Connections) bool {
	if len(cs) == 0 {
		return true
	}
	panel, ids := k.t.ScopeRecords(dashboard.ScopeOfRequest(r))
	return slices.ContainsFunc(cs, func(c Connection) bool {
		mb := k.listing(c.Listing)
		if mb == nil {
			return true
		}
		var above []model.ID
		for i, p := range mb.Parents() {
			if i == len(above) && i < len(panel) && panel[i] == p {
				above = append(above, ids[i])
				continue
			}
			if p.Permissioner().Lister(r, above...).Denied() {
				return false
			}
			if i >= len(c.Parents) {
				return true
			}
			id, err := p.ParseRecordID(c.Parents[i])
			if err != nil || id.IsZero() {
				return true
			}
			above = append(above, id)
		}
		return !calendar.Of(mb).Denied(&web.EventContext{R: r}, above...)
	})
}
