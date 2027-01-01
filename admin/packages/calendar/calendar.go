// Package calendar draws the records of a model in a calendar, by a date of
// theirs: a day, a week, a month or a year, with totals, actions and the
// choice of several. A plugin of the model (presets.ModelBuilder.Use), for a
// component of another — a widget of a dashboard, a page — to show
// (Builder.Component). See README.md.
package calendar

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/data"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
)

// Event is the event of the calendars of a model.
const Event = "calendar"

// The parameters of the event. They are of the event alone — never of the
// address of the page —: calendars of one page do not meet.
const (
	paramID     = "cal_id"
	paramSource = "cal_source"
	paramArgs   = "cal_args"
	paramLevel  = "cal_level"
	paramDate   = "cal_date"
	paramFocus  = "cal_focus"
)

// Source is what a calendar shows and how it is used, for a request.
type Source struct {
	// From and To are the days the calendar is of — To, the first one out —
	// (Date); zero, no limit. The days out of them are grey, and the
	// navigation stops at them.
	From, To time.Time
	// Conditions are of its records, besides those of the model's listing.
	Conditions []*presets.SQLCondition
	// Parents are the records a nested model's are under.
	Parents []model.ID
	// Mark makes the choice of several possible: whether a record may be
	// marked. nil: no choice.
	Mark func(c *Context, obj any) Mark
	// SelectionBar are the buttons of what is marked (Context.Selection).
	SelectionBar func(c *Context) h.HTMLComponent
}

// Mark says whether a record may be marked. What is done with the marked is
// of the event that does it, which checks them again.
type Mark struct {
	// Reason is why it may not ("" it may).
	Reason string
	// Group: only records of one group are marked together, the one of the
	// first marked; GroupReason says so on the others.
	Group       string
	GroupReason string
	// Data goes with the record in the selection (for a sum in the bar).
	Data any
}

// SourceFunc is the source of a request. It is called each time the calendar
// is drawn, and args come from the browser: what they name is checked here,
// as any parameter. An error is shown in place of the calendar.
type SourceFunc func(ctx *web.EventContext, args url.Values) (*Source, error)

// Item is how a record is drawn.
type Item struct {
	// Text is its text (none: the record's title); Detail, more of it at the
	// end (an amount).
	Text, Detail string
	// Icon and Color (of the theme: error, primary…).
	Icon, Color string
	// Muted draws it faded.
	Muted bool
	// Actions are its buttons: at the end of its line, in its card of a
	// month.
	Actions h.HTMLComponent
	// Info is more of its card, of a month.
	Info h.HTMLComponent
	// Open is the script that opens it (none: its detail, in a dialog, for
	// who may see it).
	Open string
}

// Context is the calendar being drawn.
type Context struct {
	*web.EventContext
	Builder *Builder
	ID      string
	Level   Level
	// Date is the day it is at; Today, the one of who uses it.
	Date, Today time.Time
	Source      *Source

	name      string
	args      url.Values
	selection string
	msgs      *Messages
}

// Reload is the script that draws the calendar again, where it is: for what
// changes a record.
func (c *Context) Reload() string { return c.event().Go() }

// Selection is the expression of what is marked: {on, items}, the items by
// id — {group, data} of their Mark.
func (c *Context) Selection() string { return c.selection }

// SelectedIDs is the expression of the ids marked, a list.
func (c *Context) SelectedIDs() string { return "Object.keys(" + c.selection + ".items)" }

// EndSelection is the script that leaves the selection, nothing marked.
func (c *Context) EndSelection() string {
	return fmt.Sprintf("(%[1]s.on = false, %[1]s.items = {})", c.selection)
}

// Builder is the calendar of a model.
type Builder struct {
	mb        *presets.ModelBuilder
	date      string
	days      *bool
	zone      *time.Location
	levels    []Level
	item      func(c *Context, obj any) Item
	totals    []*TotalBuilder
	base      []data.NamedExpr
	groupOf   func(ctx *web.EventContext, key string) string
	groupBy   string
	order     string
	monthRows int
	first     *time.Weekday
	sources   map[string]SourceFunc
}

// New is a calendar, to install in a model (Use): of its date (Date).
func New() *Builder {
	return &Builder{levels: []Level{Month, Week, Day, Year}, monthRows: 3, sources: map[string]SourceFunc{}}
}

// Date is the field of the date of a record. A column DATE is a day; any
// other, an instant, of the day it is in the zone of who uses the calendar
// (InZone, WholeDays).
func (b *Builder) Date(field string) *Builder { b.date = field; return b }

// WholeDays says whether the column of the date is a day and not an instant,
// where its type does not.
func (b *Builder) WholeDays(v bool) *Builder { b.days = &v; return b }

