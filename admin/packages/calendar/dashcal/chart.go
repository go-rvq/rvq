package dashcal

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"math/big"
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
	"github.com/go-rvq/rvq/x/inert"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/google/uuid"
)

// ChartTemplate is the name of the template of the charts in its group.
const ChartTemplate = "calendar-chart"

// How a chart is drawn (Chart.Shape).
const (
	Stacked = "stacked"
	Bars    = "bars"
	Line    = "line"
)

const (
	// maxSteps is how many steps a chart has at most.
	maxSteps = 120
	// maxPlaces is how many records a connection of all of them (All) adds up.
	maxPlaces = 200
)

// Chart are the options of a chart of a dashboard: the same connections of a
// calendar (Widget), the records of each added up (calendar.Builder.Measure)
// by step: a month, a week, a fortnight, a quarter — what a calendar of them
// shows there.
type Chart struct {
	dashboard.InstanceBase
	// By is the step (Step.By): calendar.Month (the default), Week or Day, or
	// several of a unit. Before and After are how many there are around the
	// one of today; of no By, as of a new one, 3 and 6.
	By     string `gorm:"size:10"`
	Before int
	After  int
	// Shape is how it is drawn: Stacked (the default), Bars, Line.
	Shape string `gorm:"size:10"`
	// Total: the sum of the connections turned on is drawn, and said.
	Total bool
	// Only are the records it is of, of the connections of All: the ids of
	// those of the first model that is not the panel's, comma separated; "",
	// every one.
	Only string `gorm:"column:only_records;type:text"`
	// Connections are the listings connected to it.
	Connections Connections `gorm:"type:text"`
}

func (Chart) TableName() string { return "dashboard_charts" }

// withDefaults is o with what it does not say.
func (o *Chart) withDefaults() *Chart {
	out := *o
	if out.By == "" {
		out.By, out.Before, out.After = string(calendar.Month), 3, 6
	}
	out.Shape = cmp.Or(out.Shape, Stacked)
	return &out
}

// days are the days its steps begin on, and the one after them all; at is the
// step it is at — of today, or where it was moved to —, today that of today,
// -1 when it is not among them.
func (o *Chart) days(ctx *web.EventContext, cal *calendar.Builder, m moved) (days []time.Time, at, today int) {
	now := cal.Today(ctx)
	day := m.start
	if day.IsZero() {
		day = now
	}
	week, _ := cal.WeekOf(ctx, day)
	s := o.step()
	before, after := max(o.Before, 0), max(o.After, 0)
	for before+after+1 > maxSteps {
		// (kept of another limit)
		before, after = before/2, after/2
	}
	for n := -before; n <= after+1; n++ {
		days = append(days, s.At(day, n+m.by, day.Year(), week.Weekday()))
	}
	today = -1
	for i := range len(days) - 1 {
		if !now.Before(days[i]) && now.Before(days[i+1]) {
			today = i
		}
	}
	return days, before, today
}

// ChartBuilder is the template of the charts: what of it is set.
type ChartBuilder struct {
	*dashboard.TemplateBuilder
	k *kit
}

// Notice is what is said under a chart, for the user and in the scope of ctx
// (dashboard.ScopeOf): of what the listings connected do not have, say; nil,
// nothing.
func (b *ChartBuilder) Notice(f func(ctx *web.EventContext, o *Chart) h.HTMLComponent) *ChartBuilder {
	b.k.notice = f
	return b
}

const (
	// eventOpen opens a step of a chart under it
	eventOpen  = "dashcal_open"
	paramArgs  = "dashcal_args"
	paramFrom  = "dashcal_from"
	paramTo    = "dashcal_to"
	paramPlace = "dashcal_place"
)

// InstallChart makes the template of the charts in the group g, and gives it,
// as Install. The application makes its table too: Chart. A step clicked
// shows its records under the chart, in a calendar of the same connections.
func InstallChart(g *dashboard.GroupBuilder, configure ...func(t *ChartBuilder)) *dashboard.TemplateBuilder {
	k := &kit{chart: true}
	g.Template(ChartTemplate, &Chart{}, func(t *dashboard.TemplateBuilder) {
		k.t, k.p = t, t.Model().Builder()
		ConfigureMessages(k.p.I18n())
		calendar.ConfigureMessages(k.p.I18n())
		helper.EnsureMessages(k.p.I18n())
		t.Title(func(ctx context.Context) string { return GetMessages(ctx).Chart }).
			Size(dashboard.Full).
			Anywhere().
			// (what is done in the calendar of a step is seen when it is loaded again)
			TTL(time.Nanosecond).
			Stateful().
			Allowed(func(r *http.Request) bool { return len(k.listings(&web.EventContext{R: r})) > 0 }).
			AllowedFor(func(r *http.Request, obj dashboard.Instance) bool { return k.sees(r, obj.(*Chart).Connections) }).
			Load(k.loadChart)
		k.chartForm()
		t.Model().RegisterEventFunc(eventOpen, k.open)
		for _, f := range configure {
			f(&ChartBuilder{t, k})
		}
	})
	k.cal = newCalendar().Layers(source, k.stepLayers)
	k.t.Model().Use(k.cal)
	return k.t
}

