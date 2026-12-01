package dashboard

import (
	"context"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

var now = time.Date(2026, 10, 18, 14, 37, 0, 0, time.UTC)

func TestPeriods(t *testing.T) {
	for _, c := range []struct {
		key     string
		step    time.Duration
		buckets int
	}{
		{Period1h, 5 * time.Minute, 12},
		{Period12h, time.Hour, 12},
		{Period24h, time.Hour, 24},
		{Period7d, 24 * time.Hour, 7},
		{Period30d, 24 * time.Hour, 30},
		{Period90d, 24 * time.Hour, 90},
	} {
		p := NewPeriod(c.key, now, "", "")
		if p.Key != c.key || p.Step != c.step || len(p.Buckets()) != c.buckets {
			t.Errorf("%s: key %s step %s buckets %d", c.key, p.Key, p.Step, len(p.Buckets()))
		}
		if !p.To.After(now) || p.To.Sub(now) > p.Step {
			t.Errorf("%s: the last bucket must hold now: to %s", c.key, p.To)
		}
		prev := p.Previous()
		if !prev.To.Equal(p.From) || prev.To.Sub(prev.From) != p.To.Sub(p.From) {
			t.Errorf("%s: previous %s..%s", c.key, prev.From, prev.To)
		}
	}
	p := NewPeriod(PeriodCustom, now, "2026-10-01", "2026-10-03")
	if p.Key != PeriodCustom || len(p.Buckets()) != 3 {
		t.Errorf("custom: %s %d", p.Key, len(p.Buckets()))
	}
	if p := NewPeriod(PeriodCustom, now, "2026-10-03", "2026-10-01"); p.Key != PeriodDefault {
		t.Errorf("an inverted custom range must be the default, got %s", p.Key)
	}
	if p := NewPeriod("bogus", now, "", ""); p.Key != PeriodDefault {
		t.Errorf("unknown: %s", p.Key)
	}
	if l := NewPeriod(Period1h, now, "", "").Labels(4); l[0] == "" || !strings.Contains(l[0], ":") {
		t.Errorf("hour labels: %q", l)
	}
}

// The layout of a user: the groups' sections first (the old order and the
// widgets hidden before, removed), every widget in one; removed and added
// back to its group's; dragged — what is not known or repeated left out,
// what the user did not send kept —; the sections of the user's own made,
// changed, moved and deleted (their widgets back to their groups); a widget
// registered later in its group's.
func TestLayout(t *testing.T) {
	bd, b := newTest()
	g1 := bd.Group("g1").Order(1).
		Widget("a", func(w *WidgetBuilder) { w.Order(1) }).
		Widget("b", func(w *WidgetBuilder) { w.Order(2) }).
		Widget("c", func(w *WidgetBuilder) { w.Order(3) })
	bd.Group("g2").Order(2).Widget("d", func(w *WidgetBuilder) { w.Order(1) })
	// the widgets' names in the layout (their ids "<group>/<name>")
	str := func(ss []Section) string {
		var out []string
		for _, s := range ss {
			var ws []string
			for _, id := range s.Widgets {
				ws = append(ws, path.Base(id))
			}
			out = append(out, s.ID+":"+strings.Join(ws, ","))
		}
		return strings.Join(out, " ")
	}

	p := Prefs{Order: []string{"g1/c"}, Hidden: []string{"g1/b"}}
	if got := str(b.layout(&p)); got != "g1:c,a g2:d" {
		t.Fatalf("first layout %q", got)
	}
	b.add(&p, "g1/b")
	if got := str(b.layout(&p)); got != "g1:c,a,b g2:d" || p.removed("g1/b") {
		t.Errorf("b added back %q", got)
	}
	b.remove(&p, "g1/a")
	if got := str(b.layout(&p)); got != "g1:c,b g2:d" || !p.removed("g1/a") {
		t.Errorf("a removed %q", got)
	}

	// dragged: b to g2 before d, a removed and x unknown left out, c twice
	b.arrange(&p, []Section{{ID: "g2", Widgets: []string{"g1/b", "g2/d", "x", "g1/a"}}, {ID: "g1", Widgets: []string{"g1/c", "g1/c"}}})
	if got := str(b.layout(&p)); got != "g2:b,d g1:c" {
		t.Errorf("arranged %q", got)
	}
	// a section not sent and its widgets: kept
	b.arrange(&p, []Section{{ID: "g1", Widgets: []string{"g1/c"}}})
	if got := str(b.layout(&p)); got != "g1:c g2:b,d" {
		t.Errorf("arranged, g2 not sent %q", got)
	}

	id := b.saveSection(&p, "", " Mine ", "mdi-star", "")
	b.arrange(&p, []Section{{ID: id, Widgets: []string{"g2/d"}}, {ID: "g1", Widgets: []string{"g1/c"}}, {ID: "g2", Widgets: []string{"g1/b"}}})
	if got := str(b.layout(&p)); got != id+":d g1:c g2:b" {
		t.Errorf("own section %q", got)
	}
	if s := section(p.Sections, id); s == nil || !s.Custom || s.Title != "Mine" || s.Icon != "mdi-star" {
		t.Errorf("own section %+v", s)
	}
	b.saveSection(&p, id, "Ours", "not an icon", "")
	if s := section(p.Sections, id); s.Title != "Ours" || s.Icon != "" {
		t.Errorf("own section changed %+v", s)
	}
	b.moveSection(&p, id, 1)
	if got := str(b.layout(&p)); got != "g1:c "+id+":d g2:b" {
		t.Errorf("moved %q", got)
	}
	b.moveWidget(&p, "g1/c", 1)
	b.deleteSection(&p, "g1") // a group's: not deleted
	b.deleteSection(&p, id)
	if got := str(b.layout(&p)); got != "g1:c g2:b,d" {
		t.Errorf("own deleted %q", got)
	}

	p.Disabled = toggle(p.Disabled, "g1/c", true)
	if !p.disabled("g1/c") || str(b.layout(&p)) != "g1:c g2:b,d" {
		t.Errorf("disabled stays in its place")
	}

	// a tree: g2 in a section of the user's own, in it another; no loop
	top := b.saveSection(&p, "", "Top", "", "")
	b.saveSection(&p, "g2", "ignored", "", top)
	in := b.saveSection(&p, "", "In", "", top)
	b.saveSection(&p, top, "Top", "", in) // under itself: not
	ss := b.layout(&p)
	if section(ss, "g2").Parent != top || section(ss, in).Parent != top || section(ss, top).Parent != "" || section(ss, "g2").Title != "" {
		t.Fatalf("tree %+v", ss)
	}
	if kids := children(ss, top); len(kids) != 2 || kids[0].ID != "g2" || kids[1].ID != in {
		t.Errorf("children of top %+v", kids)
	}
	b.moveSection(&p, in, -1) // among its siblings
	if kids := children(b.layout(&p), top); kids[0].ID != in {
		t.Errorf("moved among siblings %+v", kids)
	}
	b.deleteSection(&p, top) // its sections to its parent (the top)
	ss = b.layout(&p)
	if section(ss, top) != nil || section(ss, "g2").Parent != "" || section(ss, in).Parent != "" {
		t.Errorf("deleted, children up %+v", ss)
	}
	b.deleteSection(&p, in)

	// into a section (its +): a removed one back there, another out of
	// where it was, a disabled one enabled; no such section, nothing
	b.remove(&p, "g1/b")
	if !b.moveTo(&p, "g1", "g1/b", "g2/d", "g1/c") || b.moveTo(&p, "nope", "g1/c") {
		t.Fatal("moveTo")
	}
	if got := str(b.layout(&p)); got != "g1:b,d,c g2:" || p.removed("g1/b") || p.disabled("g1/c") {
		t.Errorf("moved to g1 %q", got)
	}
	if s := sectionOf(b.layout(&p), "g2/d"); s == nil || s.ID != "g1" {
		t.Errorf("sectionOf d %+v", s)
	}
	b.moveTo(&p, "g2", "g1/b", "g2/d")
	if got := str(b.layout(&p)); got != "g1:c g2:b,d" {
		t.Errorf("moved back %q", got)
	}

	// a widget registered later: last in its group's
	g1.Widget("e", nil)
	if got := str(b.layout(&p)); got != "g1:c,e g2:b,d" {
		t.Errorf("new widget %q", got)
	}
}

func render(t *testing.T, bs ...Block) string {
	t.Helper()
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/?period=7d", nil)}
	_, pn := newTest()
	rc := &renderCtx{b: pn, w: &Widget{ID: "g/w"}, ctx: ctx, msgs: Messages_en_US, period: NewPeriod(Period7d, now, "", "")}
	var out []h.HTMLComponent
	for _, b := range bs {
		out = append(out, b.render(rc))
	}
	return h.MustString(h.Components(out...), context.Background())
}

func TestBlocks(t *testing.T) {
	prev := 50.0
	s := render(t, &Metric{Value: 75, Previous: &prev, Spark: []float64{1, 3, 2}})
	for _, want := range []string{"75", "▲ 50%", "<svg", "text-success"} {
		if !strings.Contains(s, want) {
			t.Errorf("metric: missing %q in %s", want, s)
		}
	}
	if s := render(t, &Metric{Value: 3, Previous: &prev, DownIsGood: true}); !strings.Contains(s, "▼") || !strings.Contains(s, "text-success") {
		t.Errorf("a fall that is good: %s", s)
	}
	labels := []string{"a", "b", "c"}
	for _, k := range []ChartKind{ChartLine, ChartBars, ChartStacked, ChartDonut, ChartHBars} {
		s := render(t, &Chart{Kind: k, Labels: labels, Series: []Series{{Name: "n", Values: []float64{1, 2, 3}}, {Name: "m", Values: []float64{3, 2, 1}}}})
		if k == ChartHBars {
			if strings.Count(s, "data-dashboard-bar") != 3 {
				t.Errorf("hbars: %s", s)
			}
		} else if !strings.Contains(s, "<svg") {
			t.Errorf("%s: no svg: %s", k, s)
		}
	}
	if s := render(t, &Chart{Kind: ChartLine, Series: []Series{{Values: []float64{0, 0}}}}); !strings.Contains(s, Messages_en_US.NoData) {
		t.Errorf("an empty chart says so: %s", s)
	}
	s = render(t, &List{Rows: []Row{{Text: "<b>x</b>", Link: "/x", Right: "3", Action: &Action{Name: "approve", Arg: "1", Label: "Approve"}}}})
	if strings.Contains(s, "<b>x</b>") || !strings.Contains(s, "Approve") || !strings.Contains(s, "dashboard_action") {
		t.Errorf("list: %s", s)
	}
	s = render(t, &Status{Items: []StatusItem{{Level: LevelError, Title: "Backup", Detail: "failed"}}}, &Progress{Bars: []Bar{{Label: "pt", Done: 5, Total: 10}}})
	if !strings.Contains(s, "data-dashboard-status='error'") || !strings.Contains(s, "5/10") {
		t.Errorf("status/progress: %s", s)
	}
	// a usage: its text in place of done/total, its color in place of the share's
	s = render(t, &Progress{Bars: []Bar{{Label: "disk", Done: 5, Total: 10, Text: "5 B of 10 B", Color: "error"}}})
	if !strings.Contains(s, "5 B of 10 B") || strings.Contains(s, "5/10") || !strings.Contains(s, "error") || strings.Contains(s, "warning") {
		t.Errorf("progress with text and color: %s", s)
	}
}

func TestFormat(t *testing.T) {
	if formatNumber(1234567) != "1.234.567" || formatNumber(-1000) != "-1.000" || formatNumber(1.5) != "1.5" {
		t.Error(formatNumber(1234567), formatNumber(-1000), formatNumber(1.5))
	}
	if FormatBytes(999) != "999 B" || FormatBytes(1_400_000_000) != "1,4 GB" {
		t.Error(FormatBytes(999), FormatBytes(1_400_000_000))
	}
}

func TestCache(t *testing.T) {
	bd, b := newTest()
	n := 0
	w := &Widget{ID: "g/w", Load: func(*web.EventContext, Period) ([]Block, error) { n++; return nil, nil }}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	p := NewPeriod(Period7d, now, "", "")
	b.blocks(ctx, w, p, false)
	b.blocks(ctx, w, p, false)
	if n != 1 {
		t.Errorf("cached: loads %d", n)
	}
	b.blocks(ctx, w, p, true)
	if n != 2 {
		t.Errorf("refresh skips the cache: loads %d", n)
	}
	bd.Now = func() time.Time { return now.Add(2 * time.Minute) }
	b.blocks(ctx, w, p, false)
	if n != 3 {
		t.Errorf("ttl: loads %d", n)
	}
	b.Invalidate("g/w")
	b.blocks(ctx, w, p, false)
	if n != 4 {
		t.Errorf("invalidate: loads %d", n)
	}
}

// The title of a section: required of a new one and of the user's own;
// a group's keeps its own (none given).
func TestSectionTitleMissing(t *testing.T) {
	ss := []Section{{ID: "g"}, {ID: "mine", Custom: true, Title: "Mine"}}
	for _, c := range []struct {
		id, title string
		want      bool
	}{
		{"", "", true}, {"", "  ", true}, {"", "New", false},
		{"mine", "", true}, {"mine", "Mine", false},
		{"g", "", false},
	} {
		if got := titleMissing(ss, c.id, c.title); got != c.want {
			t.Errorf("%q %q: %v", c.id, c.title, got)
		}
	}
}