// InZone is the zone the day of an instant is read in, the same for
// everyone: of a column that keeps days as their midnight there.
func (b *Builder) InZone(loc *time.Location) *Builder { b.zone = loc; return b }

// Levels are the levels offered, in order; the first, the one it opens at.
func (b *Builder) Levels(ls ...Level) *Builder { b.levels = ls; return b }

// Item is how a record is drawn.
func (b *Builder) Item(f func(c *Context, obj any) Item) *Builder { b.item = f; return b }

// Order is the order of the records of a day, SQL (none: their keys).
func (b *Builder) Order(sql string) *Builder { b.order = sql; return b }

// MonthItems is how many records a day of a month shows; the others, "+n".
func (b *Builder) MonthItems(n int) *Builder { b.monthRows = max(n, 1); return b }

// FirstWeekday is the day a week begins on (none: the language's).
func (b *Builder) FirstWeekday(d time.Weekday) *Builder { b.first = &d; return b }

// Source is the source name of the calendar: what one of its users shows.
func (b *Builder) Source(name string, f SourceFunc) *Builder {
	if b.sources[name] != nil {
		panic(fmt.Sprintf("calendar: the source %q again", name))
	}
	b.sources[name] = f
	return b
}

// ModelInstall is presets.ModelPlugin's.
func (b *Builder) ModelInstall(pb *presets.Builder, mb *presets.ModelBuilder) error {
	if b.mb != nil {
		return errors.New("calendar: installed already")
	}
	if b.date == "" {
		return errors.New("calendar: of no date (Date)")
	}
	t := mb.ModelType()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if _, ok := t.FieldByName(b.date); !ok {
		return fmt.Errorf("calendar: %s has no field %s", t, b.date)
	}
	if len(b.levels) == 0 {
		return errors.New("calendar: of no level")
	}
	for _, l := range b.levels {
		if !slices.Contains([]Level{Day, Week, Month, Year}, l) {
			return fmt.Errorf("calendar: no level %q", l)
		}
	}
	b.mb = mb
	ConfigureMessages(pb.I18n())
	mb.RegisterEventFunc(Event, b.onEvent)
	return nil
}

// Show is a calendar on a page.
type Show struct {
	// ID tells it from the others of the page: letters, digits, _ and -.
	ID string
	// Source is the name of its source, Args what it is asked with.
	Source string
	Args   url.Values
	// Level and Date are where it opens (none: the first level, the period
	// of the record nearest to today).
	Level Level
	Date  time.Time
	// Selection is the expression of a reactive {on: false, items: {}} of the
	// page's, to share what is marked with other components (none: its own).
	Selection string
}

var idReg = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

// Component is the calendar s, drawn.
func (b *Builder) Component(ctx *web.EventContext, s Show) h.HTMLComponent {
	sel, own := s.Selection, s.Selection == ""
	if own {
		sel = "locals.calendarSelection"
	}
	var out h.HTMLComponent = web.Portal(b.draw(ctx, s, sel)).Name(portalName(s.ID))
	if b.mb != nil && b.mb.Info().HasDetailing() && idReg.MatchString(s.ID) {
		// out of the portal: drawn again, it keeps the record open
		out = h.Components(b.detailHost(ctx, s.ID), out)
	}
	if own {
		out = web.Scope(out).LocalsInit("{calendarSelection: {on: false, items: {}}}")
	}
	return out
}

// detailHost is where the calendar id opens the detail of a record, in a
// dialog: a save in it draws the calendar again, as it was when it opened it.
func (b *Builder) detailHost(ctx *web.EventContext, id string) *presets.FormHostBuilder {
	portal, ref := ctx.UID(), detailRef(id)
	return presets.FormHost(strings.TrimPrefix(ref, "vars."), portal, web.Plaid().
		URL(web.Var(ref+".listing")).EventFunc(actions.Detailing).
		Query(presets.ParamID, web.Var(ref+".id")).
		Query(presets.ParamTargetPortal, portal).
		Query(presets.ParamOverlay, actions.Dialog.String())).
		InVars(true).Var("id", "null").Var("listing", "''").Var("refresh", "null").
		URLExpr(`(closer) => closer.listing + "/" + closer.id`).
		OnSave(ref + ".refresh?.()")
}

func detailRef(id string) string { return "vars.$calendar_" + strings.ReplaceAll(id, "-", "$") }

// openDetail is the script that opens the detail at href, an expression. Not
// in parentheses: Vue takes an @click that begins as "(… () =>" for the
// handler itself and runs it as it draws — the detail opened by itself.
func (c *Context) openDetail(href string) string {
	ref := detailRef(c.ID)
	return fmt.Sprintf("%[1]s.id = %[2]s, %[1]s.listing = %[3]s, %[1]s.refresh = () => { %[4]s }, %[1]s.show = true",
		ref, h.JSONString(path.Base(href)), h.JSONString(path.Dir(href)), c.Reload())
}