// place are the records a listing is under: one of those a connection adds up.
type place struct {
	// key tells it from the others, whatever the listing under it
	key  string
	ids  []model.ID
	recs []any
	// fixed are how many of them are the panel's
	fixed int
	title string
}

// of is the connection c of the place alone.
func (p place) of(c Connection) Connection {
	c.All, c.Parents = false, make([]string, len(p.ids))
	for i := p.fixed; i < len(p.ids); i++ {
		c.Parents[i] = p.ids[i].String()
	}
	return c
}

// only are the records chosen of o.
func (o *Chart) only() []string {
	return slices.DeleteFunc(strings.Split(o.Only, ","), func(s string) bool { return s == "" })
}

// places are the records the listing mb of the connection c is under, in the
// scope s: those of the panel and, where it is of all of them (All), each one
// the user may list and whose listing of mb they may — at most limit, one
// more when there are more (0: all). problem, why there are none; denied:
// they may see none.
func (k *kit) places(ctx *web.EventContext, s dashboard.Scope, mb *presets.ModelBuilder, c Connection, limit int, only ...string) (out []place, problem string, denied bool) {
	msgs, above := GetMessages(ctx.Context()), mb.Parents()
	if !c.All {
		ps := k.parents(ctx, s, mb, c.Parents)
		switch {
		case ps.denied:
			return nil, "", true
		case ps.gone:
			return nil, put(msgs.ParentGone, above[len(ps.ids)].TTitle(ctx.Context())), false
		case ps.missing:
			return nil, put(msgs.ParentMissing, above[len(ps.ids)].TTitle(ctx.Context())), false
		}
		return []place{k.place(ctx, above, place{ids: ps.ids, recs: ps.recs, fixed: ps.fixed})}, "", false
	}
	panel, ids := k.t.ScopeRecords(s)
	start := place{}
	for i, p := range above {
		if i >= len(panel) || panel[i] != p {
			break
		}
		start.ids, start.recs, start.fixed = append(start.ids, ids[i]), append(start.recs, nil), i+1
	}
	listed := start.fixed == len(above)
	var walk func(p place) error
	walk = func(p place) error {
		i := len(p.ids)
		if limit > 0 && len(out) > limit {
			return nil
		}
		if i == len(above) {
			if !calendar.Of(mb).Denied(ctx, p.ids...) {
				out = append(out, k.place(ctx, above, p))
			}
			return nil
		}
		if above[i].Permissioner().Lister(ctx.R, p.ids...).Denied() {
			return nil
		}
		listed = true
		recs, err := recordsOf(ctx, above[i], p.ids)
		if err != nil {
			return err
		}
		for _, rec := range recs {
			id := above[i].MustRecordID(rec)
			if i == start.fixed && len(only) > 0 && !slices.Contains(only, id.String()) {
				continue
			}
			n := p
			n.ids, n.recs = append(slices.Clone(p.ids), id), append(slices.Clone(p.recs), rec)
			if err := walk(n); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(start); err != nil {
		return nil, err.Error(), false
	}
	return out, "", !listed || (len(out) == 0 && start.fixed == len(above))
}

// place is p with its key and its title: that of the record the listing is
// under, after those of the others that are not the panel's.
func (k *kit) place(ctx *web.EventContext, above []*presets.ModelBuilder, p place) place {
	var keys, titles []string
	for i, id := range p.ids {
		keys = append(keys, above[i].ID()+":"+id.String())
		if i >= p.fixed && p.recs[i] != nil {
			titles = append(titles, above[i].RecordTitle(p.recs[i], ctx))
		}
	}
	p.key, p.title = strings.Join(keys, "/"), strings.Join(titles, " › ")
	return p
}

// recordsOf are the records of mb under parents the user of ctx may list, in
// the order of its listing.
func recordsOf(ctx *web.EventContext, mb *presets.ModelBuilder, parents []model.ID) ([]any, error) {
	lb := mb.Listing()
	c := *ctx
	c.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(parents)))
	_, order := lb.BuildOrderBySQL()
	recs, _, err := lb.Searcher(mb.NewModelSlice(), &presets.SearchParams{Context: c.R.Context(), Page: 1, PerPage: maxPlaces + 1,
		OrderBy: order, SQLConditions: lb.GetConditions()}, &c)
	if err != nil {
		return nil, fmt.Errorf("dashcal: the records of %s: %w", mb.ID(), err)
	}
	return sliceOf(recs), nil
}

