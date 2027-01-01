package calendar

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// narrow is the width of the calendar (of it, not of the screen: a widget of
// half a page) under which a month shows marks, and the list of a day.
const narrow = 560

// layersWide is the width of the calendar from which the list of its layers
// is beside it, open.
const layersWide = 800

// draw is the calendar s, or why it could not be.
func (b *Builder) draw(ctx *web.EventContext, s Show, sel string) h.HTMLComponent {
	msgs := GetMessages(ctx.Context())
	fail := func(err error) h.HTMLComponent {
		text := msgs.Error
		if errors.Is(err, perm.PermissionDenied) {
			text = msgs.Denied
		} else {
			log.Printf("calendar %s: %v", s.ID, err)
		}
		return v.VAlert(h.Text(text)).Type("error").Variant(v.VariantTonal).Density(v.DensityCompact).
			Attr("data-calendar-error", s.ID)
	}
	c, err := b.context(ctx, s, sel)
	if err != nil {
		return fail(err)
	}
	pg, err := c.load()
	if err != nil {
		return fail(err)
	}
	var body h.HTMLComponent
	switch c.Level {
	case Day:
		body = c.dayView(pg)
	case Week:
		body = c.weekView(pg)
	case Year:
		body = c.yearView(pg)
	case List:
		body = c.listView(pg)
	case Table:
		body = c.tableView(pg)
	default:
		body = c.monthView(pg)
	}
	if c.listed() {
		body = h.Div(c.layersList(), h.Div(body).Class("rvq-cal-main")).Class("rvq-cal-with")
		if s.first && !b.keepsHere() {
			body = h.Components(c.restore(), body)
		}
	}
	root := h.Div(style, c.problems(), c.bar(pg), body, c.selectionBar()).Class("rvq-cal").
		Attr("data-calendar", c.ID).Attr("data-calendar-level", string(c.Level)).
		Attr("data-calendar-date", c.Date.Format(dayLayout))
	root.AppendChildren(h.Tag("button").Attr("type", "button", "hidden", true, "@click", c.Reload()).Attr("data-calendar-reload", c.ID))
	if c.markable() {
		root.Attr("@keydown.esc", fmt.Sprintf("%s.on && ($event.stopPropagation(), %s)", sel, c.EndSelection()))
	}
	return root
}

// markable says some record shown may be marked.
func (c *Context) markable() bool {
	return slices.ContainsFunc(c.shown(), func(l *Context) bool { return l.Source.Mark != nil })
}

func iconBtn(icon, label string) *v.VBtnBuilder {
	return v.VBtn("").Icon(true).Size(v.SizeSmall).Density(v.DensityComfortable).Variant(v.VariantText).
		Children(v.VIcon(icon)).Attr("title", label, "aria-label", label)
}

