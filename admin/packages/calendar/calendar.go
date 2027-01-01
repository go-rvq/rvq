// Package calendar draws the records of a model in a calendar, by a date of
// theirs: a day, a week, a month or a year, with totals, actions and the
// choice of several. A plugin of the model (presets.ModelBuilder.Use), for a
// component of another — a widget of a dashboard, a page — to show
// (Builder.Component). Several may be drawn one over the other, each in its
// color (Builder.Layers). See README.md.
package calendar

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/data"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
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
	paramLayers = "cal_layers"
	paramKeep   = "cal_keep"
	paramPage   = "cal_page"
)

// Source is what a calendar shows and how it is used, for a request.
type Source struct {
	// Date is the field of the date of its records (none: the calendar's).
	Date string
	// From and To are the days the calendar is of — To, the first one out —
	// (Date); zero, no limit. The days out of them are grey, and the
	// navigation stops at them.
	From, To time.Time
	// Filter is a filter of the model's listing, as its address has it
	// ("f_status=open&active_filter_tab=late"). One the listing does not have
	// is an error: it would show more than was asked.
	Filter string
	// Conditions are of its records, besides those of the model's listing.
	Conditions []*presets.SQLCondition
	// Parents are the records a nested model's are under.
	Parents []model.ID
	// Mark makes the choice of several possible: whether a record may be
	// marked. nil: the calendar's (Builder.Mark); of neither, no choice.
	Mark func(c *Context, obj any) Mark
	// SelectionBar are the buttons of what is marked (Context.Selection); of
	// a source with no Mark of its own, nil is the calendar's.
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
	// Layer is the one of several calendars the record drawn is of
	// (Builder.Layers); nil, of a calendar of one source.
	Layer *Layer

	name      string
	args      url.Values
	selection string
	msgs      *Messages

	// A calendar is a list of layers: of one source, itself alone. Each is a
	// Context — its Builder, its Source —, root the calendar they are of.
	root    *Context
	layers  []*Context
	several bool
	state   string // of root: what is turned on, where it is not the default
	on      bool   // the layer is turned on
	err     error  // why the layer could not be read
	color   string // of the layer, CSS
	scope   string // the listing of its records: marked together
	filter  *presets.ListingFilter
	pageNo  int // of root: the page it is at, of a level of pages (0: of its date)
	pg      *page
}

// Reload is the script that draws the calendar again, where it is: for what
// changes a record.
func (c *Context) Reload() string { return c.event().Go() }

// Selection is the expression of what is marked: {on, items}, the items by
// id — {group, data} of their Mark.
func (c *Context) Selection() string { return c.selection }

// SelectedIDs is the expression of the ids marked, a list.
func (c *Context) SelectedIDs() string { return "Object.keys(" + c.selection + ".items)" }

// DialogPortal is the portal, out of the calendar, of what its records and its
// selection open (Do): inside it, it would go when it is drawn again.
func (c *Context) DialogPortal() string { return dialogPortal(c.ID) }

func dialogPortal(id string) string { return portalName(id) + "-dialogs" }

// Do is the script that runs script, which opens in DialogPortal what changes
// a record: done there, this calendar and the others of the page are drawn
// again, where they are, after the scripts then (EndSelection).
func (c *Context) Do(script string, then ...string) string {
	return c.onDone(then...) + "; " + script
}

// New is the script that opens, in a dialog, the form of a new record of the
// listing at the address listing — of any model —, with query, an expression
// of the query of its address: what the form is born with is what it reads
// there. Saved, the calendars of the page are drawn again, as in Do.
func (c *Context) New(listing, query string, then ...string) string {
	ref := newRef(c.ID)
	return fmt.Sprintf("%s.listing = %s, %[1]s.query = %[3]s, %[4]s, %[1]s.show = true",
		ref, h.JSONString(listing), query, c.onDone(then...))
}

// Redraw is the script that draws the calendars of the page again now, where
// they are, as Do and New do once done: for an action that changes a record
// by itself.
func (c *Context) Redraw() string {
	// (not in parentheses: see openDetail)
	return fmt.Sprintf("void 0; ((doc) => { %s })($event.view.document)", c.redraw())
}

