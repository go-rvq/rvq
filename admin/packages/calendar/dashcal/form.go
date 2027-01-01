package dashcal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The event of the form of a widget that draws it again: a connection added,
// taken out, moved; its listing or a record above it chosen.
const (
	eventForm = "dashcal_form"
	paramOp   = "dashcal_op"
	paramConn = "dashcal_conn"
	paramAt   = "dashcal_at"

	// opAll: of every record, or of one chosen — drawn again with it
	opAdd, opRemove, opUp, opDown, opListing, opParent, opAll = "add", "remove", "up", "down", "listing", "parent", "all"
)

// maxConnections is how many listings a widget has at most.
const maxConnections = 12

func (k *kit) form() {
	mb := k.t.Model()
	// (the labels of its fields are of the module too: CalendarPeriod…)
	mb.SetLabel("Calendar").SetPluralLabel("Calendars").SetModuleKey(MessagesKey)
	ed := mb.Editing("Title", "Period", "Level", "Connections")
	ed.Field("Period").ComponentFunc(k.periodField).SetterFunc(periodSetter)
	ed.Field("Level").ComponentFunc(k.levelField).SetterFunc(levelSetter)
	ed.Field("Connections").ComponentFunc(k.connectionsField).SetterFunc(connectionsSetter)
	ed.Validators.AppendFunc(k.validate)
	k.t.FormEvent(eventForm, k.change, paramOp, paramConn, paramAt)
}

type item struct {
	Title string `json:"title"`
	Value string `json:"value"`
}

func selectOf(label string, items []item, key, value string) *v.VSelectBuilder {
	return v.VSelect().Label(label).Items(items).ItemTitle("title").ItemValue("value").
		Variant(v.VariantOutlined).Density(v.DensityCompact).HideDetails(true).Attr(web.VField(key, value)...)
}

func (k *kit) periodField(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	o, msgs := field.Obj.(*Widget), GetMessages(ctx.Context())
	var items []item
	for _, p := range periods {
		items = append(items, item{msgs.period(p), p})
	}
	day := func(key, label, value string) h.HTMLComponent {
		return v.VTextField().Type("date").Label(label).Variant(v.VariantOutlined).Density(v.DensityCompact).HideDetails(true).
			Attr(web.VField(key, value)...)
	}
	comp := h.Div(
		selectOf(field.Label, items, field.FormKey, o.Period).Attr("data-dashcal-period", true),
		h.Div(day("From", msgs.From, o.From), day("To", msgs.To, o.To)).Class("d-flex ga-2 mt-3").
			Attr("v-if", fmt.Sprintf("form[%s] === %s", h.JSONString(field.FormKey), h.JSONString(Custom))),
	).Class("mb-4")
	return withErrors(comp, field.Errors)
}

func withErrors(comp *h.HTMLTagBuilder, errs []string) h.HTMLComponent {
	for _, e := range errs {
		comp.AppendChildren(v.VAlert(inert.Text(e)).Type("error").Variant(v.VariantTonal).Density(v.DensityCompact).Class("mt-2"))
	}
	return comp
}

// given is the value of key in the form; ok false: not sent.
func given(ctx *web.EventContext, key string) (string, bool) {
	s, ok := ctx.R.Form[key]
	if !ok || len(s) == 0 {
		return "", false
	}
	return s[0], true
}

func periodSetter(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
	o := obj.(*Widget)
	if s, ok := given(ctx, field.FormKey); ok && slices.Contains(periods, s) {
		o.Period = s
	}
	for key, to := range map[string]*string{"From": &o.From, "To": &o.To} {
		if s, ok := given(ctx, key); ok {
			if _, err := time.Parse(time.DateOnly, s); err != nil {
				s = ""
			}
			*to = s
		}
	}
	return nil
}

var levels = []calendar.Level{calendar.Month, calendar.Week, calendar.Day, calendar.Year, calendar.List, calendar.Table}

func (k *kit) levelField(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	o, words := field.Obj.(*Widget), calendar.GetMessages(ctx.Context())
	var items []item
	for _, l := range levels {
		items = append(items, item{words.LevelName(l), string(l)})
	}
	value := o.Level
	if value == "" {
		value = string(levels[0])
	}
	return h.Div(selectOf(field.Label, items, field.FormKey, value).Attr("data-dashcal-level", true)).Class("mb-4")
}

