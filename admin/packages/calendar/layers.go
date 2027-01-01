package calendar

import (
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/google/uuid"
)

// Layer is one of the calendars drawn over each other (Builder.Layers), with
// a name and a color of its own: who uses it turns each on and off.
type Layer struct {
	// ID tells it from the others: letters, digits, _ and -.
	ID string
	// Label and Icon are its name and its icon, in the list and on its
	// records (those of no icon of their own).
	Label, Icon string
	// Color tells its records from the others': of the theme (primary,
	// error…) or #rrggbb; none, or one that is neither: one of a palette, by
	// its ID.
	Color string
	// Group is the title it is under in the list.
	Group string
	// Off: it begins turned off.
	Off bool
	// Calendar is the one of another model, installed in it (none: the one of
	// the Layers). Who may not list its records does not see the layer.
	Calendar *Builder
	// Source is what it shows (none: everything).
	Source *Source
	// Problem is why it may not be shown (a setting no longer good), said to
	// who uses it: it is in the list, and nothing of it is read.
	Problem string
	// Totals shows its totals in the days and the months too, beside the
	// others'; they are always in the list, and a layer on alone has them.
	Totals bool
}

// LayersFunc are the layers of a request, in order: called each time the
// calendar is drawn, as a SourceFunc — args come from the browser.
type LayersFunc func(ctx *web.EventContext, args url.Values) ([]*Layer, error)

// Layers is a source (Source) of several calendars, one over the other: where
// it is shown says its name, as of any source. With one layer alone there is
// nothing to turn on or off: no list is drawn.
func (b *Builder) Layers(name string, f LayersFunc) *Builder {
	b.taken(name)
	b.layers[name] = f
	return b
}

// LayersChoice are the layers turned on or off by who uses the calendar,
// where it is not as they begin (Layer.Off).
type LayersChoice map[string]bool

// LayersState keeps what each user turned on and off in a place of the
// application's, by the calendar (Show.ID, Show.Source) and the user of ctx;
// without it, the browser keeps it, and a page whose choice is not the
// default is drawn twice. What fails is logged, and the calendar drawn.
func (b *Builder) LayersState(load func(ctx *web.EventContext, s Show) (LayersChoice, error),
	save func(ctx *web.EventContext, s Show, choice LayersChoice) error) *Builder {
	b.loadLayers, b.saveLayers = load, save
	return b
}

// parseLayers reads "+a,-b": a on, b off.
func parseLayers(s string) LayersChoice {
	out := LayersChoice{}
	for _, p := range strings.Split(s, ",") {
		if len(p) > 1 && (p[0] == '+' || p[0] == '-') && idReg.MatchString(p[1:]) {
			out[p[1:]] = p[0] == '+'
		}
	}
	return out
}

func (c LayersChoice) encode(layers []*Context) string {
	var out []string
	for _, l := range layers {
		if on, ok := c[l.Layer.ID]; ok && on == l.Layer.Off {
			out = append(out, map[bool]string{true: "+", false: "-"}[on]+l.Layer.ID)
		}
	}
	return strings.Join(out, ",")
}

// layered is the context c with the layers ls, those the user may see.
func (c *Context) layered(ls []*Layer, choice LayersChoice) error {
	colors, seen := layerColors(ls), map[string]bool{}
	c.Source, c.several = &Source{}, true
	if c.Builder.date != "" {
		c.Source.Parents = presets.ParentsModelID(c.R)
	}
	routed := false
	for i, l := range ls {
		if !idReg.MatchString(l.ID) || seen[l.ID] {
			return fmt.Errorf("calendar: the layer %q: a bad id, or one again", l.ID)
		}
		seen[l.ID] = true
		n := *c
		n.Layer, n.root, n.layers, n.color = l, c, nil, colors[i]
		n.Builder, n.Source = l.Calendar, l.Source
		if n.Builder == nil {
			n.Builder = c.Builder
		}
		n.Source = n.Builder.withDefaults(n.Source)
		n.EventContext = under(c.EventContext, n.Source.Parents)
		if n.Builder == c.Builder && !routed {
			// (where the event of the calendar is asked)
			c.Source.Parents, routed = n.Source.Parents, true
		}
		if l.Problem != "" {
			n.err = errors.New(l.Problem)
		} else if n.Builder.mb == nil || n.Builder.date == "" {
			n.fail(errors.New("its calendar is not installed in a model (Use)"))
		} else if n.Builder.Denied(c.EventContext, n.Source.Parents...) {
			continue
		} else {
			n.scope = n.Builder.mb.Info().ListingHref(n.Source.Parents...)
			if err := n.filterBy(); err != nil {
				n.fail(err)
			}
		}
		n.on = !l.Off
		if on, ok := choice[l.ID]; ok {
			n.on = on
		}
		if len(ls) == 1 {
			n.on = true
		}
		c.layers = append(c.layers, &n)
	}
	if len(c.layers) == 0 && len(ls) > 0 {
		return perm.PermissionDenied
	}
	c.state = choice.encode(c.layers)
	return nil
}