// bar is the navigation, the name of the period, its totals, the levels.
func (c *Context) bar(pg *page) h.HTMLComponent {
	lim := c.limits()
	move := func(n int) (time.Time, bool) {
		to := step(c.Level, c.Date, n)
		return to, lim.meets(periodOf(c.Level, to, c.firstWeekday()))
	}
	nav := func(icon, label, name string, n int) h.HTMLComponent {
		to, ok := move(n)
		e := c.goTo(c.Level, to)
		if c.Level.paged() {
			ok = c.pageNo+n >= 1 && c.pageNo+n <= pg.pages
			e = c.goTo(c.Level, c.Date).Query(paramPage, c.pageNo+n)
		}
		return iconBtn(icon, label).Disabled(!ok).Attr("@click", e.Go()).
			Attr("data-calendar-nav", name)
	}
	title := ""
	if c.Level.paged() {
		if len(pg.list) > 0 {
			title = c.msgs.pageOf(pg.from+1, pg.from+len(pg.list), pg.count)
		}
	} else {
		title = c.msgs.period(c.Context(), c.Level, pg.period)
	}
	items := h.HTMLComponents{
		h.Div(
			nav("mdi-chevron-left", c.msgs.Previous, "prev", -1),
			v.VBtn(c.msgs.Today).Size(v.SizeSmall).Variant(v.VariantText).Disabled(!c.Level.paged() && !lim.has(c.Today)).
				Attr("@click", c.goTo(c.Level, c.Today).Go()).Attr("data-calendar-nav", "today"),
			nav("mdi-chevron-right", c.msgs.Next, "next", 1),
		).Class("d-flex align-center flex-shrink-0"),
		h.Div(h.Text(title)).Class("rvq-cal-title").
			Attr("data-calendar-title", true),
		h.Div(c.totals(pg.total)...).Class("rvq-cal-totals").Attr("data-calendar-total", pg.count),
		v.VSpacer(),
	}
	if c.listed() {
		items = append(items, c.layersButton())
	}
	if c.markable() {
		items = append(items,
			iconBtn("mdi-checkbox-multiple-marked-outline", c.msgs.Select).Attr("v-if", "!"+c.selection+".on").
				Attr("@click", c.selection+".on = true").Attr("data-calendar-select", true),
			iconBtn("mdi-close", c.msgs.EndSelection).Attr("v-else", true).
				Attr("@click", c.EndSelection()).Attr("data-calendar-select-end", true))
	}
	if len(c.Builder.levels) > 1 {
		var ls h.HTMLComponents
		for _, l := range c.Builder.levels {
			btn := v.VBtn(c.msgs.level(l)).Size(v.SizeSmall).Variant(v.VariantText).
				Attr("@click", c.goTo(l, c.Date).Go()).Attr("data-calendar-to-level", string(l)).
				Attr("aria-pressed", strconv.FormatBool(l == c.Level))
			if l == c.Level {
				btn.Variant(v.VariantTonal).Color("primary")
			}
			if l == Table && !c.tabular() {
				// (the reason is of what is around it: a disabled button has none)
				ls = append(ls, h.Span("").Children(btn.Disabled(true)).Attr("title", c.msgs.NoTable))
				continue
			}
			ls = append(ls, btn)
		}
		items = append(items, h.Div(ls...).Class("rvq-cal-levels").Attr("role", "group", "aria-label", c.msgs.Levels))
	}
	return h.Div(items...).Class("rvq-cal-bar")
}

func (c *Context) totals(ts []TotalValue) (out []h.HTMLComponent) {
	for _, t := range ts {
		title := t.Label
		if t.GroupLabel != "" {
			title = strings.TrimSpace(title + " " + t.GroupLabel)
		}
		s := inert.Text(t.Text).Class("text-no-wrap").Attr("data-calendar-sum", t.Name)
		if t.Color != "" {
			s.Class("text-" + t.Color)
		}
		if title != "" {
			s.Attr("title", title)
		}
		out = append(out, s)
	}
	return
}

// label is what a screen reader says of the part k: its name, how many — of
// each layer —, totals.
func (c *Context) label(name, k string, pg *page) string {
	var how []string
	if c.several {
		for _, l := range c.shown() {
			if n := l.pg.counts[k]; n > 0 {
				how = append(how, l.layerName()+", "+c.msgs.count(n))
			}
		}
	} else if n := pg.counts[k]; n > 0 {
		how = append(how, c.msgs.count(n))
	}
	s := name
	if len(how) > 0 {
		s += ": " + strings.Join(how, "; ")
	}
	for _, t := range pg.totals[k] {
		s += ", " + strings.TrimSpace(t.Label+" "+t.Text)
	}
	return s
}

// record is a record to be drawn.
type record struct {
	Item
	c    *Context
	id   string
	mark *Mark
}

func (c *Context) record(obj any) (r record) {
	mb := c.Builder.mb
	r.c = c
	r.id = mb.MustRecordID(obj).String()
	if c.Builder.item != nil {
		r.Item = c.Builder.item(c, obj)
	}
	if r.Text == "" {
		r.Text = mb.RecordTitle(obj, c.EventContext)
	}
	if r.Icon == "" && c.Layer != nil {
		r.Icon = c.Layer.Icon
	}
	if r.Open == "" && mb.Info().HasDetailing() && mb.CanDetailObj(obj, c.EventContext) &&
		!mb.Permissioner().ReqObjectReader(c.R, obj).Denied() {
		r.Open = c.openDetail(mb.Info().DetailingHref(r.id, c.Source.Parents...))
	}
	if c.Source.Mark != nil {
		m := c.Source.Mark(c, obj)
		r.mark = &m
	}
	return
}