func portalName(id string) string { return "calendar-" + id }

// onEvent draws a calendar of a page again, elsewhere.
func (b *Builder) onEvent(ctx *web.EventContext) (r web.EventResponse, err error) {
	q := ctx.R.URL.Query()
	args, err := url.ParseQuery(q.Get(paramArgs))
	if err != nil {
		return r, fmt.Errorf("calendar: the arguments: %w", err)
	}
	s := Show{ID: q.Get(paramID), Source: q.Get(paramSource), Args: args, Level: Level(q.Get(paramLevel))}
	if !idReg.MatchString(s.ID) {
		return r, fmt.Errorf("calendar: the id %q", s.ID)
	}
	if d := q.Get(paramDate); d != "" {
		if s.Date, err = time.Parse(dayLayout, d); err != nil {
			return r, fmt.Errorf("calendar: the day: %w", err)
		}
	}
	// (an expression of the page is never taken from a request: one of two)
	sel := "locals.calendarSelection"
	if v := q.Get(paramSelection); selectionReg.MatchString(v) {
		sel = v
	}
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: portalName(s.ID), Body: b.draw(ctx, s, sel)})
	if q.Get(paramFocus) != "" {
		// by the keyboard: it goes on from the day it is at
		web.AppendRunScripts(&r, fmt.Sprintf(
			`setTimeout(() => { const d = document.querySelector('[data-calendar="%s"] [data-calendar-day][tabindex="0"]'); d && d.focus() }, 50)`, s.ID))
	}
	return
}

// paramSelection is the expression of the selection of the page's (Show):
// names and dots alone.
const paramSelection = "cal_selection"

var selectionReg = regexp.MustCompile(`^[A-Za-z_$][\w$]*(\.[A-Za-z_$][\w$]*){1,6}$`)

// context is the calendar s, for the request.
func (b *Builder) context(ctx *web.EventContext, s Show, sel string) (*Context, error) {
	if b.mb == nil {
		return nil, errors.New("calendar: not installed in a model (Use)")
	}
	if !idReg.MatchString(s.ID) {
		return nil, fmt.Errorf("calendar: the id %q", s.ID)
	}
	if !selectionReg.MatchString(sel) {
		return nil, fmt.Errorf("calendar: the selection %q", sel)
	}
	f := b.sources[s.Source]
	if f == nil {
		return nil, fmt.Errorf("calendar: no source %q", s.Source)
	}
	src, err := f(ctx, s.Args)
	if err != nil {
		return nil, err
	}
	if src == nil {
		src = &Source{}
	}
	if b.mb.Permissioner().Lister(ctx.R, src.Parents...).Denied() {
		return nil, perm.PermissionDenied
	}
	c := &Context{
		EventContext: ctx, Builder: b, ID: s.ID, Level: s.Level, Source: src, Today: b.Today(ctx),
		name: s.Source, args: s.Args, selection: sel, msgs: GetMessages(ctx.Context()),
	}
	if !slices.Contains(b.levels, c.Level) {
		c.Level = b.levels[0]
	}
	c.Date = s.Date
	if c.Date.IsZero() {
		if c.Date, err = b.nearest(c); err != nil {
			return nil, err
		}
	}
	c.Date = c.limits().clamp(dayOf(c.Date))
	return c, nil
}

// Today is the day it is for who makes the request.
func (b *Builder) Today(ctx *web.EventContext) time.Time {
	return dayOf(presets.InTimeLocation(ctx, b.mb.Builder().Now()))
}

func (c *Context) limits() span {
	s := span{}
	if !c.Source.From.IsZero() {
		s.from = dayOf(c.Source.From)
	}
	if !c.Source.To.IsZero() {
		s.to = dayOf(c.Source.To)
	}
	return s
}

func (c *Context) firstWeekday() time.Weekday {
	if c.Builder.first != nil {
		return *c.Builder.first
	}
	return c.msgs.firstWeekday()
}

// event is the event that draws the calendar again, as it is.
func (c *Context) event() *web.VueEventTagBuilder {
	return web.Plaid().URL(c.Builder.mb.Info().ListingHref(c.Source.Parents...)).EventFunc(Event).
		Query(paramID, c.ID).Query(paramSource, c.name).Query(paramArgs, c.args.Encode()).
		Query(paramLevel, string(c.Level)).Query(paramDate, c.Date.Format(dayLayout)).
		Query(paramSelection, c.selection)
}

// goTo is the event that draws it at the level l, the day d.
func (c *Context) goTo(l Level, d time.Time) *web.VueEventTagBuilder {
	n := *c
	n.Level, n.Date = l, d
	return n.event()
}