// fail leaves the layer c out of what is drawn, the others there.
func (c *Context) fail(err error) {
	c.err = err
	log.Printf("calendar %s, layer %s: %v", c.ID, c.Layer.ID, err)
}

// LogLayer logs what kept the layer id from being read: who uses it is told
// only that it could not (Messages.LayerError).
func LogLayer(id string, err error) { log.Printf("calendar: the layer %s: %v", id, err) }

// LayerColors are the colors in CSS the layers ls have in a calendar.
func LayerColors(ls ...*Layer) []string { return layerColors(ls) }

// shown are the layers turned on and read; of a calendar of one source, it.
func (c *Context) shown() (out []*Context) {
	for _, l := range c.layers {
		if l.on && l.err == nil {
			out = append(out, l)
		}
	}
	return
}

// listed says the list of the layers is drawn: of more than one.
func (c *Context) listed() bool { return c.several && len(c.layers) > 1 }

// layerName is the name of the layer.
func (c *Context) layerName() string {
	if c.Layer.Label != "" {
		return c.Layer.Label
	}
	return c.Layer.ID
}

var (
	hexReg   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	themeReg = regexp.MustCompile(`^[a-z][a-z0-9-]{0,40}$`)
)

// palette are the colors of the layers that say none: seen on a light page
// and on a dark one.
var palette = []string{"#1e88e5", "#43a047", "#fb8c00", "#8e24aa", "#00acc1", "#d81b60", "#7cb342", "#6d4c41", "#5c6bc0", "#c0a000", "#00897b", "#f4511e"}

// CSSColor is the color s of a layer (Layer.Color) in CSS; "" of none.
func CSSColor(s string) string {
	switch {
	case hexReg.MatchString(s):
		return strings.ToLower(s)
	case themeReg.MatchString(s):
		return "rgb(var(--v-theme-" + s + ", 120, 120, 120))"
	}
	return ""
}

// Palette are the colors a layer of no color has one of.
func Palette() []string { return slices.Clone(palette) }

// layerColors are the colors of ls, in CSS. One of the palette is by the ID
// of its layer, the next free one when another before it has it: turned on
// and off, or with others after them, they keep theirs.
func layerColors(ls []*Layer) []string {
	out, used := make([]string, len(ls)), map[string]bool{}
	for i, l := range ls {
		if out[i] = CSSColor(l.Color); out[i] != "" {
			used[out[i]] = true
		}
	}
	for i, l := range ls {
		if out[i] != "" {
			continue
		}
		f := fnv.New32a()
		_, _ = f.Write([]byte(l.ID))
		n := int(f.Sum32() % uint32(len(palette)))
		for k := range palette {
			if c := palette[(n+k)%len(palette)]; !used[c] {
				n += k
				break
			}
		}
		out[i] = palette[n%len(palette)]
		used[out[i]] = true
	}
	return out
}

// paint is the style that gives the color of the layer to what is under it.
func (c *Context) paint() string { return "--rvq-cal-c: " + c.color }

// entry is a record of a layer.
type entry struct {
	c   *Context
	obj any
}

// clock is the hour of the record, before any of one of a whole day.
func (e entry) clock() time.Duration {
	t, ok := e.c.instant(e.obj)
	if !ok || e.c.whole() {
		return -1
	}
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute +
		time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
}

// merge are the records of a day of several layers in one order: the whole
// days, then by the hour, then by the order of the layers.
func merge(es []entry) []entry {
	slices.SortStableFunc(es, func(a, b entry) int { return int(max(-1, min(1, a.clock()-b.clock()))) })
	return es
}

