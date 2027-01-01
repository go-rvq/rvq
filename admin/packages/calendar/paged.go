package calendar

import (
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/inert"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// perPage is how many records a page of a list has.
const perPage = 25

// loadPage reads a page of the records of the layers turned on, together, in
// the order of their dates: the page asked for, else the one of the day the
// calendar is at — of none from that day on, the first. Each layer is read up
// to that page: which of its records are in it, only the others say.
func (c *Context) loadPage() (*page, error) {
	pg := newPage(span{}, span{})
	before := 0
	each := func(f func(l *Context) error) error {
		for _, l := range c.shown() {
			if err := f(l); err != nil {
				if !c.several {
					return err
				}
				l.fail(err)
			}
		}
		return nil
	}
	err := each(func(l *Context) error {
		col, err := l.column()
		if err != nil {
			return err
		}
		counts, totals, err := l.sums(col, l.span(), nil)
		if err != nil {
			return err
		}
		n := 0
		if s, ok := l.span().and(span{to: c.Date}); ok && c.pageNo == 0 {
			past, _, err := l.sums(col, s, nil)
			if err != nil {
				return err
			}
			n = past[""]
		}
		own := newPage(span{}, span{})
		own.count, own.total = counts[""], totals[""]
		l.pg, before = own, before+n
		pg.count += own.count
		return nil
	})
	if err != nil {
		return nil, err
	}
	pg.pages = (pg.count + perPage - 1) / perPage
	if c.pageNo == 0 {
		c.pageNo = 1
		if before < pg.count {
			c.pageNo += before / perPage
		}
	}
	c.pageNo = max(1, min(c.pageNo, pg.pages))
	pg.from = (c.pageNo - 1) * perPage
	err = each(func(l *Context) error {
		col, err := l.column()
		if err != nil {
			return err
		}
		recs, _, err := l.search(col, l.span(), func(p *presets.SearchParams) {
			p.PerPage, p.OrderBy = int64(c.pageNo*perPage), col.expr+" ASC, "+l.Builder.orderOf()
		})
		for _, r := range recs {
			l.pg.list = append(l.pg.list, entry{l, r})
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	ls := c.shown()
	if len(ls) == 1 {
		pg.total = ls[0].pg.total
	}
	pg.list = inOrder(ls, pg.from, pg.from+perPage)
	if len(pg.list) > 0 {
		// where another level goes on from: what is seen
		c.Date, _ = pg.list[0].c.day(pg.list[0].obj)
		for _, l := range c.layers {
			l.Date = c.Date
		}
	}
	// (which of its records a layer shows, for the marking: page.has)
	for _, l := range ls {
		if l.pg != pg {
			l.pg.records[""] = l.pg.list
		}
	}
	return pg, nil
}

// inOrder are the records from to to of the lists of ls, each in the order of
// its dates, put together: by the day, then as merge.
func inOrder(ls []*Context, from, to int) (out []entry) {
	type head struct {
		es    []entry
		day   time.Time
		clock time.Duration
	}
	set := func(hd *head) {
		if len(hd.es) > 0 {
			hd.day, _ = hd.es[0].c.day(hd.es[0].obj)
			hd.clock = hd.es[0].clock()
		}
	}
	heads := make([]*head, len(ls))
	for i, l := range ls {
		heads[i] = &head{es: l.pg.list}
		set(heads[i])
	}
	for n := 0; n < to; n++ {
		var next *head
		for _, hd := range heads {
			if len(hd.es) == 0 {
				continue
			}
			if next == nil || hd.day.Before(next.day) || (hd.day.Equal(next.day) && hd.clock < next.clock) {
				next = hd
			}
		}
		if next == nil {
			break
		}
		if n >= from {
			out = append(out, next.es[0])
		}
		next.es = next.es[1:]
		set(next)
	}
	return
}

// listView are the records of the page, under the day of each.
func (c *Context) listView(pg *page) h.HTMLComponent {
	if len(pg.list) == 0 {
		return c.empty()
	}
	out := h.Div().Class("rvq-cal-list")
	var last time.Time
	for _, e := range pg.list {
		if d, _ := e.c.day(e.obj); !d.Equal(last) {
			last = d
			out.AppendChildren(c.dayHead(h.Div(), d))
		}
		out.AppendChildren(e.c.line(e.obj))
	}
	return out
}

// dayHead makes el the title of the day d of a list.
func (c *Context) dayHead(el *h.HTMLTagBuilder, d time.Time) h.HTMLComponent {
	el.AppendChildren(h.Text(c.msgs.day(c.Context(), d))).Class("rvq-cal-listday").
		Attr("data-calendar-list-day", d.Format(dayLayout))
	if d.Equal(c.Today) {
		el.Class("rvq-cal-today").Attr("aria-current", "date")
	}
	return el
}

// tableView are the records of the page with the columns of their listing.
func (c *Context) tableView(pg *page) h.HTMLComponent {
	if len(pg.list) == 0 {
		return c.empty()
	}
	one := c.shown()[0]
	lb := one.Builder.mb.Listing()
	f := one.filter
	if f == nil {
		// (its columns read the request: one of the listing, not this)
		var err error
		if f, err = lb.FilterOf(c.EventContext, "", one.Source.Parents...); err != nil {
			return c.empty()
		}
	}
	cols := lb.Columns(f.Ctx)
	head := h.Tr(h.Th(""))
	for _, col := range cols {
		head.AppendChildren(h.Th("").Children(inert.Text(col.Label)).Attr("scope", "col"))
	}
	body := h.Tbody()
	for _, e := range pg.list {
		r := e.c.record(e.obj)
		lead := r.of(h.Td().Class("rvq-cal-lead"))
		if r.mark != nil {
			lead.AppendChildren(e.c.box(r))
		}
		row := h.Tr(lead).Attr("data-calendar-record", r.id)
		for _, col := range cols {
			row.AppendChildren(col.Cell(e.obj))
		}
		acts := h.Div().Class("d-flex align-center justify-end")
		if r.Actions != nil {
			acts.AppendChildren(h.Div(r.Actions).Class("d-flex align-center").Attr("data-calendar-actions", r.id))
		}
		if r.mark != nil {
			acts.Attr("v-if", "!"+c.selection+".on")
			row.Attr(":title", c.selection+".on && !"+e.c.marked(r.id)+" ? "+e.c.blocked(r.mark)+" : null")
		}
		if r.Open != "" {
			acts.AppendChildren(iconBtn("mdi-open-in-app", strings.ReplaceAll(c.msgs.OpenIt, "{title}", r.Text)).
				Attr("@click", r.Open).Attr("data-calendar-open", r.id))
		}
		if r.Muted {
			row.Class("rvq-cal-muted")
		}
		body.AppendChildren(row.AppendChildren(h.Td(acts)))
	}
	head.AppendChildren(h.Th(""))
	return h.Div(v.VTable(h.Thead(head), body).Density(v.DensityCompact)).Class("rvq-cal-table")
}