func levelSetter(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
	if s, ok := given(ctx, field.FormKey); ok && slices.Contains(levels, calendar.Level(s)) {
		obj.(*Widget).Level = s
	}
	return nil
}

// key is the key in the form of what of the connection id.
func key(id, what string) string { return "Connections." + id + "." + what }

// connectionsSetter reads the connections of the form: their ids, in order,
// then each by its id.
func connectionsSetter(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
	list, ok := given(ctx, field.FormKey)
	if !ok {
		return nil
	}
	o := connectionsOf(obj)
	// (another slice: of a configuration of the program's, this one is the
	// program's)
	var out Connections
	for _, id := range strings.Split(list, ",") {
		if id == "" || len(out) == maxConnections {
			continue
		}
		c := Connection{ID: id}
		get := func(what string) string { s, _ := given(ctx, key(id, what)); return strings.TrimSpace(s) }
		c.Listing, c.Name, c.Color, c.Date = get("Listing"), get("Name"), get("Color"), get("Date")
		// (of no listing yet, its card does not ask it: it begins on)
		on, asked := given(ctx, key(id, "On"))
		c.Off = asked && on != "true"
		q := url.Values{}
		if f, err := url.ParseQuery(get("Filter")); err == nil {
			for name, vs := range f {
				if strings.HasPrefix(name, presets.FilterKeyPrefix) || name == presets.ActiveFilterTabQueryKey {
					q[name] = vs
				}
			}
		}
		if tab, ok := given(ctx, key(id, "Tab")); ok {
			q.Set(presets.ActiveFilterTabQueryKey, tab)
		}
		c.Filter = q.Encode()
		c.All = get("All") == "true"
		for i := range 10 {
			s, ok := given(ctx, key(id, fmt.Sprint("Parent", i)))
			if !ok {
				break
			}
			c.Parents = append(c.Parents, s)
		}
		out = append(out, c)
	}
	*o = out.named()
	return nil
}

// change is what the events of the form do.
func (k *kit) change(ctx *web.EventContext, obj dashboard.Instance) error {
	o, q := connectionsOf(obj), ctx.R.URL.Query()
	cs := o.named()
	i := slices.IndexFunc(cs, func(c Connection) bool { return c.ID == q.Get(paramConn) })
	op := q.Get(paramOp)
	if op == opAdd {
		if len(cs) < maxConnections {
			b := make([]byte, 5)
			_, _ = rand.Read(b)
			c := Connection{ID: "c" + hex.EncodeToString(b)}
			if ms := k.listings(ctx); len(ms) == 1 {
				c.Listing = ms[0].ID()
			}
			cs = append(cs, c)
		}
		*o = cs
		return nil
	}
	if i < 0 {
		return presets.ErrRecordNotFound
	}
	switch op {
	case opRemove:
		cs = slices.Delete(cs, i, i+1)
	case opUp, opDown:
		j := i + map[string]int{opUp: -1, opDown: 1}[op]
		if j >= 0 && j < len(cs) {
			cs[i], cs[j] = cs[j], cs[i]
		}
	case opListing:
		// what was of the other listing goes
		cs[i].Date, cs[i].Filter, cs[i].Parents, cs[i].All = "", "", nil, false
	case opParent:
		var at int
		_, _ = fmt.Sscan(q.Get(paramAt), &at)
		if at >= 0 && at+1 < len(cs[i].Parents) {
			cs[i].Parents = slices.Clone(cs[i].Parents[:at+1])
		}
	}
	*o = cs
	return nil
}