// blocked is the expression of why the record may not be marked now ("" it
// may): its own reason; of several layers, that it is of another listing than
// the first marked; or its group.
func (c *Context) blocked(m *Mark) string {
	if m.Reason != "" {
		return h.JSONString(m.Reason)
	}
	why := m.GroupReason
	if why == "" {
		why = c.msgs.OtherGroup
	}
	g := h.JSONString(m.Group)
	group := fmt.Sprintf("((Object.values(%s.items)[0] || {group: %s}).group === %s ? '' : %s)", c.selection, g, g, h.JSONString(why))
	if c.Layer == nil {
		return group
	}
	of := h.JSONString(c.scope)
	return fmt.Sprintf("((Object.values(%s.items)[0] || {of: %s}).of === %s ? %s : %s)", c.selection, of, of, group, h.JSONString(c.msgs.OtherListing))
}

func (c *Context) markOf(id string) string { return c.selection + ".items[" + h.JSONString(id) + "]" }

// marked is the expression of whether the record id is: ids of several
// listings may be the same.
func (c *Context) marked(id string) string {
	if c.Layer == nil {
		return c.markOf(id)
	}
	return fmt.Sprintf("((%s || {}).of === %s)", c.markOf(id), h.JSONString(c.scope))
}

func (c *Context) toggle(r record) string {
	item := map[string]any{"group": r.mark.Group, "data": r.mark.Data}
	if c.Layer != nil {
		item["of"], item["in"] = c.scope, c.showing(r.id)
	}
	return fmt.Sprintf("%s ? (delete %[2]s) : (%[3]s || (%[2]s = %[4]s))", c.marked(r.id), c.markOf(r.id), c.blocked(r.mark), h.JSONString(item))
}

// showing are the layers that show the record id of the listing of c.
func (c *Context) showing(id string) (out []string) {
	for _, l := range c.root.shown() {
		if l.scope == c.scope && (l == c || l.pg.has(l, id)) {
			out = append(out, l.Layer.ID)
		}
	}
	return
}

func (pg *page) has(c *Context, id string) bool {
	if pg.ids == nil {
		pg.ids = map[string]bool{}
		for _, rs := range pg.records {
			for _, e := range rs {
				pg.ids[c.Builder.mb.MustRecordID(e.obj).String()] = true
			}
		}
	}
	return pg.ids[id]
}

// of gives what draws the record r the color and the name of its layer.
func (r record) of(el *h.HTMLTagBuilder) *h.HTMLTagBuilder {
	if r.c.Layer == nil {
		return el
	}
	return el.Class("rvq-cal-of").Style(r.c.paint()).Attr("data-calendar-of", r.c.Layer.ID).
		AppendChildren(h.Span("").Children(inert.Text(r.c.layerName())).Class("d-sr-only"))
}

// box is what marks the record r, in the selection.
func (c *Context) box(r record) h.HTMLComponent {
	return h.Tag("input").Attr("type", "checkbox").Class("rvq-cal-box").
		Attr("v-if", c.selection+".on").Attr(":checked", "!!"+c.marked(r.id)).
		Attr(":disabled", "!"+c.marked(r.id)+" && !!"+c.blocked(r.mark)).
		Attr("@change", c.toggle(r)).Attr("@click.stop", "void 0").
		Attr("aria-label", strings.ReplaceAll(c.msgs.MarkRecord, "{title}", r.Text)).
		Attr("data-calendar-mark", r.id)
}