// onDone leaves in the page what is run once a record is changed.
func (c *Context) onDone(then ...string) string {
	// ($event is the click's: what runs later is given its document)
	return fmt.Sprintf("%s.refresh = ((doc) => () => { %s })($event.view.document)", detailRef(c.ID), c.redraw(then...))
}

// redraw is what draws the calendars of the page doc again, after then.
func (c *Context) redraw(then ...string) string {
	js := ""
	for _, t := range then {
		js += t + "; "
	}
	js += `doc.querySelectorAll("[data-calendar-reload]").forEach((b) => b.click())`
	if d := c.root.Builder.done; d != "" {
		js += "; " + d
	}
	return js
}

// EndSelection is the script that leaves the selection, nothing marked.
func (c *Context) EndSelection() string {
	return fmt.Sprintf("(%[1]s.on = false, %[1]s.items = {})", c.selection)
}

// Builder is the calendar of a model.
type Builder struct {
	mb        *presets.ModelBuilder
	date      string
	dates     []string
	days      map[string]bool
	zones     map[string]*time.Location
	levels    []Level
	item      func(c *Context, obj any) Item
	totals    []*TotalBuilder
	base      []data.NamedExpr
	groupOf   func(ctx *web.EventContext, key string) string
	groupBy   string
	measure   string
	unitOf    func(ctx *web.EventContext, group string) Unit
	order     string
	monthRows int
	first     *time.Weekday
	sources   map[string]SourceFunc
	layers    map[string]LayersFunc
	mark      func(c *Context, obj any) Mark
	bar       func(c *Context) h.HTMLComponent
	done      string

	loadLayers func(ctx *web.EventContext, s Show) (LayersChoice, error)
	saveLayers func(ctx *web.EventContext, s Show, choice LayersChoice) error
}

// New is a calendar, to install in a model (Use): of its date (Date).
func New() *Builder {
	return &Builder{levels: []Level{Month, Week, Day, Year}, monthRows: 3, sources: map[string]SourceFunc{}, layers: map[string]LayersFunc{},
		days: map[string]bool{}, zones: map[string]*time.Location{}}
}

// Date is the field of the date of a record. A column DATE is a day; any
// other, an instant, of the day it is in the zone of who uses the calendar
// (InZone, WholeDays).
func (b *Builder) Date(field string) *Builder { b.date = field; return b }

// Dates are the fields of the dates of a record its calendar may be by: the
// first is its date (Date), the others, offered where who uses it chooses
// one (Source.Date).
func (b *Builder) Dates(fields ...string) *Builder {
	b.dates = fields
	if len(fields) > 0 {
		b.date = fields[0]
	}
	return b
}

// DateFields are the fields of Dates, the first its date.
func (b *Builder) DateFields() []string {
	if len(b.dates) > 0 && b.dates[0] == b.date {
		return slices.Clone(b.dates)
	}
	return []string{b.date}
}

// Mark makes the choice of several possible in every source with no Mark of
// its own: whether a record may be marked.
func (b *Builder) Mark(f func(c *Context, obj any) Mark) *Builder { b.mark = f; return b }

// SelectionBar are the buttons of what is marked, of the sources with no Mark
// of their own.
func (b *Builder) SelectionBar(f func(c *Context) h.HTMLComponent) *Builder { b.bar = f; return b }

// OnDone is a script run after a record is changed from the calendar (its
// detail, Context.Do), the calendars of the page drawn again: for what else of
// the page shows it. doc is the document.
func (b *Builder) OnDone(js string) *Builder { b.done = js; return b }

// withDefaults is s with what the calendar says for all its sources.
func (b *Builder) withDefaults(s *Source) *Source {
	out := Source{}
	if s != nil {
		out = *s
	}
	if out.Mark == nil && b.mark != nil {
		out.Mark = b.mark
		if out.SelectionBar == nil {
			out.SelectionBar = b.bar
		}
	}
	return &out
}

// dataKey is where a model keeps its calendar (Of).
type dataKey struct{}