func (k *kit) connectionsField(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	msgs := GetMessages(ctx.Context())
	scope, _ := k.t.FormScope(ctx)
	ask := func(op, id string, more ...any) string {
		e := k.t.FormEventScript(ctx, eventForm).Query(paramOp, op).Query(paramConn, id)
		for i := 0; i < len(more); i += 2 {
			e.Query(more[i].(string), more[i+1])
		}
		return e.Go()
	}
	cs := connectionsOf(field.Obj).named()
	ids := make([]string, len(cs))
	for i, c := range cs {
		ids[i] = c.ID
	}
	box := h.Div(
		h.Div(h.Text(field.Label)).Class("text-subtitle-2 mb-1"),
		h.Input("").Type("hidden").Attr(web.VField(field.FormKey, strings.Join(ids, ","))...),
	).Class("mb-4").Attr("data-dashcal-connections", len(cs))
	ms := k.listings(ctx)
	for i, c := range cs {
		box.AppendChildren(k.connection(ctx, scope, ms, c, i, len(cs), ask))
	}
	if len(cs) == 0 {
		box.AppendChildren(h.Div(h.Text(msgs.NoConnection)).Class("text-body-2 text-medium-emphasis mb-2"))
	}
	if len(cs) < maxConnections {
		box.AppendChildren(v.VBtn(msgs.Connect).PrependIcon("mdi-plus").Variant(v.VariantTonal).Size(v.SizeSmall).
			Attr("@click", ask(opAdd, "")).Attr("data-dashcal-add", true))
	}
	return withErrors(box, field.Errors)
}

func iconBtn(icon, label, click string) *v.VBtnBuilder {
	return v.VBtn("").Icon(true).Size(v.SizeSmall).Density(v.DensityComfortable).Variant(v.VariantText).
		Children(v.VIcon(icon)).Attr("title", label, "aria-label", label, "@click", click)
}

// connection is the form of the connection c, the i-th of n.
func (k *kit) connection(ctx *web.EventContext, scope dashboard.Scope, ms []*presets.ModelBuilder, c Connection, i, n int, ask func(op, id string, more ...any) string) h.HTMLComponent {
	msgs := GetMessages(ctx.Context())
	mb := k.listing(c.Listing)
	var items []item
	for _, m := range ms {
		items = append(items, item{listingTitle(ctx, m), m.ID()})
	}
	if c.Listing != "" && !slices.ContainsFunc(ms, func(m *presets.ModelBuilder) bool { return m.ID() == c.Listing }) {
		// kept, and said: gone, or not the user's to list
		items = append(items, item{c.Listing + " — " + msgs.ListingGone, c.Listing})
	}
	head := h.Div(
		h.Div(selectOf(msgs.Listing, items, key(c.ID, "Listing"), c.Listing).
			Attr("@update:model-value", ask(opListing, c.ID)).Attr("data-dashcal-listing", c.ID)).Class("flex-grow-1").Style("min-width: 0"),
	).Class("d-flex align-center ga-1")
	if n > 1 {
		head.AppendChildren(
			iconBtn("mdi-chevron-up", msgs.MoveUp, ask(opUp, c.ID)).Disabled(i == 0),
			iconBtn("mdi-chevron-down", msgs.MoveDown, ask(opDown, c.ID)).Disabled(i == n-1))
	}
	head.AppendChildren(iconBtn("mdi-close", msgs.Disconnect, ask(opRemove, c.ID)).Attr("data-dashcal-remove", c.ID))
	card := h.Div(head).Class("border rounded pa-3 mb-3 d-flex flex-column ga-3").Attr("data-dashcal-connection", c.ID)
	if mb == nil {
		return card
	}

	ps := k.parents(ctx, scope, mb, c.Parents)
	if k.chart && ps.fixed < len(mb.Parents()) {
		// the records above it: one, chosen below, or all of them
		all := "false"
		if c.All {
			all = "true"
		}
		card.AppendChildren(v.VCheckbox().Label(put(msgs.AllRecords, mb.Parent().TTitlePlural(ctx.Context()))).
			Density(v.DensityCompact).HideDetails(true).TrueValue("true").FalseValue("false").
			Attr(web.VField(key(c.ID, "All"), all)...).Attr("@update:model-value", ask(opAll, c.ID)).Attr("data-dashcal-all", c.ID))
		if c.All {
			// its filters are those of any of them
			places, _, _ := k.places(ctx, scope, mb, c, 1)
			if len(places) > 0 {
				ps.ids, ps.recs = places[0].ids, places[0].recs
			}
		}
	}
	for j, p := range mb.Parents() {
		if j < ps.fixed {
			// the panel's: sent as none
			card.AppendChildren(h.Input("").Type("hidden").Attr(web.VField(key(c.ID, fmt.Sprint("Parent", j)), "")...))
			continue
		}
		if j > len(ps.ids) || c.All {
			break
		}
		value := ""
		if j < len(c.Parents) {
			value = c.Parents[j]
		}
		sel := helper.RecordSelect(p).Parents(ps.ids[:j]...).Value(value).
			Attr(web.VField(key(c.ID, fmt.Sprint("Parent", j)), value)...).
			OnChange(ask(opParent, c.ID, paramAt, j)).Component(ctx)
		if sel == nil {
			card.AppendChildren(v.VAlert(h.Text(msgs.NoAccess)).Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact))
			return card
		}
		card.AppendChildren(h.Div(sel).Attr("data-dashcal-parent", fmt.Sprintf("%s-%d", c.ID, j)))
	}

	name := v.VTextField().Label(msgs.Name).Attr("placeholder", mb.TTitlePlural(ctx.Context())).Attr("persistent-placeholder", true).
		Variant(v.VariantOutlined).Density(v.DensityCompact).HideDetails(true).Attr(web.VField(key(c.ID, "Name"), c.name(ctx.Context()))...)
	row := h.Div(h.Div(name).Style("flex: 1 1 180px; min-width: 0")).Class("d-flex flex-wrap ga-3")
	cal := calendar.Of(mb)
	if fields := cal.DateFields(); len(fields) > 1 || c.Date != "" {
		var dates []item
		for _, f := range fields {
			dates = append(dates, item{mb.FieldLabel(mb.Listing().GetFieldOrDefault(f), ctx), f})
		}
		value := c.Date
		if value == "" {
			value = fields[0]
		}
		if !slices.Contains(fields, value) {
			dates = append(dates, item{value + " — " + msgs.DateGone, value})
		}
		row.AppendChildren(h.Div(selectOf(msgs.Date, dates, key(c.ID, "Date"), value)).Style("flex: 1 1 180px; min-width: 0"))
	}
	card.AppendChildren(row, k.colors(ctx, c))
	if len(ps.ids) == len(mb.Parents()) {
		card.AppendChildren(k.filters(ctx, mb, ps, c)...)
	} else if c.Filter != "" {
		card.AppendChildren(h.Input("").Type("hidden").Attr(web.VField(key(c.ID, "Filter"), c.Filter)...))
	}
	on := "true"
	if c.Off {
		on = "false"
	}
	card.AppendChildren(v.VCheckbox().Label(msgs.BeginsOn).Density(v.DensityCompact).HideDetails(true).
		TrueValue("true").FalseValue("false").Attr(web.VField(key(c.ID, "On"), on)...))
	return card
}