// line is a record in a list: a click opens it; in the selection, marks it.
func (c *Context) line(obj any) h.HTMLComponent {
	r := c.record(obj)
	var kids h.HTMLComponents
	if r.mark != nil {
		kids = append(kids, c.box(r))
	}
	if r.Icon != "" {
		kids = append(kids, v.VIcon(r.Icon).Size(v.SizeSmall).Color(r.Color).Class(r.tint()))
	}
	text := inert.Text(r.Text).Class("rvq-cal-text")
	if r.Open != "" {
		// (a button of its own for the keyboard; the line, for the pointer)
		text = h.Tag("button").Attr("type", "button").Class("rvq-cal-text rvq-cal-link").Children(inert.Text(r.Text))
	}
	kids = append(kids, text)
	if r.Detail != "" {
		d := inert.Text(r.Detail).Class("rvq-cal-detail")
		if r.Color != "" {
			d.Class("text-" + r.Color)
		}
		kids = append(kids, d)
	}
	if r.Actions != nil {
		acts := h.Div(r.Actions).Class("d-flex align-center flex-shrink-0").Attr("@click.stop", "void 0").
			Attr("data-calendar-actions", r.id)
		if r.mark != nil {
			acts.Attr("v-if", "!"+c.selection+".on")
		}
		kids = append(kids, acts)
	}
	line := r.of(h.Div(kids...).Class("rvq-cal-line").Attr("data-calendar-record", r.id))
	if r.Muted {
		line.Class("rvq-cal-muted")
	}
	switch {
	case r.mark != nil && r.Open != "":
		line.Attr("@click", c.selection+".on ? ("+c.toggle(r)+") : ("+r.Open+")")
	case r.mark != nil:
		line.Attr("@click", c.selection+".on && ("+c.toggle(r)+")")
	case r.Open != "":
		line.Attr("@click", r.Open)
	}
	if r.mark != nil {
		line.Attr(":title", c.selection+".on && !"+c.marked(r.id)+" ? "+c.blocked(r.mark)+" : null").
			Attr(":class", fmt.Sprintf("{'rvq-cal-blocked': %s.on && !%s && !!%s}", c.selection, c.marked(r.id), c.blocked(r.mark)))
	}
	return line
}

// tint is the class of an icon of no color of its own: the layer's.
func (r record) tint() string {
	if r.c.Layer != nil && r.Color == "" {
		return "rvq-cal-tint"
	}
	return ""
}

// lines are the records of the day k, and how many more it has.
func (c *Context) lines(pg *page, k string) (out h.HTMLComponents) {
	for _, r := range pg.records[k] {
		out = append(out, r.c.line(r.obj))
	}
	if n := pg.counts[k] - len(pg.records[k]); n > 0 && len(out) > 0 {
		out = append(out, h.Div(h.Text(c.more(n))).Class("text-caption text-medium-emphasis px-2"))
	}
	return
}

func (c *Context) more(n int) string {
	return strings.ReplaceAll(c.msgs.More, "{count}", strconv.Itoa(n))
}

func (c *Context) empty() h.HTMLComponent {
	return h.Div(h.Text(c.msgs.Empty)).Class("text-body-2 text-medium-emphasis pa-3").Attr("data-calendar-empty", true)
}

func (c *Context) dayView(pg *page) h.HTMLComponent {
	lines := c.lines(pg, c.Date.Format(dayLayout))
	if len(lines) == 0 {
		return c.empty()
	}
	return h.Div(lines...).Class("rvq-cal-list")
}

func (c *Context) weekView(pg *page) h.HTMLComponent {
	lim := c.limits()
	var days h.HTMLComponents
	for _, b := range bucketsOf(Week, pg.grid) {
		name := c.msgs.shortDay(c.Context(), b.from)
		head := h.Tag("button").Attr("type", "button").Class("rvq-cal-weekday").Children(
			h.Span(name), h.Span("").Children(c.totals(pg.totals[b.key])...).Class("rvq-cal-totals")).
			Attr("aria-label", c.label(c.msgs.day(c.Context(), b.from), b.key, pg))
		row := h.Div(head, h.Div(c.lines(pg, b.key)...).Class("rvq-cal-list")).Class("rvq-cal-weekrow").
			Attr("data-calendar-day", b.key)
		if b.from.Equal(c.Today) {
			row.Class("rvq-cal-today").Attr("aria-current", "date")
		}
		if lim.has(b.from) {
			head.Attr("@click", c.goTo(c.at(Day), b.from).Go())
		} else {
			row.Class("rvq-cal-off")
			head.Attr("disabled", true)
		}
		days = append(days, row)
	}
	return h.Div(days...).Class("rvq-cal-week")
}

// at is the level l, when it is offered; else the one it is at.
func (c *Context) at(l Level) Level {
	for _, o := range c.Builder.levels {
		if o == l {
			return l
		}
	}
	return c.Level
}