// Of is the calendar installed in mb; nil: none, or one of layers alone.
func Of(mb *presets.ModelBuilder) *Builder {
	b, _ := mb.GetData(dataKey{}).(*Builder)
	if b == nil || b.date == "" {
		return nil
	}
	return b
}

// Model is the model it is installed in.
func (b *Builder) Model() *presets.ModelBuilder { return b.mb }

// WholeDays says whether the column of the date is a day and not an instant,
// where its type does not: of fields, those of a Source.Date; of none, the
// calendar's.
func (b *Builder) WholeDays(v bool, fields ...string) *Builder {
	for _, f := range orDate(fields) {
		b.days[f] = v
	}
	return b
}

// orDate are fields, "" — the date of the calendar — when none.
func orDate(fields []string) []string {
	if len(fields) == 0 {
		return []string{""}
	}
	return fields
}

// InZone is the zone the day of an instant is read in, the same for
// everyone: of a column that keeps days as their midnight there. Of fields,
// those of a Source.Date; of none, the calendar's.
func (b *Builder) InZone(loc *time.Location, fields ...string) *Builder {
	for _, f := range orDate(fields) {
		b.zones[f] = loc
	}
	return b
}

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
	b.taken(name)
	b.sources[name] = f
	return b
}

func (b *Builder) taken(name string) {
	if b.sources[name] != nil || b.layers[name] != nil {
		panic(fmt.Sprintf("calendar: the source %q again", name))
	}
}

// ModelInstall is presets.ModelPlugin's. A calendar of Layers alone, each of
// the calendar of another model, has no date: the model is where it is asked
// for.
func (b *Builder) ModelInstall(pb *presets.Builder, mb *presets.ModelBuilder) error {
	if b.mb != nil {
		return errors.New("calendar: installed already")
	}
	if b.date == "" && (len(b.sources) > 0 || len(b.layers) == 0) {
		return errors.New("calendar: of no date (Date)")
	}
	t := mb.ModelType()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	fields := append([]string{b.date}, b.dates...)
	for f := range b.days {
		fields = append(fields, f)
	}
	for f := range b.zones {
		fields = append(fields, f)
	}
	for _, f := range fields {
		if _, ok := t.FieldByName(f); !ok && f != "" {
			return fmt.Errorf("calendar: %s has no field %s", t, f)
		}
	}
	if len(b.levels) == 0 {
		return errors.New("calendar: of no level")
	}
	for _, l := range b.levels {
		if !slices.Contains([]Level{Day, Week, Month, Year, List, Table}, l) {
			return fmt.Errorf("calendar: no level %q", l)
		}
	}
	b.mb = mb
	mb.SetData(dataKey{}, b)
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

	choice LayersChoice
	first  bool
	page   int
}

var idReg = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