// listingTitle is the name of a listing among the others: of a nested one,
// after those it is under.
func listingTitle(ctx *web.EventContext, mb *presets.ModelBuilder) string {
	s := ""
	for _, p := range mb.Parents() {
		s += p.TTitlePlural(ctx.Context()) + " › "
	}
	return s + mb.TTitlePlural(ctx.Context())
}

// colors is the choice of the color of c: automatic, or one of a few.
func (k *kit) colors(ctx *web.EventContext, c Connection) h.HTMLComponent {
	msgs, form := GetMessages(ctx.Context()), "form["+h.JSONString(key(c.ID, "Color"))+"]"
	cs := calendar.Palette()
	if c.Color != "" && !slices.Contains(cs, strings.ToLower(c.Color)) {
		cs = append([]string{c.Color}, cs...)
	}
	out := h.Div(
		h.Span(msgs.Color).Class("text-body-2 me-1"),
		h.Input("").Type("hidden").Attr(web.VField(key(c.ID, "Color"), c.Color)...),
		v.VBtn(msgs.Automatic).Size(v.SizeSmall).Attr(":variant", form+" ? 'text' : 'tonal'").
			Attr(":aria-pressed", "!"+form).Attr("@click", form+" = ''"),
	).Class("d-flex flex-wrap align-center ga-1").Attr("role", "group", "aria-label", msgs.Color)
	for _, color := range cs {
		js := h.JSONString(color)
		css := calendar.CSSColor(color)
		if css == "" {
			continue
		}
		out.AppendChildren(h.Tag("button").Attr("type", "button").
			Style("width: 24px; height: 24px; border-radius: 50%; background: "+css).
			Attr(":style", fmt.Sprintf("%s === %s ? 'outline: 2px solid currentColor; outline-offset: 2px' : ''", form, js)).
			Attr(":aria-pressed", form+" === "+js).Attr("title", color, "aria-label", msgs.Color+" "+color).
			Attr("@click", form+" = "+js).Attr("data-dashcal-color", color))
	}
	return out
}