func (c *Context) monthView(pg *page) h.HTMLComponent {
	lim := c.limits()
	parts := bucketsOf(Month, pg.grid)
	var head, rows h.HTMLComponents
	for _, b := range parts[:7] {
		head = append(head, h.Div(h.Text(c.msgs.AbbrWeekdayNames[b.from.Weekday()])).Attr("role", "columnheader").
			Attr("aria-label", c.msgs.WeekdayNames[b.from.Weekday()]))
	}
	rows = append(rows, h.Div(head...).Class("rvq-cal-row rvq-cal-head").Attr("role", "row"))
	for i := 0; i < len(parts); i += 7 {
		var cells h.HTMLComponents
		for _, b := range parts[i : i+7] {
			cells = append(cells, c.cell(pg, b, lim))
		}
		rows = append(rows, h.Div(cells...).Class("rvq-cal-row").Attr("role", "row"))
	}
	title := c.msgs.period(c.Context(), Month, pg.period)
	k := c.Date.Format(dayLayout)
	list := c.lines(pg, k)
	if len(list) == 0 {
		list = h.HTMLComponents{c.empty()}
	}
	return h.Div(
		h.Div(rows...).Class("rvq-cal-month").Attr("role", "grid", "aria-label", title).Attr("@keydown", c.keys()),
		h.Div(h.Div(h.Text(c.msgs.day(c.Context(), c.Date))).Class("text-subtitle-2 px-2 pt-2"), list).
			Class("rvq-cal-list rvq-cal-daylist").Attr("data-calendar-day-list", k),
	)
}

// cell is the day b of a month.
func (c *Context) cell(pg *page, b bucket, lim spans) h.HTMLComponent {
	recs, n := pg.records[b.key], pg.counts[b.key]
	at := b.from.Equal(c.Date)
	cell := h.Div().Class("rvq-cal-cell").Attr("role", "gridcell", "data-calendar-day", b.key).
		Attr("aria-label", c.label(c.msgs.day(c.Context(), b.from), b.key, pg))
	if at {
		cell.Attr("tabindex", "0", "aria-selected", "true").Class("rvq-cal-at")
	} else {
		cell.Attr("tabindex", "-1")
	}
	if !pg.period.has(b.from) {
		cell.Class("rvq-cal-other")
	}
	if b.from.Equal(c.Today) {
		cell.Class("rvq-cal-today").Attr("aria-current", "date")
	}
	kids := h.HTMLComponents{h.Div(h.Text(strconv.Itoa(b.from.Day()))).Class("rvq-cal-num")}
	if !lim.has(b.from) {
		return cell.Class("rvq-cal-off").Attr("aria-disabled", "true").Children(kids...)
	}
	// narrow, the list of the day under the grid; else, the day
	cell.Attr("@click", fmt.Sprintf("$event.currentTarget.closest('[data-calendar]').clientWidth < %d ? %s : %s",
		narrow, c.goTo(Month, b.from).Go(), c.goTo(c.at(Day), b.from).Go()))
	var items, dots h.HTMLComponents
	for i, e := range recs {
		if i == c.Builder.monthRows {
			break // (the day it is at has them all, for its list)
		}
		r := e.c.record(e.obj)
		items = append(items, e.c.chip(r, b.from))
		dot := h.Span("").Class("rvq-cal-dot")
		if e.c.Layer != nil {
			dot.Class("rvq-cal-of").Style(e.c.paint())
		} else if r.Color != "" {
			dot.Class("bg-" + r.Color)
		}
		dots = append(dots, dot)
	}
	if more := n - min(len(recs), c.Builder.monthRows); more > 0 {
		items = append(items, h.Div(h.Text(c.more(more))).Class("rvq-cal-more").Attr("data-calendar-more", more))
	}
	if len(items) > 0 {
		kids = append(kids, h.Div(items...).Class("rvq-cal-items"), h.Div(dots...).Class("rvq-cal-dots").Attr("aria-hidden", "true"))
	}
	return cell.Children(kids...)
}

