package dashboard

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/google/uuid"
	"golang.org/x/text/language"
)

// The events of the dashboard (global: any page may load a widget).
const (
	// EventLoad loads a widget: ?widget=…&period=…[&from=…&to=…][&refresh=1].
	EventLoad = "dashboard_widget"
	// EventAction runs a widget's action: ?widget=…&action=…&arg=….
	EventAction = "dashboard_action"
	// EventPref changes the user's choices: ?op=…&arg=….
	EventPref = "dashboard_pref"
)

// PortalName is the portal of the widget id's body.
func PortalName(id string) string { return "dashboard-w-" + id }

// Install creates the preferences' table, registers the words and the events
// of the panels (each sent to its panel: the query's panel), the page of a
// widget, the code of the charts; once every package registered its groups
// and panels (AfterBuild), a group or a panel referred to and never made
// panics.
func (b *Builder) Install() error {
	if err := b.Migrate(); err != nil {
		return fmt.Errorf("dashboard: migrate: %w", err)
	}
	b.p.I18n().
		RegisterForModule(language.English, I18nDashboardKey, Messages_en_US).
		RegisterForModule(language.BrazilianPortuguese, I18nDashboardKey, Messages_pt_BR)
	wb := b.p.GetWebBuilder()
	wb.RegisterEventFunc(EventLoad, b.onPanel((*Panel).onLoad))
	wb.RegisterEventFunc(EventAction, b.onPanel((*Panel).onAction))
	wb.RegisterEventFunc(EventPref, b.onPanel((*Panel).onPref))
	b.installWidgetPage()
	b.p.AfterBuild(b.check)
	// any user logged in makes widgets of the templates (theirs only)
	b.p.AfterBuild(b.allowTemplateModels)
	// the code of the charts (vx-chart): served, loaded the first time one is
	// shown
	InstallCharts(b.p)
	return nil
}

// Docs, when given, is the link of a widget's documentation (its menu's
// "about this widget").
func (b *Builder) Docs(f func(ctx *web.EventContext, widgetID string) string) *Builder {
	b.docs = f
	return b
}

// onPanel is the event f of the panel of the request (its query's), in its
// scope; not a panel made: not found.
func (b *Builder) onPanel(f func(pn *Panel, ctx *web.EventContext) (web.EventResponse, error)) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		pn := b.panelOf(ctx.R)
		if pn == nil {
			http.NotFound(ctx.W, ctx.R)
			return r, nil
		}
		ctx, ok := pn.scoped(ctx)
		if !ok {
			http.NotFound(ctx.W, ctx.R)
			return r, nil
		}
		pn = pn.forUser(ctx.R)
		if pn.record != nil && ctx.R.FormValue(paramAt) == "1" {
			// of a page that is not the record's (the catalog's preview): its
			// next events to this one, the record's (just read)
			c := *pn
			c.at = ctx.R.URL.Path
			pn = &c
		}
		return f(pn, ctx)
	}
}

func userID(r *http.Request) uuid.UUID {
	u := user.GetCurrentUser(r)
	if u == nil || u.Anonymous() {
		return uuid.Nil
	}
	return u.GetID()
}