// storageKey is where the browser keeps what is on: of the user, of the
// calendar.
func (c *Context) storageKey() string {
	user := ""
	if u, ok := login.CurrentUserFromRequest(c.R).(interface{ GetID() uuid.UUID }); ok {
		user = u.GetID().String()
	}
	return strings.Join([]string{"rvq.calendar", user, c.Builder.mb.Info().URIName(), c.name, c.ID}, ":")
}

// layersRef is whether the list of the layers is open, of the page: unset, as
// the width says.
func (c *Context) layersRef() string {
	return "vars.$calendarLayers_" + strings.ReplaceAll(c.ID, "-", "$")
}

// keepsHere says the application keeps what is on (LayersState).
func (b *Builder) keepsHere() bool { return b.saveLayers != nil }

// layersButton opens and closes the list, and says how many are on.
func (c *Context) layersButton() h.HTMLComponent {
	on := 0
	for _, l := range c.layers {
		if l.on {
			on++
		}
	}
	ref := c.layersRef()
	text := strings.NewReplacer("{on}", fmt.Sprint(on), "{count}", fmt.Sprint(len(c.layers))).Replace(c.msgs.LayersOn)
	return v.VBtn(text).Size(v.SizeSmall).Variant(v.VariantText).PrependIcon("mdi-layers-outline").
		Attr("@click", fmt.Sprintf("%[1]s = !(%[1]s ?? $event.currentTarget.closest('[data-calendar]').clientWidth >= %[2]d)", ref, layersWide)).
		Attr(":aria-expanded", ref+" ?? null").Attr("data-calendar-layers-toggle", true)
}

// layersList are the layers, each with its box: turned on and off, the
// calendar is drawn again with them.
func (c *Context) layersList() h.HTMLComponent {
	ref := c.layersRef()
	set := func(focus, cond string) string {
		return fmt.Sprintf(`{ const b = $event.currentTarget.closest('[data-calendar-layers]'), is = [...b.querySelectorAll('input')]; `+
			`is.forEach((i) => { i.checked = %s }); b.dataset.focus = %s; is[0].dispatchEvent(new $event.view.Event('change', {bubbles: true})) }`,
			cond, h.JSONString(focus))
	}
	all := func(name, text, cond string) h.HTMLComponent {
		return h.Tag("button").Attr("type", "button").Class("rvq-cal-layers-do").Children(h.Text(text)).
			Attr("@click", set(name, cond)).Attr("data-calendar-focus", name)
	}
	box := h.Div(h.Div(
		h.Span(c.msgs.Layers).Class("font-weight-medium flex-grow-1"),
		all("all", c.msgs.AllLayers, "true"), all("none", c.msgs.NoLayers, "false"),
	).Class("rvq-cal-layers-head")).Class("rvq-cal-layers").
		Attr("role", "group", "aria-label", c.msgs.Layers, "data-calendar-layers", c.ID).
		Attr(":class", fmt.Sprintf("{'rvq-cal-open': %[1]s === true, 'rvq-cal-closed': %[1]s === false}", ref)).
		Attr("@change", c.choose())
	var groups []string
	for _, l := range c.layers {
		if !slices.Contains(groups, l.Layer.Group) {
			groups = append(groups, l.Layer.Group)
		}
	}
	for _, g := range groups {
		var rows h.HTMLComponents
		for _, l := range c.layers {
			if l.Layer.Group == g {
				rows = append(rows, l.layerRow(set))
			}
		}
		if g == "" {
			box.AppendChildren(rows...)
			continue
		}
		box.AppendChildren(h.Div(append(h.HTMLComponents{h.Div(inert.Text(g)).Class("rvq-cal-layers-group")}, rows...)...).
			Attr("role", "group", "aria-label", g))
	}
	return box
}

// problems say why some layers may not be shown: the list may be closed.
func (c *Context) problems() (out h.HTMLComponents) {
	for _, l := range c.layers {
		if l.Layer != nil && l.Layer.Problem != "" {
			out = append(out, v.VAlert(inert.Text(l.layerName()+": "+l.Layer.Problem)).Type("warning").Variant(v.VariantTonal).
				Density(v.DensityCompact).Class("mb-2").Attr("data-calendar-problem", l.Layer.ID))
		}
	}
	return
}