// chip is a record in a day of a month: a click shows its card; in the
// selection, marks it.
func (c *Context) chip(r record, d time.Time) h.HTMLComponent {
	title := strings.TrimSpace(r.Text + " " + r.Detail)
	if c.Layer != nil {
		title += " · " + c.layerName()
	}
	chip := func() *h.HTMLTagBuilder {
		var kids h.HTMLComponents
		if r.Icon != "" {
			icon := v.VIcon(r.Icon).Size(v.SizeXSmall).Class(r.tint())
			if c.Layer != nil {
				icon.Color(r.Color)
			}
			kids = append(kids, icon)
		}
		kids = append(kids, inert.Text(r.Text).Class("rvq-cal-text"))
		if r.Detail != "" {
			d := inert.Text(r.Detail).Class("rvq-cal-detail")
			if c.Layer != nil && r.Color != "" {
				d.Class("text-" + r.Color)
			}
			kids = append(kids, d)
		}
		b := r.of(h.Tag("button").Attr("type", "button").Class("rvq-cal-chip").Children(kids...).
			Attr("data-calendar-record", r.id))
		if c.Layer == nil && r.Color != "" {
			b.Class("text-" + r.Color)
		}
		if r.Muted {
			b.Class("rvq-cal-muted")
		}
		return b
	}
	body := h.HTMLComponents{
		h.Div(inert.Text(r.Text)).Class("text-subtitle-1 font-weight-medium"),
		h.Div(h.Text(c.msgs.day(c.Context(), d))).Class("text-caption text-medium-emphasis"),
	}
	if c.Layer != nil {
		body = append(body, h.Div(h.Span("").Class("rvq-cal-dot rvq-cal-of"), inert.Text(c.layerName())).
			Class("rvq-cal-cardlayer text-caption").Style(c.paint()).Attr("data-calendar-card-layer", c.Layer.ID))
	}
	if r.Detail != "" {
		det := h.Div(inert.Text(r.Detail)).Class("text-body-1 mt-1")
		if r.Color != "" {
			det.Class("text-" + r.Color)
		}
		body = append(body, det)
	}
	if r.Info != nil {
		body = append(body, h.Div(r.Info).Class("mt-2"))
	}
	var foot h.HTMLComponents
	if r.Actions != nil {
		foot = append(foot, r.Actions)
	}
	if r.Open != "" {
		foot = append(foot, v.VSpacer(), v.VBtn(c.msgs.Open).Size(v.SizeSmall).Variant(v.VariantText).Color("primary").
			Attr("@click", r.Open).Attr("data-calendar-open", r.id))
	}
	parts := h.HTMLComponents{v.VCardText(body...)}
	if len(foot) > 0 {
		parts = append(parts, v.VCardActions(foot...))
	}
	card := v.VCard(parts...).MinWidth(240).MaxWidth(360).Attr("data-calendar-card", r.id)
	menu := v.VMenu(
		web.Slot(chip().Attr("title", title).Attr("v-bind", "props")).Name("activator").Scope("{ props }"),
		card,
	).Location("bottom")
	// (a click on a chip is not the day's)
	out := h.Div().Attr("@click.stop", "void 0")
	if r.mark == nil {
		return out.Children(menu)
	}
	mark := chip().Attr("v-else", true).Attr("@click", c.toggle(r)).
		Attr("aria-label", strings.ReplaceAll(c.msgs.MarkRecord, "{title}", r.Text)).
		Attr(":aria-pressed", "!!"+c.marked(r.id)).
		Attr(":disabled", "!"+c.marked(r.id)+" && !!"+c.blocked(r.mark)).
		Attr(":title", "!"+c.marked(r.id)+" && "+c.blocked(r.mark)+" || "+h.JSONString(title)).
		Attr(":class", fmt.Sprintf("{'rvq-cal-marked': !!%s}", c.marked(r.id))).
		Attr("data-calendar-mark", r.id)
	return out.Children(h.Tag("template").Attr("v-if", "!"+c.selection+".on").Children(menu), mark)
}

// keys are the keys of the grid of a month: the arrows, a day and a week;
// Home and End, the week; the pages, a month; Enter, the day.
func (c *Context) keys() string {
	to := func(d string) string {
		return c.event().Query(paramDate, web.Var(d)).Query(paramFocus, "1").Go()
	}
	return fmt.Sprintf(`(e) => {
	const c = e.target, g = e.currentTarget
	if (!c.dataset.calendarDay) return
	if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); c.click(); return }
	const go = (day) => { %s }
	const d = new Date(c.dataset.calendarDay + 'T00:00:00Z'), iso = () => d.toISOString().slice(0, 10)
	if (e.key === 'PageUp' || e.key === 'PageDown') {
		e.preventDefault()
		const day = d.getUTCDate()
		d.setUTCDate(1)
		d.setUTCMonth(d.getUTCMonth() + (e.key === 'PageUp' ? -1 : 1))
		d.setUTCDate(Math.min(day, new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)).getUTCDate()))
		go(iso())
		return
	}
	const cells = [...g.querySelectorAll('[data-calendar-day]')], i = cells.indexOf(c)
	const n = {ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7, Home: -(i %% 7), End: 6 - i %% 7}[e.key]
	if (n === undefined) return
	e.preventDefault()
	const t = cells[i + n]
	if (t) { c.tabIndex = -1; t.tabIndex = 0; t.focus(); return }
	d.setUTCDate(d.getUTCDate() + n)
	go(iso())
}`, to("day"))
}