// sectionWidgets are the widgets of the section s visible for r, in its
// order; the disabled ones only while customizing.
func (b *Panel) sectionWidgets(r *http.Request, s Section, prefs *Prefs, customize bool) []*Widget {
	var out []*Widget
	for _, id := range s.Widgets {
		w := b.widget(id)
		if w == nil || !w.visible(r) || (!customize && prefs.disabled(id)) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// periodQuery are the query values of p (for the events of the widgets).
func periodQuery(ev *web.VueEventTagBuilder, r *http.Request, p Period) *web.VueEventTagBuilder {
	ev.Query("period", p.Key)
	if p.Key == PeriodCustom {
		ev.Query("from", r.FormValue("from")).Query("to", r.FormValue("to"))
	}
	return ev
}

// Page is the panel's page (the admin's home page, a record's dashboard):
// its widgets, customized by the user (?customize=1).
func (b *Panel) Page(ctx *web.EventContext) (r web.PageResponse, err error) {
	ctx, ok := b.scoped(ctx)
	if !ok {
		return b.p.DefaultNotFoundPageFunc(ctx)
	}
	b = b.forUser(ctx.R)
	// the drawers of the forms of its templates (a copy of the panel: this
	// page's)
	c := *b
	b = &c
	b.hosts = b.formHosts(ctx)
	msgs := MessagesOf(ctx.Context())
	prefs := b.LoadPrefs(userID(ctx.R))
	def := cmp.Or(prefs.Period, PeriodDefault)
	period := PeriodOf(ctx.R, b.Now(), def)
	customize := ctx.R.FormValue("customize") == "1"

	r.PageTitle = b.TTitle(ctx.Context())
	body := h.Div(cardStyle).Class("dashboard pa-4").Attr("data-dashboard", b.id)
	body.AppendChildren(b.header(ctx, msgs, &prefs, period, customize))
	if b.intro != nil {
		body.AppendChildren(b.intro(ctx))
	}

	layout := b.layout(&prefs)
	sections, any := b.sections(ctx, msgs, layout, "", &prefs, period, customize)
	if customize {
		body.AppendChildren(b.customizeTools(ctx, msgs, &prefs, layout))
	}
	body.AppendChildren(sections...)
	if !any && !customize {
		body.AppendChildren(v.VAlert(h.Text(msgs.NoWidgets)).Type("info").Variant(v.VariantTonal).Class("mt-4"))
	}
	r.Body = body
	if customize {
		// the dialogs' locals (customizeTools)
		r.Body = web.Scope(body).Slot("{ locals }").LocalsInit(customizeLocals)
	}
	if hs := hostsOf(b.hosts); len(hs) > 0 {
		r.Body = presets.FormHosts(h.HTMLComponents{r.Body}, hs...)
	}
	return
}

// Body is the panel drawn in a page of another (the profile's): its page's
// body.
func (b *Panel) Body(ctx *web.EventContext) h.HTMLComponent {
	r, _ := b.Page(ctx)
	return r.Body
}

// paramAt, in an event of a panel of a record: it is of a page that is not
// the record's (Panel.at).
const paramAt = "at"

func (b *Panel) prefEvent(op, arg string) string {
	return b.event(EventPref).Query("op", op).Query("arg", arg).Go()
}

// event is the event name of the panel (its query's panel): of a record's
// panel at a page of its own (a widget's), its record too.
func (b *Panel) event(name string) *web.VueEventTagBuilder {
	ev := web.Plaid().EventFunc(name).Query(paramPanel, b.id)
	if b.at != "" {
		// to the page of the record; what it answers drawn for another page
		// too (paramAt)
		ev.URL(b.at).Query(paramAt, "1")
	}
	return ev
}

// pushPeriod is the event that opens the dashboard with key (custom: the
// locals' from and to), keeping the customize mode.
func pushPeriod(key string, customize bool) *web.VueEventTagBuilder {
	ev := web.Plaid().PushState(true).Query("period", key)
	if key == PeriodCustom {
		ev.Query("from", web.Var("locals.from")).Query("to", web.Var("locals.to"))
	}
	if customize {
		ev.Query("customize", "1")
	}
	return ev
}

func (b *Panel) header(ctx *web.EventContext, msgs *Messages, prefs *Prefs, period Period, customize bool) h.HTMLComponent {
	return b.headerWith(ctx, msgs, prefs, period, customize, true)
}

// headerWith is the top of a dashboard: the period; withTools, the tools of
// the dashboard's (customize) — none on a page of a group (GroupPage).
func (b *Panel) headerWith(ctx *web.EventContext, msgs *Messages, prefs *Prefs, period Period, customize, withTools bool) h.HTMLComponent {
	// the period: a select of the periods — the custom one shows its dates
	var periods []map[string]string
	for _, k := range Periods {
		periods = append(periods, map[string]string{"title": msgs.PeriodLabel(k), "value": k})
	}
	choose := web.Plaid().PushState(true).Query("period", web.Var("$event"))
	if customize {
		choose.Query("customize", "1")
	}
	selector := v.VSelect().Items(periods).ItemTitle("title").ItemValue("value").
		Attr(":model-value", fmt.Sprintf("locals.custom ? %q : %q", PeriodCustom, period.Key)).
		Label(msgs.Period).Density(v.DensityCompact).HideDetails(true).Variant(v.VariantOutlined).
		PrependInnerIcon("mdi-calendar-range").
		Style("min-width: 200px; max-width: 240px").
		Attr("data-dashboard-period", period.Key).
		Attr("aria-label", msgs.Period).
		Attr("@update:model-value", fmt.Sprintf(`(k) => { if (k === %q) { locals.custom = true } else { locals.custom = false; (($event) => %s)(k) } }`,
			PeriodCustom, choose.Go()))
	from, to := ctx.R.FormValue("from"), ctx.R.FormValue("to")
	if period.Key != PeriodCustom {
		from, to = period.From.Format("2006-01-02"), period.To.Add(-time.Second).Format("2006-01-02")
	}
	custom := h.Div(
		v.VTextField().Type("date").Label(msgs.From).Density(v.DensityCompact).HideDetails(true).Attr("v-model", "locals.from").Style("max-width:180px"),
		v.VTextField().Type("date").Label(msgs.To).Density(v.DensityCompact).HideDetails(true).Attr("v-model", "locals.to").Style("max-width:180px"),
		v.VBtn(msgs.Apply).Color("primary").Variant(v.VariantFlat).Attr("@click", pushPeriod(PeriodCustom, customize).Go()),
	).Class("d-flex flex-wrap align-center ga-2 mt-2").Attr("v-if", "locals.custom")

	toggle := "1"
	label, icon := msgs.Customize, "mdi-view-dashboard-edit-outline"
	if customize {
		toggle, label, icon = "", msgs.Done, "mdi-check"
	}
	cust := web.Plaid().PushState(true).Query("period", period.Key)
	if period.Key == PeriodCustom {
		cust.Query("from", from).Query("to", to)
	}
	if toggle != "" {
		cust.Query("customize", toggle)
	}
	tools := h.Div(
		v.VBtn(label).PrependIcon(icon).Variant(v.VariantTonal).Size(v.SizeSmall).Attr("@click", cust.Go()).Attr("data-dashboard-customize", true),
	).Class("d-flex align-center ga-2")
	if !withTools {
		tools = h.Div()
	}
	if customize {
		var items []map[string]string
		for _, k := range Periods {
			if k != PeriodCustom {
				items = append(items, map[string]string{"title": msgs.PeriodLabel(k), "value": k})
			}
		}
		tools.AppendChildren(
			v.VSelect().Items(items).ItemTitle("title").ItemValue("value").ModelValue(cmp.Or(prefs.Period, PeriodDefault)).
				Label(msgs.DefaultPeriod).Density(v.DensityCompact).HideDetails(true).Variant(v.VariantOutlined).
				PrependInnerIcon("mdi-calendar-range").Style("min-width: 200px; max-width: 240px").Attr("data-dashboard-default-period", true).
				Attr("@update:model-value", b.event(EventPref).Query("op", "period").Query("arg", web.Var("$event")).Go()),
			v.VBtn(msgs.Reset).PrependIcon("mdi-restore").Variant(v.VariantText).Size(v.SizeSmall).Attr("@click", b.prefEvent("reset", "")),
		)
	}
	// customizing, one period: the one the dashboard opens with (its tools);
	// the widgets show no numbers there
	var chooser, dates h.HTMLComponent = selector, custom
	if customize {
		chooser, dates = nil, nil
	}
	return web.Scope(
		h.Div(
			// the title is the page's (its bar, PageTitle): not again here
			chooser,
			v.VSpacer(),
			tools,
		).Class("d-flex flex-wrap align-center ga-2"),
		dates,
	).Slot("{ locals }").LocalsInit(fmt.Sprintf("{custom: %t, from: %q, to: %q}", period.Key == PeriodCustom, from, to))
}

// sectionHead is the title and the icon of the section s: the user's, or
// its group's (none: a group with no title).
func (b *Panel) sectionHead(ctx *web.EventContext, s Section) (title, icon string) {
	if s.Custom {
		return s.Title, s.Icon
	}
	if g := b.groupOf(s.ID); g != nil {
		if g.Title != nil {
			title = g.Title(ctx.Context())
		}
		return title, g.Icon
	}
	return "", ""
}

// sections are the sections in parent ("": the top) of the layout ss, each
// with the sections in it; any: one has a widget. Out of the customize
// mode, a section with no widget in it or under it is not drawn.
func (b *Panel) sections(ctx *web.EventContext, msgs *Messages, ss []Section, parent string, prefs *Prefs, period Period, customize bool) (out h.HTMLComponents, any bool) {
	kids := children(ss, parent)
	for i, sec := range kids {
		ws := b.sectionWidgets(ctx.R, sec, prefs, customize)
		inner, innerAny := b.sections(ctx, msgs, ss, sec.ID, prefs, period, customize)
		if len(ws) == 0 && !innerAny && !customize {
			continue
		}
		any = any || len(ws) > 0 || innerAny
		out = append(out, b.section(ctx, msgs, ss, sec, ws, inner, prefs, period, customize, i == 0, i == len(kids)-1))
	}
	return
}

// parentChoices are the sections the section id may be put in (all, but
// itself and those under it), as the items of a select — "" the top first.
func (b *Panel) parentChoices(ctx *web.EventContext, msgs *Messages, ss []Section, id string) []map[string]string {
	out := []map[string]string{{"title": msgs.TopLevel, "value": ""}}
	var walk func(parent, prefix string)
	walk = func(parent, prefix string) {
		for _, s := range children(ss, parent) {
			if id != "" && isUnder(ss, s.ID, id) {
				continue
			}
			title, _ := b.sectionHead(ctx, s)
			out = append(out, map[string]string{"title": prefix + cmp.Or(title, msgs.Untitled), "value": s.ID})
			walk(s.ID, prefix+"— ")
		}
	}
	walk("", "")
	return out
}

func (b *Panel) section(ctx *web.EventContext, msgs *Messages, ss []Section, s Section, ws []*Widget, inner h.HTMLComponents, prefs *Prefs, period Period, customize, first, last bool) h.HTMLComponent {
	title, icon := b.sectionHead(ctx, s)
	collapsed := prefs.collapsed(s.ID) && !customize
	box := h.Div().Class("mt-6").Attr("data-dashboard-group", s.ID)
	if g := b.groupOf(s.ID); g != nil && g.Untitled && !s.Custom && !customize {
		title = ""
	}
	if title != "" || customize {
		head := h.Div(
			h.If(icon != "", v.VIcon(icon).Size(v.SizeSmall).Class("me-2 text-medium-emphasis")),
			h.Div(inert.Text(cmp.Or(title, msgs.Untitled))).Class("text-subtitle-1 font-weight-bold").
				ClassIf("text-disabled", title == ""),
			v.VSpacer(),
		).Class("d-flex align-center mb-2")
		if customize {
			// dragged by it among its siblings (dashScript: secStart)
			head.Children(append([]h.HTMLComponent{v.VIcon("mdi-drag").Size(v.SizeSmall).
				Class("me-1 text-medium-emphasis dashboard-section-handle").
				Attr("draggable", "true", "title", msgs.DragSection, "aria-label", msgs.DragSection, "data-dashboard-section-drag", s.ID).
				Attr("@dragstart", dashCall("secStart")).Attr("@dragend", dashCall("end"))}, head.GetChildren()...)...)
			box.Attr("@dragover", dashCall("secOver")).Attr("@drop", dashCall("secDrop"))
			if !first {
				head.AppendChildren(iconBtn("mdi-arrow-up", msgs.MoveUp, b.prefEvent("section-up", s.ID)).Attr("data-dashboard-section-up", s.ID))
			}
			if !last {
				head.AppendChildren(iconBtn("mdi-arrow-down", msgs.MoveDown, b.prefEvent("section-down", s.ID)).Attr("data-dashboard-section-down", s.ID))
			}
			// widgets added into it (the dialog of adding, its target this)
			head.AppendChildren(iconBtn("mdi-plus", msgs.AddHere, fmt.Sprintf(
				"locals.add = []; locals.addTarget = %s; locals.addTitle = %s; locals.addOpen = true",
				h.JSONString(s.ID), h.JSONString(b.sectionPath(ctx, msgs, ss, s.ID)))).
				Attr("data-dashboard-section-add", s.ID))
			// its title and icon (its own), the section it is in (any)
			head.AppendChildren(iconBtn("mdi-pencil-outline", msgs.EditSection, fmt.Sprintf(
				"locals.secId = %s; locals.secCustom = %t; locals.secTitle = %s; locals.secIcon = %s; locals.secParent = %s; locals.secParents = %s; locals.secOpen = true",
				h.JSONString(s.ID), s.Custom, h.JSONString(s.Title), h.JSONString(s.Icon), h.JSONString(s.Parent),
				h.JSONString(b.parentChoices(ctx, msgs, ss, s.ID)))).
				Attr("data-dashboard-section-edit", s.ID))
			if s.Custom {
				head.AppendChildren(iconBtn("mdi-delete-outline", msgs.DeleteSection, b.prefEvent("section-delete", s.ID)).
					Attr("data-dashboard-section-delete", s.ID))
			}
		} else {
			op, ic, tip := "collapse", "mdi-chevron-up", msgs.Collapse
			if collapsed {
				op, ic, tip = "expand", "mdi-chevron-down", msgs.Expand
			}
			head.AppendChildren(v.VBtn("").Icon(ic).Variant(v.VariantText).Size(v.SizeSmall).Attr("title", tip, "aria-label", tip).
				Attr("@click", b.prefEvent(op, s.ID)).Attr("data-dashboard-collapse", s.ID))
		}
		box.AppendChildren(head)
	}
	if collapsed {
		return box
	}
	// the sections in it: after its widgets, indented, a line on their left
	var sub h.HTMLComponent
	if len(inner) > 0 {
		sub = h.Div(inner...).Class("dashboard-children ps-4 ms-2").
			Style("border-left: 2px solid rgba(var(--v-border-color), var(--v-border-opacity))").
			Attr("data-dashboard-children", s.ID)
	}
	var cols h.HTMLComponents
	for i, w := range ws {
		size := prefs.sizeOf(w)
		inCol := []h.HTMLComponent{b.card(ctx, msgs, w, prefs, period, customize, i == 0, i == len(ws)-1)}
		if customize {
			// its width in columns of the row (of 12), by its right edge
			inCol = append(inCol, h.Div().Class("dashboard-resize").
				Attr("title", msgs.Resize, "aria-label", msgs.Resize, "data-dashboard-resize", w.ID).
				Attr("@pointerdown", dashCall("resizeStart")))
		}
		col := v.VCol(inCol...).Cols(12).Sm(min(12, int(size)*2)).Md(int(size))
		if customize {
			// dragged to its place, resized by its right edge (the
			// dashboard's script: dashScript)
			col.Attr("draggable", "true").Attr("data-dashboard-col", w.ID).Attr("data-dashboard-size", int(size)).
				Attr("@dragstart", dashCall("start")).Attr("@dragend", dashCall("end")).Class("dashboard-col")
		}
		cols = append(cols, col)
	}
	row := v.VRow(cols...).Dense(true)
	if customize {
		row.Attr("data-dashboard-row", s.ID).Class("dashboard-row").
			Attr("@dragover", dashCall("over")).Attr("@dragleave", dashCall("leave")).Attr("@drop", dashCall("drop"))
	}
	// a section with no widget of its own but sections in it: no empty row
	// (but while customizing: a place to drop in)
	if len(ws) > 0 || customize {
		box.AppendChildren(row)
	}
	return box.AppendChildren(sub)
}

// sectionPath is the title of the section id with the ones it is in,
// "Top › In".
func (b *Panel) sectionPath(ctx *web.EventContext, msgs *Messages, ss []Section, id string) string {
	var parts []string
	for seen := 0; id != "" && seen <= len(ss); seen++ {
		s := section(ss, id)
		if s == nil {
			break
		}
		title, _ := b.sectionHead(ctx, *s)
		parts = append([]string{cmp.Or(title, msgs.Untitled)}, parts...)
		id = s.Parent
	}
	return strings.Join(parts, " › ")
}

// dashCall is a call of the dashboard's script (dashScript) by an event of
// the template — its window the element's: a template sees no window —.
func dashCall(f string) string {
	return "$event.target.ownerDocument.defaultView.__rvqDash && $event.target.ownerDocument.defaultView.__rvqDash." + f + "($event)"
}

func iconBtn(icon, tip, click string) *v.VBtnBuilder {
	return v.VBtn("").Icon(icon).Variant(v.VariantText).Size(v.SizeXSmall).Density(v.DensityComfortable).
		Attr("title", tip, "aria-label", tip, "@click.stop", click)
}

// loadEvent is the load of w, to the page it is drawn at: the address of the
// browser may be another's meanwhile — a dialog's, which the page opened.
func (b *Panel) loadEvent(r *http.Request, w *Widget, p Period) *web.VueEventTagBuilder {
	ev := b.event(EventLoad).Query("widget", w.ID)
	if b.at == "" {
		ev.URL(r.URL.EscapedPath())
	}
	if w.Stateful {
		ev.Query(paramState, stateOf(r, w))
	}
	return periodQuery(ev, r, p)
}

// refreshEvent is the load of w again, asked by a button of its header: with
// the state the address of the page has by then.
func (b *Panel) refreshEvent(ev *web.VueEventTagBuilder, w *Widget) string {
	if w.Stateful {
		ev.Query(paramState, web.Var(stateNow(w)))
	}
	return ev.Query("refresh", "1").Go()
}

func (b *Panel) card(ctx *web.EventContext, msgs *Messages, w *Widget, prefs *Prefs, period Period, customize, first, last bool) h.HTMLComponent {
	title := w.Title(ctx.Context())
	disabled := prefs.disabled(w.ID)
	var tools h.HTMLComponents
	if customize {
		tools = append(tools, v.VIcon("mdi-drag").Size(v.SizeSmall).Class("me-1 text-medium-emphasis dashboard-handle").
			Attr("title", msgs.Drag, "aria-label", msgs.Drag))
		if !first {
			tools = append(tools, iconBtn("mdi-arrow-up", msgs.MoveUp, b.prefEvent("up", w.ID)).Attr("data-dashboard-up", w.ID))
		}
		if !last {
			tools = append(tools, iconBtn("mdi-arrow-down", msgs.MoveDown, b.prefEvent("down", w.ID)).Attr("data-dashboard-down", w.ID))
		}
		if disabled {
			tools = append(tools, iconBtn("mdi-toggle-switch-off-outline", msgs.Enable, b.prefEvent("enable", w.ID)).Attr("data-dashboard-enable", w.ID))
		} else {
			tools = append(tools, iconBtn("mdi-toggle-switch-outline", msgs.Disable, b.prefEvent("disable", w.ID)).Attr("data-dashboard-disable", w.ID))
		}
		tools = append(tools, iconBtn("mdi-close", msgs.Remove, b.prefEvent("remove", w.ID)).Attr("data-dashboard-remove", w.ID))
	} else {
		if len(w.Live) > 0 {
			tools = append(tools, liveSelector(msgs, w))
		}
		tools = append(tools, b.pageBtn(ctx, msgs, w),
			iconBtn("mdi-refresh", msgs.Refresh, b.refreshEvent(b.loadEvent(ctx.R, w, period), w)).Attr("data-dashboard-refresh", w.ID))
		var items h.HTMLComponents
		if w.Link != nil {
			if href := w.Link(ctx); href != "" {
				items = append(items, v.VListItem(v.VListItemTitle(h.Text(msgs.Open))).PrependIcon("mdi-open-in-new").Href(href))
			}
		}
		if b.docs != nil {
			if href := b.docs(ctx, cmp.Or(w.Doc, w.ID)); href != "" {
				items = append(items, v.VListItem(v.VListItemTitle(h.Text(msgs.Help))).PrependIcon("mdi-help-circle-outline").Href(href).Attr("target", "_blank"))
			}
		}
		// made of a template: its options (its form), its deletion (asked)
		if hs := b.hosts[templateID(w)]; hs != nil && w.instance != nil {
			items = append(items,
				v.VListItem(v.VListItemTitle(h.Text(msgs.Configure))).PrependIcon("mdi-cog-outline").
					Attr("@click", hs.open(w)).
					Attr("data-dashboard-configure", w.ID),
			)
			switch {
			case configured(w):
				// the program's, configured: as it was registered again
				items = append(items, v.VListItem(v.VListItemTitle(h.Text(msgs.RestoreWidget))).PrependIcon("mdi-restore").
					Attr("@click", b.prefEvent("instance-restore", w.ID)).Attr("data-dashboard-restore", w.ID))
			case w.instance.Base().Registered == "":
				items = append(items, v.VListItem(v.VListItemTitle(h.Text(msgs.DeleteWidget))).PrependIcon("mdi-delete-outline").
					Attr("@click", "locals.delOpen = true").Attr("data-dashboard-delete", w.ID))
			}
		}
		items = append(items, v.VListItem(v.VListItemTitle(h.Text(msgs.Remove))).PrependIcon("mdi-close").Attr("@click", b.prefEvent("remove", w.ID)))
		tools = append(tools, v.VMenu(
			web.Slot(iconBtn("mdi-dots-vertical", title, "").Attr("v-bind", "props")).Name("activator").Scope("{ props }"),
			v.VList(items...).Density(v.DensityCompact),
		))
	}

	var body h.HTMLComponent
	if customize {
		body = h.Div(
			h.If(disabled, v.VChip(h.Text(msgs.Disabled)).Size(v.SizeSmall).Color("warning").Variant(v.VariantFlat).
				PrependIcon("mdi-toggle-switch-off-outline").Class("mb-2")),
			h.Div(h.Text(msgs.PeriodLabel(period.Key))),
		).Class("text-caption text-medium-emphasis py-4 text-center")
	} else {
		// a portal with children draws them, never its Loader: it starts
		// empty, the widget's body when its event answers
		body = web.Portal().Name(PortalName(w.ID)).Loader(b.loadEvent(ctx.R, w, period))
	}
	card := widgetCard(
		h.Div(
			h.Div(inert.Text(title)).Class("text-subtitle-2 text-truncate").Title(title),
			h.If(w.Periodic, v.VIcon("mdi-calendar-range").Size(v.SizeXSmall).Class("ms-1 text-medium-emphasis").Attr("title", msgs.FollowsPeriod)),
			v.VSpacer(),
			h.Div(tools...).Class("d-flex align-center flex-shrink-0"),
		).Class("d-flex align-center px-4 pt-3"),
		v.VCardText(body).Class("pt-2"),
	).Attr("data-dashboard-widget", w.ID)
	if disabled {
		// disabled: in its place, only while customizing, in the color that
		// says so
		card.Class("dashboard-disabled").Attr("data-dashboard-disabled", w.ID)
	}
	if w.instance != nil && w.instance.Base().Registered == "" && b.hosts[templateID(w)] != nil {
		// its deletion, asked
		del := v.VDialog(
			v.VCard(
				v.VCardText(h.Text(msgs.DeleteWidgetConfirm)).Class("pt-4"),
				v.VCardActions(
					v.VSpacer(),
					v.VBtn(msgs.Cancel).Variant(v.VariantText).Attr("@click", "locals.delOpen = false"),
					v.VBtn(msgs.DeleteWidget).Color("error").Variant(v.VariantFlat).
						Attr("@click", "locals.delOpen = false; "+b.prefEvent("instance-delete", w.ID)).
						Attr("data-dashboard-delete-confirm", w.ID),
				),
			),
		).Attr("v-model", "locals.delOpen").MaxWidth("420")
		return web.Scope(h.Div(card, del).Class("h-100")).Slot("{ locals }").LocalsInit(`{delOpen: false}`)
	}
	return card
}

// cacheKey is a user's widget over a period.
// cacheKey is the key of the blocks of the widget w for the user u over p,
// on the page at path — the same widget on another page (a group's panel, of
// an organization) may show other things: its load reads the page's.
func cacheKey(u uuid.UUID, w, path string, p Period, full bool) string {
	return strings.Join([]string{w, u.String(), path, p.Key, p.From.Format(time.RFC3339), p.To.Format(time.RFC3339), strconv.FormatBool(full)}, "|")
}

type cached struct {
	blocks []Block
	at     time.Time
}

// blocks are w's blocks over p for the request's user: the cache's while its
// TTL lasts, unless refresh.
func (b *Panel) blocks(ctx *web.EventContext, w *Widget, p Period, refresh bool) ([]Block, time.Time, error) {
	key := cacheKey(userID(ctx.R), w.ID, b.id+"|"+ScopeOf(ctx).Record+"|"+ctx.R.URL.Path, p, IsFull(ctx))
	// (of a state, never kept: there is no end of them)
	keep := true
	if w.Stateful {
		keep = stateOf(ctx.R, w) == ""
		ctx = withStated(ctx, &stated{b, w, p})
	}
	ttl := cmp.Or(w.TTL, time.Minute)
	for _, d := range w.Live {
		// reloaded every d: new blocks each time
		ttl = min(ttl, d/2)
	}
	now := b.Now()
	if !refresh && keep {
		if c, ok := b.cache.Load(key); ok && now.Sub(c.(*cached).at) < ttl {
			return c.(*cached).blocks, c.(*cached).at, nil
		}
	}
	bs, err := w.Load(ctx, p)
	if err != nil {
		return nil, now, err
	}
	if keep {
		b.cache.Store(key, &cached{blocks: bs, at: now})
	}
	return bs, now, nil
}

// Invalidate drops the cache of the widget id (every user, every period).
func (b *Builder) Invalidate(id string) {
	b.cache.Range(func(k, _ any) bool {
		if strings.HasPrefix(k.(string), id+"|") {
			b.cache.Delete(k)
		}
		return true
	})
}

// Render is the body of w over p for ctx (its blocks, or its error).
func (b *Panel) Render(ctx *web.EventContext, w *Widget, p Period, refresh bool) h.HTMLComponent {
	msgs := MessagesOf(ctx.Context())
	bs, at, err := b.blocks(ctx, w, p, refresh)
	if e := needsConfiguring(err); e != nil {
		// its options no longer good: what is wrong, and where to put it right
		return v.VAlert(h.Div(h.Text(e.msg)), h.Div(h.Text(msgs.ConfigureHint)).Class("text-caption mt-1")).
			Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact).Attr("data-dashboard-needs-configuring", w.ID)
	}
	if err != nil {
		log.Printf("dashboard: widget %s: %v", w.ID, err)
		return v.VAlert(
			h.Div(h.Text(msgs.LoadError)),
			v.VBtn(msgs.Retry).Size(v.SizeSmall).Variant(v.VariantText).Class("mt-1").
				Attr("@click", b.loadEvent(ctx.R, w, p).Query("refresh", "1").Go()),
		).Type("error").Variant(v.VariantTonal).Density(v.DensityCompact).Attr("data-dashboard-error", w.ID)
	}
	rc := &renderCtx{b: b, w: w, ctx: ctx, msgs: msgs, period: p}
	out := h.Div().Attr("data-dashboard-body", w.ID)
	// opened at a point of a chart: the way back
	out.AppendChildren(rc.crumbs())
	for _, bl := range bs {
		if bl != nil {
			out.AppendChildren(bl.render(rc))
		}
	}
	clock := "15:04"
	if len(w.Live) > 0 {
		clock = "15:04:05"
	}
	out.AppendChildren(h.Div(h.Text(strings.ReplaceAll(msgs.UpdatedAt, "{time}", at.Format(clock)))).
		Class("text-caption text-disabled mt-2 text-end"))
	return out
}

// widgetOf is the request's widget, if visible.
func (b *Panel) widgetOf(r *http.Request) (*Widget, error) {
	w := b.widget(r.FormValue("widget"))
	if w == nil || !w.visible(r) || w.Load == nil {
		return nil, presets.ErrRecordNotFound
	}
	return w, nil
}

func (b *Panel) eventPeriod(ctx *web.EventContext) Period {
	prefs := b.LoadPrefs(userID(ctx.R))
	return PeriodOf(ctx.R, b.Now(), cmp.Or(prefs.Period, PeriodDefault))
}

func (b *Panel) onLoad(ctx *web.EventContext) (r web.EventResponse, err error) {
	w, err := b.widgetOf(ctx.R)
	if err != nil {
		// not a widget, or not the user's: as if there were none
		http.NotFound(ctx.W, ctx.R)
		return r, nil
	}
	refresh := ctx.R.FormValue("refresh") == "1"
	if w.Stateful && ctx.R.FormValue(paramStateSet) == "1" {
		r.RunScript = stateScript(w, stateOf(ctx.R, w))
	}
	body := b.Render(ctx, w, b.eventPeriod(ctx), refresh)
	if refresh {
		r.UpdatePortal(PortalName(w.ID), body)
	} else {
		r.Body = body
	}
	return
}

func (b *Panel) onAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	w, err := b.widgetOf(ctx.R)
	if err != nil {
		http.NotFound(ctx.W, ctx.R)
		return r, nil
	}
	msgs := MessagesOf(ctx.Context())
	f := w.Actions[ctx.R.FormValue("action")]
	if f == nil {
		return r, presets.ErrRecordNotFound
	}
	if aerr := f(ctx, ctx.R.FormValue("arg")); aerr != nil {
		ctx.ShowMessage(strings.ReplaceAll(msgs.ActionFailed, "{error}", aerr.Error()), "error")
	} else {
		ctx.ShowMessage(msgs.ActionDone)
	}
	b.Invalidate(w.ID)
	r.UpdatePortal(PortalName(w.ID), b.Render(ctx, w, b.eventPeriod(ctx), true))
	return
}