// filters are those of the listing of c: its tabs, its filters.
func (k *kit) filters(ctx *web.EventContext, mb *presets.ModelBuilder, ps parents, c Connection) (out []h.HTMLComponent) {
	msgs := GetMessages(ctx.Context())
	f, err := mb.Listing().FilterOf(ctx, c.Filter, ps.ids...)
	if err != nil {
		return nil
	}
	if len(f.Unknown) > 0 {
		out = append(out, v.VAlert(h.Text(msgs.FilterGone)).Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact).
			Attr("data-dashcal-filter-gone", c.ID))
	}
	if len(f.Tabs) > 0 {
		items, tab := []item{{msgs.NoTab, ""}}, ""
		for _, t := range f.Tabs {
			if t.ID != "" {
				items = append(items, item{t.Label, t.ID})
			}
		}
		if f.Tab != nil {
			tab = f.Tab.ID
		}
		if len(items) > 1 {
			out = append(out, selectOf(msgs.Tab, items, key(c.ID, "Tab"), tab).Attr("data-dashcal-tab", c.ID))
		}
	}
	if len(f.Data) > 0 {
		k2 := key(c.ID, "Filter")
		q, _ := url.ParseQuery(c.Filter)
		q.Del(presets.ActiveFilterTabQueryKey)
		out = append(out, h.Div(
			h.Input("").Type("hidden").Attr(web.VField(k2, q.Encode())...),
			h.Div(h.Text(msgs.Filters)).Class("text-body-2"),
			vx.VXFilter(f.Data).UpdateModelValue(fmt.Sprintf("form[%s] = $event.encodedFilterData", h.JSONString(k2))),
		).Attr("data-dashcal-filters", c.ID))
	}
	return
}

// validate says what is missing of the widget: nothing is saved that would
// then show another thing.
func (k *kit) validate(obj any, _ presets.FieldModeStack, ctx *web.EventContext) (err web.ValidationErrors) {
	o, ok := obj.(*Widget)
	if !ok {
		return
	}
	if o.Period == Custom && o.From != "" && o.To != "" && o.To < o.From {
		err.FieldError("Period", GetMessages(ctx.Context()).BadPeriod)
	}
	k.validateConnections(o.Connections, ctx, &err)
	return
}

// validateConnections says what is missing of the connections cs.
func (k *kit) validateConnections(cs Connections, ctx *web.EventContext, err *web.ValidationErrors) {
	msgs := GetMessages(ctx.Context())
	if len(cs) == 0 {
		err.FieldError("Connections", msgs.NoConnection)
		return
	}
	scope, ok := k.t.FormScope(ctx)
	if !ok {
		err.GlobalError(errors.New(msgs.NoAccess).Error())
		return
	}
	for _, c := range cs.named() {
		if c.Listing == "" {
			err.FieldError("Connections", msgs.NoListing)
			continue
		}
		if c.All && k.chart {
			if mb := k.listing(c.Listing); mb != nil {
				places, problem, denied := k.places(ctx, scope, mb, c, 1)
				switch {
				case problem != "":
					err.FieldError("Connections", c.name(ctx.Context())+": "+problem)
				case denied:
					err.FieldError("Connections", msgs.NoAccess)
				case len(places) > 0:
					c = places[0].of(c)
				}
				if len(places) == 0 {
					continue
				}
			}
		}
		l := k.layer(ctx, scope, c)
		switch {
		case l == nil:
			err.FieldError("Connections", msgs.NoAccess)
		case l.Problem != "":
			err.FieldError("Connections", l.Label+": "+l.Problem)
		}
	}
}