// line is a connection of a chart: the sums of its records at each step, by
// the group of their unit (a currency).
type line struct {
	c      Connection
	label  string
	color  string
	cal    *calendar.Builder
	places []place
	sums   map[string][]*big.Rat
	// at are the sums of each place, by its key
	at map[string]*line
}

// lines are the connections of o the user may see, summed in the periods at;
// each with the sums of its places. Those no longer good are said (problems), and
// not summed.
func (k *kit) lines(ctx *web.EventContext, o *Chart, at []time.Time) (out []*line, problems []string) {
	scope, msgs := dashboard.ScopeOf(ctx), GetMessages(ctx.Context())
	cs := o.Connections.named()
	var ls []*calendar.Layer
	for _, c := range cs {
		ls = append(ls, &calendar.Layer{ID: c.ID, Color: c.Color})
	}
	colors := calendar.LayerColors(ls...)
	// the records above a listing connected more than once, read once
	type found struct {
		places  []place
		problem string
		denied  bool
	}
	listed := map[string]found{}
	for i, c := range cs {
		l := &line{c: c, label: c.name(ctx.Context()), color: colors[i], sums: map[string][]*big.Rat{}, at: map[string]*line{}}
		mb := k.listing(c.Listing)
		if mb == nil {
			problems = append(problems, cmp.Or(l.label, c.Listing)+": "+msgs.ListingGone)
			continue
		}
		l.cal = calendar.Of(mb)
		l.label = cmp.Or(l.label, mb.TTitlePlural(ctx.Context()))
		places, problem, denied := []place(nil), "", false
		if at, ok := listed[c.Listing]; ok && c.All {
			places, problem, denied = at.places, at.problem, at.denied
		} else if places, problem, denied = k.places(ctx, scope, mb, c, maxPlaces, o.only()...); c.All {
			listed[c.Listing] = found{places, problem, denied}
		}
		if len(places) > maxPlaces {
			problem = strings.ReplaceAll(msgs.TooMany, "{max}", fmt.Sprint(maxPlaces))
		}
		if problem != "" {
			problems = append(problems, l.label+": "+problem)
			continue
		}
		if denied {
			continue
		}
		good, refused := true, 0
		for _, p := range places {
			layer := k.layerUnder(ctx, scope, p.of(c), &parents{ids: p.ids, recs: p.recs, fixed: p.fixed})
			if layer == nil {
				refused++
				continue
			}
			if layer.Problem != "" {
				problems, good = append(problems, l.label+": "+layer.Problem), false
				break
			}
			sums, err := l.cal.Sums(ctx, layer.Source, at...)
			if errors.Is(err, perm.PermissionDenied) {
				refused++
				continue
			}
			if err != nil {
				calendar.LogLayer(c.ID, err)
				problems, good = append(problems, l.label+": "+calendar.GetMessages(ctx.Context()).LayerError), false
				break
			}
			l.places = append(l.places, p)
			own := &line{c: c, label: l.label, cal: l.cal, sums: map[string][]*big.Rat{}}
			for _, s := range sums {
				l.add(s, len(at)-1)
				own.add(s, len(at)-1)
			}
			l.at[p.key] = own
		}
		if good && (refused == 0 || len(l.places) > 0) {
			out = append(out, l)
		}
	}
	return
}

// add adds the sums s, of n steps, to those of l.
func (l *line) add(s calendar.Sum, n int) {
	to := l.sums[s.Group]
	if to == nil {
		to = make([]*big.Rat, n)
		for i := range to {
			to[i] = new(big.Rat)
		}
		l.sums[s.Group] = to
	}
	for i, raw := range s.Values {
		if r, ok := new(big.Rat).SetString(raw); ok {
			to[i].Add(to[i], r)
		}
	}
}