func (b *Panel) onPref(ctx *web.EventContext) (r web.EventResponse, err error) {
	uid := userID(ctx.R)
	if uid == uuid.Nil {
		return r, presets.ErrRecordNotFound
	}
	prefs := b.LoadPrefs(uid)
	op, arg := ctx.R.FormValue("op"), ctx.R.FormValue("arg")
	known := func(id string) bool { return b.widget(id) != nil }
	switch op {
	case "size":
		w := b.widget(arg)
		n, err := strconv.Atoi(ctx.R.FormValue("size"))
		if w == nil || err != nil || Size(n) < MinSize || Size(n) > Full {
			return r, presets.ErrRecordNotFound
		}
		prefs.resize(w, Size(n))
	case "remove", "hide":
		if !known(arg) {
			return r, presets.ErrRecordNotFound
		}
		b.remove(&prefs, arg)
	case "add", "show":
		var ids []string
		for _, id := range strings.Split(arg, ",") {
			if known(id) {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return r, presets.ErrRecordNotFound
		}
		b.add(&prefs, ids...)
	case "add-to":
		var ids []string
		for _, id := range strings.Split(arg, ",") {
			if known(id) {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 || !b.moveTo(&prefs, ctx.R.FormValue("section"), ids...) {
			return r, presets.ErrRecordNotFound
		}
	case "disable", "enable":
		if !known(arg) {
			return r, presets.ErrRecordNotFound
		}
		prefs.Disabled = toggle(prefs.Disabled, arg, op == "disable")
	case "collapse", "expand":
		prefs.Collapsed = toggle(prefs.Collapsed, arg, op == "collapse")
	case "up", "down":
		if !known(arg) {
			return r, presets.ErrRecordNotFound
		}
		b.moveWidget(&prefs, arg, map[string]int{"up": -1, "down": 1}[op])
	case "layout":
		var given []Section
		if json.Unmarshal([]byte(arg), &given) != nil {
			return r, presets.ErrRecordNotFound
		}
		b.arrange(&prefs, given)
	case "section":
		// a new section, or one of the user's own: its title; a group's:
		// its parent only
		if titleMissing(b.layout(&prefs), arg, ctx.R.FormValue("title")) {
			return r, errors.New(MessagesOf(ctx.Context()).SectionTitleRequired)
		}
		b.saveSection(&prefs, arg, ctx.R.FormValue("title"), ctx.R.FormValue("icon"), ctx.R.FormValue("parent"))
	case "section-delete":
		b.deleteSection(&prefs, arg)
	case "section-up", "section-down":
		b.moveSection(&prefs, arg, map[string]int{"section-up": -1, "section-down": 1}[op])
	case "period":
		if _, ok := periodSpans[arg]; !ok {
			return r, presets.ErrRecordNotFound
		}
		prefs.Period = arg
	case "instance-delete":
		// a widget made of a template: deleted (theirs only)
		if !b.deleteInstance(ctx.R, arg) {
			return r, presets.ErrRecordNotFound
		}
		// and its place in the layout
		prefs.forget(arg)
		if err = b.SavePrefs(uid, prefs); err != nil {
			return
		}
		r.RunScript = "window.location.reload()"
		return
	case "instance-restore":
		// one of the program's the user configured: as registered again
		if !b.restoreInstance(ctx, arg) {
			return r, presets.ErrRecordNotFound
		}
		r.RunScript = "window.location.reload()"
		return
	case "reset":
		if err = b.ResetPrefs(uid); err != nil {
			return
		}
		r.RunScript = "window.location.reload()"
		return
	default:
		return r, presets.ErrRecordNotFound
	}
	if err = b.SavePrefs(uid, prefs); err != nil {
		return
	}
	// the page again as it is (its period, its mode: the URL's)
	r.RunScript = "window.location.reload()"
	return
}

// liveSelector is the selector of how often w reloads itself (w.Live, the
// first by default): the choice kept in the browser (localStorage), the
// body of w reloaded every one while the page is shown.
func liveSelector(msgs *Messages, w *Widget) h.HTMLComponent {
	ms := make([]int64, len(w.Live))
	for i, d := range w.Live {
		ms[i] = d.Milliseconds()
	}
	fmtD := func(d int64) string {
		if d%1000 == 0 {
			return strconv.FormatInt(d/1000, 10) + " s"
		}
		return strconv.FormatInt(d, 10) + " ms"
	}
	var items h.HTMLComponents
	for _, d := range ms {
		items = append(items, v.VListItem(v.VListItemTitle(h.Text(fmtD(d)))).
			Attr(":active", fmt.Sprintf("live.every === %d", d)).
			Attr("@click", fmt.Sprintf("live.every = %d", d)).
			Attr("data-dashboard-live-choice", strconv.FormatInt(d, 10)))
	}
	labels := map[string]string{}
	for _, d := range ms {
		labels[strconv.FormatInt(d, 10)] = fmtD(d)
	}
	setup := fmt.Sprintf(`({watch, $scope, window}) => {
	const live = $scope.value.live, key = "rvq-dash-live:" + %s, allowed = %s;
	try { const v = +window.localStorage.getItem(key); if (allowed.includes(v)) live.every = v; } catch (e) {}
	let id = 0;
	const start = () => {
		window.clearInterval(id);
		id = window.setInterval(() => {
			// the page not shown, or a login up (the session gone): not now —
			// a reload would only wait for the login (corejs Builder.login)
			if (window.document.hidden || (window.__goplaid && window.__goplaid.loginPending)) return;
			const p = window.__goplaid.portals[%s];
			if (p) p.reload();
		}, live.every);
	};
	live.stop = () => window.clearInterval(id);
	watch(() => live.every, (v) => { try { window.localStorage.setItem(key, String(v)); } catch (e) {} start(); });
	start();
}`, h.JSONString(w.ID), h.JSONString(ms), h.JSONString(PortalName(w.ID)))
	return h.Tag("user-component").
		Attr(":scope", fmt.Sprintf(`{live: {every: %d, labels: %s}}`, ms[0], h.JSONString(labels))).
		Attr(":setup", "[("+setup+")]").
		Attr("@before-unmount", "(a) => a.$scope.value.live.stop && a.$scope.value.live.stop()").
		Children(web.Slot(
			v.VMenu(
				web.Slot(
					v.VChip(h.Text("{{ live.labels[String(live.every)] }}")).Size(v.SizeXSmall).Variant(v.VariantTonal).
						PrependIcon("mdi-timer-sync-outline").Class("me-1").
						Attr("v-bind", "props", "title", msgs.LiveEvery, "aria-label", msgs.LiveEvery, "data-dashboard-live", w.ID),
				).Name("activator").Scope("{ props }"),
				v.VList(append(h.HTMLComponents{v.VListSubheader(h.Text(msgs.LiveEvery))}, items...)...).Density(v.DensityCompact),
			),
		).Name("default").Scope("{ live }"))
}