// Component is the calendar s, drawn.
func (b *Builder) Component(ctx *web.EventContext, s Show) h.HTMLComponent {
	sel, own := s.Selection, s.Selection == ""
	if own {
		sel = "locals.calendarSelection"
	}
	s.first, s.choice = true, nil
	if b.layers[s.Source] != nil && b.loadLayers != nil {
		var err error
		if s.choice, err = b.loadLayers(ctx, s); err != nil {
			log.Printf("calendar %s: the layers turned on: %v", s.ID, err)
		}
	}
	var out h.HTMLComponent = web.Portal(b.draw(ctx, s, sel)).Name(portalName(s.ID))
	if b.mb != nil && idReg.MatchString(s.ID) {
		// out of the portal: drawn again, it keeps the record open, and what
		// its actions opened — which, done, load again the listing they are
		// of: here, the calendar
		out = h.Components(b.detailHost(ctx, s.ID), b.newHost(ctx, s.ID), out,
			vue.UserComponent(web.Portal().Name(dialogPortal(s.ID))).ScopeVar("presetsListing", "{}").
				Setup("({scope}) => { scope.presetsListing.loader = {go: () => "+detailRef(s.ID)+"?.refresh?.()} }"))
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

// newHost is where the calendar id opens the form of a new record
// (Context.New).
func (b *Builder) newHost(ctx *web.EventContext, id string) *presets.FormHostBuilder {
	portal, ref := ctx.UID(), newRef(id)
	return presets.FormHost(strings.TrimPrefix(ref, "vars."), portal, web.Plaid().
		// (parseUrl: a query in the address of url is not sent)
		Raw("parseUrl("+ref+`.listing + "?" + `+ref+".query)").EventFunc(actions.New).
		Query(presets.ParamTargetPortal, portal).
		Query(presets.ParamOverlay, actions.Dialog.String())).
		InVars(true).Var("listing", "''").Var("query", "''").
		URLExpr(`(closer) => closer.listing + "/new?" + closer.query`).
		OnSave(detailRef(id) + ".refresh?.()")
}

func newRef(id string) string { return "vars.$calendarNew_" + strings.ReplaceAll(id, "-", "$") }

func detailRef(id string) string { return "vars.$calendar_" + strings.ReplaceAll(id, "-", "$") }

// openDetail is the script that opens the detail at href, an expression. Not
// in parentheses: Vue takes an @click that begins as "(… () =>" for the
// handler itself and runs it as it draws — the detail opened by itself.
func (c *Context) openDetail(href string) string {
	ref := detailRef(c.ID)
	return fmt.Sprintf("%[1]s.id = %[2]s, %[1]s.listing = %[3]s, %[4]s, %[1]s.show = true",
		ref, h.JSONString(path.Base(href)), h.JSONString(path.Dir(href)), c.onDone())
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
	s.choice = parseLayers(q.Get(paramLayers))
	if d := q.Get(paramDate); d != "" {
		if s.Date, err = time.Parse(dayLayout, d); err != nil {
			return r, fmt.Errorf("calendar: the day: %w", err)
		}
	}
	s.page, _ = strconv.Atoi(q.Get(paramPage))
	// (an expression of the page is never taken from a request: one of two)
	sel := "locals.calendarSelection"
	if v := q.Get(paramSelection); selectionReg.MatchString(v) {
		sel = v
	}
	if q.Get(paramKeep) != "" && b.layers[s.Source] != nil && b.saveLayers != nil {
		if err := b.saveLayers(ctx, s, s.choice); err != nil {
			log.Printf("calendar %s: the layers turned on, to keep: %v", s.ID, err)
		}
	}
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: portalName(s.ID), Body: b.draw(ctx, s, sel)})
	if f := q.Get(paramFocus); f != "" && f != "1" && idReg.MatchString(f) {
		// in the list of the layers: on what was used there
		web.AppendRunScripts(&r, fmt.Sprintf(
			`setTimeout(() => { const d = document.querySelector('[data-calendar="%s"] [data-calendar-focus="%s"]'); d && d.focus() }, 50)`, s.ID, f))
	} else if f != "" {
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
	c := &Context{
		EventContext: ctx, Builder: b, ID: s.ID, Level: s.Level, Today: b.Today(ctx),
		name: s.Source, args: s.Args, selection: sel, msgs: GetMessages(ctx.Context()), on: true, pageNo: max(s.page, 0),
	}
	c.root = c
	if !slices.Contains(b.levels, c.Level) {
		c.Level = b.levels[0]
	}
	switch {
	case b.layers[s.Source] != nil:
		ls, err := b.layers[s.Source](ctx, s.Args)
		if err != nil {
			return nil, err
		}
		if err = c.layered(ls, s.choice); err != nil {
			return nil, err
		}
	case b.sources[s.Source] != nil:
		src, err := b.sources[s.Source](ctx, s.Args)
		if err != nil {
			return nil, err
		}
		src = b.withDefaults(src)
		if b.Denied(ctx, src.Parents...) {
			return nil, perm.PermissionDenied
		}
		c.Source, c.layers = src, []*Context{c}
		c.EventContext = under(ctx, src.Parents)
		if err = c.filterBy(); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("calendar: no source %q", s.Source)
	}
	if c.Level == Table && !c.tabular() {
		// of several listings, with the layers turned on
		c.Level = List
	}
	c.Date = s.Date
	if c.Level.paged() {
		if c.Date.IsZero() {
			c.Date = c.Today
		}
		for _, l := range c.layers {
			l.Level, l.Date = c.Level, c.Date
		}
		return c, nil
	}
	if c.Date.IsZero() {
		var err error
		if c.Date, err = c.nearest(); err != nil {
			return nil, err
		}
	}
	c.Date = c.limits().clamp(dayOf(c.Date))
	for _, l := range c.layers {
		l.Level, l.Date = c.Level, c.Date
	}
	return c, nil
}

// Denied says the user of ctx may not see the records of the calendar under
// parents: not theirs to list, or refused by a guard of their model
// (ModelBuilder.Guard).
func (b *Builder) Denied(ctx *web.EventContext, parents ...model.ID) bool {
	return b.mb.Permissioner().Lister(ctx.R, parents...).Denied() || b.mb.Refused(under(ctx, parents).R) != nil
}

// under is ctx as one of the listing of a model under the parents: what draws
// its records reads there whose they are, on any page.
func under(ctx *web.EventContext, parents []model.ID) *web.EventContext {
	c := *ctx
	c.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(parents)))
	return &c
}