// values are the sums of the group, of n steps.
func (l *line) values(group string, n int) []float64 {
	out := make([]float64, n)
	for i, r := range l.sums[group] {
		out[i], _ = r.Float64()
	}
	return out
}

// unit is a group of the values of the lines — a currency —: never added to
// those of another.
type unit struct {
	group string
	calendar.Unit
}

func units(ctx *web.EventContext, ls []*line) (out []unit) {
	for _, l := range ls {
		for group := range l.sums {
			if !slices.ContainsFunc(out, func(u unit) bool { return u.group == group }) {
				out = append(out, unit{group, l.cal.UnitOf(ctx, group)})
			}
		}
	}
	slices.SortFunc(out, func(a, b unit) int {
		return cmp.Or(strings.Compare(a.Label, b.Label), strings.Compare(a.group, b.group))
	})
	return
}

// refHash tells the widget ref names from the others of the page.
func refHash(ref url.Values) string {
	f := fnv.New64a()
	_, _ = f.Write([]byte(ref.Get("panel") + "|" + ref.Get("panel_record") + "|" + ref.Get("widget")))
	return fmt.Sprintf("c%x", f.Sum64())
}

func detailPortal(ref url.Values) string { return "dashcalDetail_" + refHash(ref) }

// openStep is the event that shows the step from, to under the chart ref.
func (k *kit) openStep(ref url.Values, from, to any, place string) string {
	e := web.Plaid().URL(k.t.Model().Info().ListingHref()).EventFunc(eventOpen).
		Query(paramArgs, ref.Encode()).Query(paramFrom, from).Query(paramTo, to)
	if place != "" {
		e.Query(paramPlace, place)
	}
	return e.Go()
}

// loadChart draws the chart: one for each unit of the values.
func (k *kit) loadChart(ctx *web.EventContext, _ dashboard.Period) ([]dashboard.Block, error) {
	o, msgs := dashboard.OptionsOf[*Chart](ctx).withDefaults(), GetMessages(ctx.Context())
	if len(o.Connections) == 0 {
		return nil, dashboard.NeedsConfiguring(msgs.NoConnection)
	}
	m := movedOf(dashboard.State(ctx))
	at, current, today := o.days(ctx, k.cal, m)
	ls, problems := k.lines(ctx, o, at)
	n, ref := len(at)-1, k.t.Ref(ctx)
	labels, hints, points := make([]string, n), make([]string, n), make([]any, n)
	for i := range n {
		labels[i] = k.nameOf(ctx.Context(), o, at[i], true)
		hints[i] = k.nameOf(ctx.Context(), o, at[i], false)
		points[i] = map[string]string{"from": at[i].Format(time.DateOnly), "to": at[i+1].Format(time.DateOnly)}
	}
	var bs []dashboard.Block
	if c := k.mover(ctx, m, hints[current]); c != nil {
		bs = append(bs, &dashboard.Custom{Component: c})
	}
	if len(problems) > 0 {
		var ps h.HTMLComponents
		for _, p := range problems {
			ps = append(ps, v.VAlert(inert.Text(p)).Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact).Class("mb-2"))
		}
		bs = append(bs, &dashboard.Custom{Component: h.Div(ps...).Attr("data-dashcal-problems", len(ps))})
	}
	us := units(ctx, ls)
	if len(us) == 0 {
		us = []unit{{}}
	}
	for _, u := range us {
		c := &dashboard.Chart{Kind: dashboard.ChartKind(o.Shape), Title: strings.TrimSpace(msgs.Chart + " " + u.Label), Labels: labels, Hints: hints,
			Points: points, OnPoint: k.openStep(ref, web.Var("$event.from"), web.Var("$event.to"), ""),
			Sources: &vx.VXChartList{Title: msgs.Sources, All: msgs.AllSources, None: msgs.NoSources},
			Key:     k.storageKey(ctx, ref), Number: &u.Number, Mark: today + 1, MarkLabel: msgs.TodayMark}
		if len(us) > 1 {
			bs = append(bs, &dashboard.Heading{Text: u.Label})
		}
		if o.Total {
			c.Total = msgs.Total
		}
		for _, l := range ls {
			c.Series = append(c.Series, dashboard.Series{ID: l.c.ID, Name: l.label, Color: l.color, Off: l.c.Off, Values: l.values(u.group, n)})
		}
		bs = append(bs, c)
	}
	if k.notice != nil {
		if c := k.notice(ctx, o); c != nil {
			bs = append(bs, &dashboard.Custom{Component: c})
		}
	}
	bs = append(bs, &dashboard.Custom{Component: web.Portal().Name(detailPortal(ref))})
	return []dashboard.Block{&dashboard.Stack{Blocks: bs}}, nil
}