func (c *Context) yearView(pg *page) h.HTMLComponent {
	lim := c.limits()
	months := monthNames(c.Context())
	var out h.HTMLComponents
	if c.markable() {
		out = append(out, h.Div(h.Text(c.msgs.NoYearMarking)).Class("text-caption text-medium-emphasis mb-2").
			Attr("v-if", c.selection+".on"))
	}
	var cards h.HTMLComponents
	for _, b := range bucketsOf(Year, pg.grid) {
		n, ts := pg.counts[b.key], pg.totals[b.key]
		m := h.Tag("button").Attr("type", "button").Class("rvq-cal-monthcard").
			Attr("data-calendar-month", b.from.Format("2006-01")).Attr("aria-label", c.label(months[b.from.Month()], b.key, pg))
		kids := h.HTMLComponents{h.Div(h.Text(months[b.from.Month()])).Class("font-weight-medium")}
		if n > 0 {
			if c.several {
				kids = append(kids, c.layerCounts(b.key))
			} else {
				kids = append(kids, h.Div(h.Text(c.msgs.count(n))).Class("text-caption text-medium-emphasis"))
			}
			if len(ts) > 0 {
				kids = append(kids, h.Div(c.totals(ts)...).Class("rvq-cal-totals"))
			}
		}
		if Date(c.Today.Year(), c.Today.Month(), 1).Equal(b.from) {
			m.Class("rvq-cal-today").Attr("aria-current", "date")
		}
		if lim.meets(b.span) {
			d := b.from
			if b.has(c.Date) {
				d = c.Date
			}
			m.Attr("@click", c.goTo(c.at(Month), d).Go())
		} else {
			m.Class("rvq-cal-off").Attr("disabled", true)
		}
		cards = append(cards, m.Children(kids...))
	}
	return h.Div(append(out, h.Div(cards...).Class("rvq-cal-year"))...)
}

// layerCounts are how many records of each layer the month k has.
func (c *Context) layerCounts(k string) h.HTMLComponent {
	out := h.Div().Class("rvq-cal-counts text-caption")
	for _, l := range c.shown() {
		if n := l.pg.counts[k]; n > 0 {
			out.AppendChildren(h.Span("").Children(h.Span("").Class("rvq-cal-dot rvq-cal-of"), h.Text(strconv.Itoa(n))).
				Style(l.paint()).Attr("title", l.layerName()+": "+c.msgs.count(n)).
				Attr("data-calendar-count-of", l.Layer.ID))
		}
	}
	return out
}

// selectionBar is how many are marked, and what may be done with them: of
// every period, not only the one shown. Of several layers, the buttons are
// those of the listing of the first marked.
func (c *Context) selectionBar() h.HTMLComponent {
	if !c.markable() {
		return nil
	}
	n := c.SelectedIDs() + ".length"
	text := fmt.Sprintf("%s === 1 ? %s : %s.replace('{count}', %[1]s)", n, h.JSONString(c.msgs.SelectedOne), h.JSONString(c.msgs.Selected))
	bar := h.Div(h.Span("").Attr("v-text", text).Attr("role", "status").Attr("data-calendar-selected", true)).
		Class("rvq-cal-selection").Attr("v-if", c.selection+".on")
	if !c.several {
		if c.Source.SelectionBar != nil {
			bar.AppendChildren(v.VSpacer(), c.Source.SelectionBar(c))
		}
		return bar
	}
	bar.AppendChildren(v.VSpacer())
	done := map[string]bool{}
	for _, l := range c.shown() {
		if l.Source.Mark == nil || l.Source.SelectionBar == nil || done[l.scope] {
			continue
		}
		done[l.scope] = true
		bar.AppendChildren(h.Tag("template").Attr("v-if", fmt.Sprintf("(Object.values(%s.items)[0] || {}).of === %s", c.selection, h.JSONString(l.scope))).
			Children(l.Source.SelectionBar(l)))
	}
	return bar
}