// filterBy reads the filter of the source.
func (c *Context) filterBy() (err error) {
	if c.Source.Filter == "" {
		return nil
	}
	if c.filter, err = c.Builder.mb.Listing().FilterOf(c.EventContext, c.Source.Filter, c.Source.Parents...); err != nil {
		return fmt.Errorf("calendar: the filter: %w", err)
	}
	if len(c.filter.Unknown) > 0 {
		return fmt.Errorf("calendar: the filter: the listing has no %s", strings.Join(c.filter.Unknown, ", "))
	}
	return nil
}

// tabular says what is shown is of one listing: of its columns.
func (c *Context) tabular() bool {
	ls := c.shown()
	for _, l := range ls {
		if l.scope != ls[0].scope {
			return false
		}
	}
	return len(ls) > 0
}

// WeekOf is the week the day d is in, and the first day after it: as the
// calendar begins it, for who makes the request.
func (b *Builder) WeekOf(ctx *web.EventContext, d time.Time) (from, to time.Time) {
	first := GetMessages(ctx.Context()).firstWeekday()
	if b.first != nil {
		first = *b.first
	}
	p := periodOf(Week, dayOf(d), first)
	return p.from, p.to
}

// Today is the day it is for who makes the request.
func (b *Builder) Today(ctx *web.EventContext) time.Time {
	return dayOf(presets.InTimeLocation(ctx, b.mb.Builder().Now()))
}

// span are the days of the source of c.
func (c *Context) span() span {
	s := span{}
	if !c.Source.From.IsZero() {
		s.from = dayOf(c.Source.From)
	}
	if !c.Source.To.IsZero() {
		s.to = dayOf(c.Source.To)
	}
	return s
}

// limits are the days of the layers turned on, any of them.
func (c *Context) limits() (out spans) {
	for _, l := range c.shown() {
		out = append(out, l.span())
	}
	return
}

func (c *Context) firstWeekday() time.Weekday {
	if c.Builder.first != nil {
		return *c.Builder.first
	}
	return c.msgs.firstWeekday()
}

// event is the event that draws the calendar again, as it is.
func (c *Context) event() *web.VueEventTagBuilder {
	e := c.goTo(c.root.Level, c.root.Date)
	if c.root.Level.paged() && c.root.pageNo > 0 {
		e.Query(paramPage, c.root.pageNo)
	}
	return e
}

// goTo is the event that draws it at the level l, the day d.
func (c *Context) goTo(l Level, d time.Time) *web.VueEventTagBuilder {
	r := c.root
	e := web.Plaid().URL(r.Builder.mb.Info().ListingHref(r.Source.Parents...)).EventFunc(Event).
		Query(paramID, r.ID).Query(paramSource, r.name).Query(paramArgs, r.args.Encode()).
		Query(paramLevel, string(l)).Query(paramDate, d.Format(dayLayout)).
		Query(paramSelection, r.selection)
	if r.state != "" {
		e.Query(paramLayers, r.state)
	}
	return e
}