// storageKey is where the browser keeps what is on: of the user, of the
// widget.
func (k *kit) storageKey(ctx *web.EventContext, ref url.Values) string {
	user := ""
	if u, ok := login.CurrentUserFromRequest(ctx.R).(interface{ GetID() uuid.UUID }); ok {
		user = u.GetID().String()
	}
	return "rvq.chart:" + user + ":" + refHash(ref)
}

// step are the days from and to, and the place, the browser asks to be shown:
// of the widget args name.
func step(args url.Values) (from, to time.Time, place string, err error) {
	if from, err = time.Parse(time.DateOnly, args.Get(paramFrom)); err == nil {
		to, err = time.Parse(time.DateOnly, args.Get(paramTo))
	}
	if err == nil && !from.Before(to) {
		err = errors.New("dashcal: a step of no day")
	}
	return from, to, args.Get(paramPlace), err
}

// stepLayers are the connections of a chart in the days of a step, each a
// layer; of one place.
func (k *kit) stepLayers(ctx *web.EventContext, args url.Values) (out []*calendar.Layer, err error) {
	rctx, err := k.t.Resolve(ctx, args)
	if err != nil {
		return nil, err
	}
	from, to, at, err := step(args)
	if err != nil {
		return nil, err
	}
	o, scope := dashboard.OptionsOf[*Chart](rctx).withDefaults(), dashboard.ScopeOf(rctx)
	for _, c := range o.Connections.named() {
		mb := k.listing(c.Listing)
		if mb == nil {
			continue
		}
		places, _, _ := k.places(rctx, scope, mb, c, maxPlaces, o.only()...)
		for _, p := range places {
			if at != "" && p.key != at {
				continue
			}
			if l := k.layer(rctx, scope, p.of(c)); l != nil {
				if l.Source != nil {
					l.Source.From, l.Source.To = from, to
				}
				out = append(out, l)
			}
			break
		}
	}
	return
}

// open shows a step under the chart: its records, in a calendar; of several
// places, first what each one has.
func (k *kit) open(ctx *web.EventContext) (r web.EventResponse, err error) {
	q := ctx.R.URL.Query()
	args, err := url.ParseQuery(q.Get(paramArgs))
	if err != nil {
		return r, presets.ErrRecordNotFound
	}
	rctx, err := k.t.Resolve(ctx, args)
	if err != nil {
		return
	}
	ref := url.Values{}
	for _, name := range []string{"panel", "panel_record", "widget"} {
		if args.Has(name) {
			ref.Set(name, args.Get(name))
		}
	}
	from, to, at, err := step(q)
	if err != nil {
		return r, presets.ErrRecordNotFound
	}
	msgs, o := GetMessages(ctx.Context()), dashboard.OptionsOf[*Chart](rctx).withDefaults()
	var (
		body  h.HTMLComponent
		back  bool
		title = k.nameOf(ctx.Context(), o, from, false)
	)
	ls, _ := k.lines(rctx, o, []time.Time{from, to})
	places := placesOf(ls)
	// (of a listing under no record, or under one chosen, there is nothing to
	// tell apart)
	several := len(placesOf(slices.DeleteFunc(slices.Clone(ls), func(l *line) bool { return !l.c.All }))) > 1
	if several && at == "" {
		body = k.byPlace(rctx, o, ref, from, to, ls, places)
	} else {
		if several {
			i := slices.IndexFunc(places, func(p place) bool { return p.key == at })
			if i < 0 {
				return r, presets.ErrRecordNotFound
			}
			title, back = title+" · "+places[i].title, true
		}
		show := url.Values{paramFrom: {from.Format(time.DateOnly)}, paramTo: {to.Format(time.DateOnly)}, paramPlace: {at}}
		for name := range ref {
			show.Set(name, ref.Get(name))
		}
		body = k.cal.Component(rctx, calendar.Show{ID: refHash(ref), Source: source, Args: show, Level: calendar.List})
	}
	portal := detailPortal(ref)
	head := h.Div().Class("d-flex align-center ga-1 mb-2")
	if back {
		head.AppendChildren(iconBtn("mdi-arrow-left", msgs.Back, k.openStep(ref, from.Format(time.DateOnly), to.Format(time.DateOnly), "")).
			Attr("data-dashcal-back", true))
	}
	head.AppendChildren(
		h.Div(inert.Text(title)).Class("text-subtitle-2 flex-grow-1"),
		// closed, the chart is loaded again: a record may have been changed
		iconBtn("mdi-close", msgs.CloseDetail, `$event.currentTarget.closest("[data-dashboard-widget]")?.querySelector("[data-dashboard-refresh]")?.click()`).
			Attr("data-dashcal-close", true))
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: portal,
		Body: h.Div(head, body).Class("border-t pt-3 mt-3").Attr("data-dashcal-detail", from.Format(time.DateOnly))})
	return
}