func (c *Context) layerRow(set func(focus, cond string) string) h.HTMLComponent {
	id := c.Layer.ID
	in := h.Tag("input").Attr("type", "checkbox", "value", id).Class("rvq-cal-box").
		Attr("data-calendar-layer", id, "data-calendar-focus", "layer-"+id).
		Attr("data-on", fmt.Sprint(!c.Layer.Off))
	if c.on {
		in.Attr("checked", "checked")
	}
	if c.Source.Mark != nil {
		in.Attr("data-marks", "1")
	}
	label := h.Tag("label").Children(in)
	if c.Layer.Icon != "" {
		label.AppendChildren(v.VIcon(c.Layer.Icon).Size(v.SizeSmall).Class("rvq-cal-tint"))
	}
	label.AppendChildren(inert.Text(c.layerName()).Class("rvq-cal-text").Attr("title", c.layerName()))
	row := h.Div(label).Class("rvq-cal-layer").Style(c.paint())
	switch {
	case c.err != nil:
		why := c.msgs.LayerError
		if c.Layer.Problem != "" {
			why = c.Layer.Problem
		}
		label.AppendChildren(v.VIcon("mdi-alert-circle-outline").Size(v.SizeSmall).Color("error").Attr("title", why, "aria-label", why).Attr("data-calendar-layer-error", id))
	case c.on && c.pg != nil:
		label.AppendChildren(h.Span(fmt.Sprint(c.pg.count)).Class("rvq-cal-layer-count").
			Attr("title", c.msgs.count(c.pg.count), "data-calendar-layer-count", c.pg.count))
	}
	row.AppendChildren(h.Tag("button").Attr("type", "button").Class("rvq-cal-layers-do rvq-cal-only").
		Children(h.Text(c.msgs.OnlyLayer)).Attr("aria-label", c.msgs.OnlyLayer+": "+c.layerName()).
		Attr("@click", set("only-"+id, "i.value === "+h.JSONString(id))).Attr("data-calendar-focus", "only-"+id))
	if c.on && c.pg != nil && len(c.pg.total) > 0 {
		row.AppendChildren(h.Div(c.totals(c.pg.total)...).Class("rvq-cal-totals rvq-cal-layer-totals"))
	}
	return row
}

// choose is what a box turned does: what is on goes in the event of the
// calendar, and is kept; what only the layers turned off show is no longer
// marked.
func (c *Context) choose() string {
	keep, ev := "$storage.set("+h.JSONString(c.storageKey())+", s)", c.event().Query(paramLayers, web.Var("s")).Query(paramFocus, web.Var("f"))
	if c.Builder.keepsHere() {
		keep = "void 0"
		ev.Query(paramKeep, "1")
	}
	return fmt.Sprintf(`(e) => {
	const b = e.currentTarget, is = [...b.querySelectorAll('input')], on = is.filter((i) => i.checked), sel = %s
	const s = is.filter((i) => i.checked !== (i.dataset.on === 'true')).map((i) => (i.checked ? '+' : '-') + i.value).join(',')
	const f = b.dataset.focus || ('layer-' + e.target.value)
	delete b.dataset.focus
	Object.keys(sel.items).forEach((k) => {
		const ls = sel.items[k].in
		if (ls && !ls.some((l) => on.some((i) => i.value === l))) delete sel.items[k]
	})
	if (!on.some((i) => i.dataset.marks)) sel.on = false
	%s
	// one at a time: turned again before the answer, the last is asked after
	// it — two answers out of order would draw the first
	const q = %s
	if (vars[q]) { vars[q] = {s, f}; return }
	const send = (s, f) => {
		vars[q] = {s, f}
		const done = () => {
			const n = vars[q]
			vars[q] = null
			if (n && n.s !== s) send(n.s, n.f)
		}
		%s.then(done, done)
	}
	send(s, f)
}`, c.selection, keep, h.JSONString("$calendarAsked_"+c.ID), ev.Go())
}

// restore draws the calendar again, on the page opened, as the browser keeps
// it — when that is not how it was drawn.
func (c *Context) restore() h.HTMLComponent {
	return h.Tag("user-component").Attr("@mounted", fmt.Sprintf(`() => {
	const s = $storage.get(%s)
	if (s !== null && s !== %s) { %s }
}`, h.JSONString(c.storageKey()), h.JSONString(c.state), c.event().Query(paramLayers, web.Var("s")).Go()))
}