// placesOf are the places of the lines, each once, in their order.
func placesOf(ls []*line) (out []place) {
	for _, l := range ls {
		for _, p := range l.places {
			if !slices.ContainsFunc(out, func(x place) bool { return x.key == p.key }) {
				out = append(out, p)
			}
		}
	}
	return
}

// byPlace is a table for each unit: what each place has in the days of a
// step, by connection, and all of them; one opened, its records.
func (k *kit) byPlace(ctx *web.EventContext, o *Chart, ref url.Values, from, to time.Time, ls []*line, places []place) h.HTMLComponent {
	msgs := GetMessages(ctx.Context())
	of := make([][]*line, len(places))
	for i, p := range places {
		for _, l := range ls {
			if own := l.at[p.key]; own != nil {
				of[i] = append(of[i], own)
			}
		}
	}
	out := h.Div()
	us := units(ctx, ls)
	for _, u := range us {
		// only those with something in it
		used := slices.DeleteFunc(slices.Clone(ls), func(l *line) bool { return l.values(u.group, 1)[0] == 0 })
		row := func(ls []*line, name h.HTMLComponent, bold bool) *h.HTMLTagBuilder {
			cell := h.Td
			if bold {
				cell = func(children ...h.HTMLComponent) *h.HTMLTagBuilder { return h.Th("").Children(children...) }
			}
			tr, total := h.Tr(cell(name)), 0.0
			for _, l := range used {
				x := 0.0
				if i := slices.IndexFunc(ls, func(a *line) bool { return a.c.ID == l.c.ID }); i >= 0 {
					x = ls[i].values(u.group, 1)[0]
				}
				total += x
				text := "–"
				if x != 0 {
					text = u.Number.Format(x)
				}
				tr.AppendChildren(cell(h.Text(text)).Class("text-end text-no-wrap"))
			}
			if o.Total {
				tr.AppendChildren(cell(h.Strong(u.Number.Format(total))).Class("text-end text-no-wrap"))
			}
			return tr
		}
		heads := h.Tr(h.Th(""))
		for _, l := range used {
			heads.AppendChildren(h.Th("").Children(
				h.Span("").Style("display: inline-block; width: 10px; height: 10px; border-radius: 2px; margin-right: 4px; background: "+l.color),
				inert.Text(l.label)).Class("text-end text-no-wrap"))
		}
		if o.Total {
			heads.AppendChildren(h.Th(msgs.Total).Class("text-end"))
		}
		body := h.Tbody()
		for i, p := range places {
			if !slices.ContainsFunc(of[i], func(l *line) bool { return l.values(u.group, 1)[0] != 0 }) {
				continue
			}
			open := k.openStep(ref, from.Format(time.DateOnly), to.Format(time.DateOnly), p.key)
			name := p.title
			if name == "" && len(of[i]) > 0 {
				// (under no record: a listing of its own)
				name = of[i][0].label
			}
			if p.key == "" {
				body.AppendChildren(row(of[i], inert.Text(name), false))
				continue
			}
			body.AppendChildren(row(of[i], h.Tag("button").Attr("type", "button").Class("text-primary text-start").
				Children(inert.Text(name)).Attr("@click", open).Attr("data-dashcal-place", p.key), false))
		}
		if len(us) > 1 {
			out.AppendChildren(h.Div(h.Text(u.Label)).Class("text-subtitle-2 mt-2"))
		}
		out.AppendChildren(v.VTable(h.Thead(heads), body, h.Tfoot(row(ls, h.Text(msgs.Total), true))).Density(v.DensityCompact))
	}
	if len(us) == 0 {
		out.AppendChildren(h.Div(h.Text(calendar.GetMessages(ctx.Context()).Empty)).Class("text-body-2 text-medium-emphasis"))
	}
	return out.Attr("data-dashcal-by-place", len(places))
}
