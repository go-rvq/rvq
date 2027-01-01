package dashboard

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// PanelHome is the panel of the admin's home page (Panel.Home).
const PanelHome = "home"

// Panel is a dashboard: the widgets of the groups it takes (Group,
// AllGroups) and the ones it takes alone (Widget), but those left out
// (Without, WithoutGroup); drawn as the admin's home page (Home), as a page
// of the detail of a model's records (Record) or in a page of its own
// (Body). Each user customizes each panel (Prefs): their layout the same for
// every record of it; none, everything shown.
type Panel struct {
	*Builder
	id           string
	made         bool
	title        func(ctx context.Context) string
	allGroups    bool
	groupIDs     []string
	widgetIDs    []string
	without      []string
	withoutGroup []string
	intro        func(ctx *web.EventContext) h.HTMLComponent
	// record: the model whose records' detail it is a page of (Record)
	record *presets.ModelBuilder
	// readable says the user of the request may read the record id of the
	// panel (Record: readable)
	readable func(ctx *web.EventContext, id string) bool
	path     string
	// at: the page of the panel of a record, when drawn in another page
	// (the catalog's preview, atRecord): its events go there, where the
	// record is the path's
	at string
	// extra are the widgets the user of the request made on it (forUser)
	extra []*Widget
	// recordID: of a panel of a record drawn in another page (RecordBody),
	// its record, else the path's
	recordID string
	// hosts are the drawers of the forms of its templates on the page drawn
	hosts map[string]*tplHosts
	// recordParents are the parents of recordID
	recordParents []model.ID
	// instances are the widgets the program made of templates on it
	// (Instance)
	instances []*registered
}

// Panel makes the panel id, its owner's: made twice is an error.
func (b *Builder) Panel(id string) *Panel {
	pn := b.GetPanel(id)
	if pn.made {
		panic(fmt.Sprintf("dashboard: the panel %q made twice", id))
	}
	pn.made = true
	return pn
}

// GetPanel is the panel id, to put widgets in: made by its owner (Panel)
// before or after — Install says one never made.
func (b *Builder) GetPanel(id string) *Panel {
	for _, pn := range b.panels {
		if pn.id == id {
			return pn
		}
	}
	pn := &Panel{Builder: b, id: id}
	b.panels = append(b.panels, pn)
	return pn
}

// Panels are the panels made.
func (b *Builder) Panels() []*Panel {
	var out []*Panel
	for _, pn := range b.panels {
		if pn.made {
			out = append(out, pn)
		}
	}
	return out
}

// ID is the panel's id.
func (pn *Panel) ID() string { return pn.id }

// Title is the panel's title (its page's; the home's: the dashboard's).
func (pn *Panel) Title(f func(ctx context.Context) string) *Panel {
	pn.title = f
	return pn
}

// TTitle is the title of the panel.
func (pn *Panel) TTitle(ctx context.Context) string {
	if pn.title != nil {
		return pn.title(ctx)
	}
	return MessagesOf(ctx).Dashboard
}

// AllGroups: every group's widgets (the home).
func (pn *Panel) AllGroups() *Panel {
	pn.allGroups = true
	return pn
}

// Group takes the widgets of g — the ones registered after too, by any
// package.
func (pn *Panel) Group(g *GroupBuilder) *Panel {
	if !slices.Contains(pn.groupIDs, g.ID()) {
		pn.groupIDs = append(pn.groupIDs, g.ID())
	}
	return pn
}

// Widget takes the widgets ws alone (not their whole groups).
func (pn *Panel) Widget(ws ...*WidgetBuilder) *Panel {
	for _, w := range ws {
		if !slices.Contains(pn.widgetIDs, w.ID()) {
			pn.widgetIDs = append(pn.widgetIDs, w.ID())
		}
	}
	return pn
}

// Without leaves the widgets ws out (of a group it takes).
func (pn *Panel) Without(ws ...*WidgetBuilder) *Panel {
	for _, w := range ws {
		pn.without = append(pn.without, w.ID())
	}
	return pn
}

// WithoutGroup leaves the group g out (of AllGroups).
func (pn *Panel) WithoutGroup(g *GroupBuilder) *Panel {
	pn.withoutGroup = append(pn.withoutGroup, g.ID())
	return pn
}

// Intro, when given, is drawn under its top (a greeting).
func (pn *Panel) Intro(f func(ctx *web.EventContext) h.HTMLComponent) *Panel {
	pn.intro = f
	return pn
}

// Home makes the panel the admin's home page.
func (pn *Panel) Home() *Panel {
	pn.p.HomePageFunc(pn.Page)
	return pn
}

// HomeInMenu puts the home (Home) first in the side menu: the panel's
// title, in the language of the request (the dashboard's: "Painel"), linking
// the home of the account of the page; active there.
func (pn *Panel) HomeInMenu() *Panel {
	pn.p.AddMenuRootFunc(func(ctx *web.EventContext) ([]*presets.MenuNode, []string, string) {
		href := pn.p.URIPrefixCtx(ctx.R.Context())
		if href == "" {
			href = "/"
		}
		node := &presets.MenuNode{Title: pn.TTitle(ctx.Context()), Value: href,
			Props: map[string]any{"href": href, "prependIcon": "mdi-view-dashboard-outline"}}
		active := ""
		if strings.TrimSuffix(ctx.R.URL.Path, "/") == strings.TrimSuffix(href, "/") {
			active = href
		}
		return []*presets.MenuNode{node}, nil, active
	})
	return pn
}

// Record makes the panel a page of the detail of the records of mb, at path
// ("/painel"): its scope the record of the page (ScopeOf) — only from the
// path —, its widgets those of a record of mb (Scopes); the page of one of
// its widgets under it (path+WidgetSubPath). Its page is returned by
// RecordPage (for the menu: a group's page, the selector's).
func (pn *Panel) Record(mb *presets.ModelBuilder, path string) *Panel {
	pn.record, pn.path, pn.readable = mb, path, readable(mb)
	layout := func(f func(ctx *web.EventContext) (web.PageResponse, error)) func(*web.EventContext, model.ID, []model.ID, func() (any, error)) (web.PageResponse, error) {
		return func(ctx *web.EventContext, _ model.ID, _ []model.ID, _ func() (any, error)) (web.PageResponse, error) {
			return f(ctx)
		}
	}
	page := mb.Detailing().PagesRegistrator().New(presets.HttpPage(path).TitleFunc(pn.TTitle).MenuIcon("mdi-view-dashboard-outline"))
	page.SubPage(WidgetSubPath).RecordLayout(layout(pn.recordWidgetPage)).Build()
	page.RecordLayout(layout(pn.Page)).Build()
	return pn
}

// atRecord is the panel of a record drawn in another page for the record
// id of its model, under the parents: a copy whose events go to the panel's
// page of the record (its record and its parents the path's there, read
// again) — the preview of a widget in the catalog.
func (pn *Panel) atRecord(id string, parents ...model.ID) *Panel {
	c := *pn
	c.at = pn.record.Info().DetailingHref(id, parents...) + pn.path
	return &c
}

// RecordPage is the page of the panel of a record (Record), nil none.
func (pn *Panel) RecordPage() *presets.HttpPageBuilder {
	if pn.record == nil {
		return nil
	}
	return pn.record.Detailing().PagesRegistrator().GetHttpPage(pn.path)
}

// takes says the panel takes the widget w: of its scope (Scopes), and of
// the groups or the widgets it takes.
func (pn *Panel) takes(w *Widget) bool {
	if !pn.scopeOf(w).accepts(pn.record) || slices.Contains(pn.without, w.ID) {
		return false
	}
	if slices.Contains(pn.widgetIDs, w.ID) || slices.Contains(pn.groupIDs, w.Group) {
		return true
	}
	return pn.allGroups && !slices.Contains(pn.withoutGroup, w.Group)
}

// scopeOf is the scope of the widget w: its own, else its group's.
func (b *Builder) scopeOf(w *Widget) Scopes {
	if w.Scope != nil {
		return *w.Scope
	}
	return b.GetGroup(w.Group).g.Scope
}

// all are the widgets of the panel (the dynamic too), of the groups made.
func (pn *Panel) all() []*Widget {
	var out []*Widget
	for _, g := range pn.groups {
		if !g.made {
			continue
		}
		for _, w := range g.Widgets() {
			if pn.takes(w.w) {
				out = append(out, w.w)
			}
		}
	}
	return append(out, pn.extra...)
}

// Widgets are the widgets of the panel (the dynamic too).
func (pn *Panel) Widgets() []*Widget { return pn.all() }

// RecordModel is the model whose records' detail the panel is a page of
// (Record), nil none.
func (pn *Panel) RecordModel() *presets.ModelBuilder { return pn.record }

// widget is the widget id of the panel, nil none.
func (pn *Panel) widget(id string) *Widget {
	for _, w := range pn.all() {
		if w.ID == id {
			return w
		}
	}
	return nil
}

// sortedGroups are the groups of the panel's widgets, by Order.
func (pn *Panel) sortedGroups() []*Group {
	var gs []*Group
	for _, w := range pn.all() {
		if g := pn.Builder.groupOf(w.Group); g != nil && !slices.Contains(gs, g) {
			gs = append(gs, g)
		}
	}
	slices.SortStableFunc(gs, func(a, c *Group) int { return cmp.Compare(a.Order, c.Order) })
	return gs
}

// groupOf is the group id of the panel, nil none.
func (pn *Panel) groupOf(id string) *Group {
	for _, g := range pn.sortedGroups() {
		if g.ID == id {
			return g
		}
	}
	return nil
}

// groupOf is the group id made, nil none.
func (b *Builder) groupOf(id string) *Group {
	for _, g := range b.groups {
		if g.made && g.g.ID == id {
			return g.g
		}
	}
	return nil
}

// Scope is what a widget is loaded for: its panel and, of a panel of a
// record (Record), the record's id.
type Scope struct {
	Panel  string
	Record string
	// Parents are the records the record is under, from the top (its
	// organization, a project's), when the user may read them all; else none
	Parents []model.ID
}

type scopeKey struct{}

// ScopeOf is the scope of the request of a widget (its Load): the panel and
// the record it is of.
func ScopeOf(ctx *web.EventContext) Scope {
	s, _ := ctx.R.Context().Value(scopeKey{}).(Scope)
	return s
}

// WithScope is r in the scope s (what a panel's request is in: ScopeOf) —
// a test's request of a widget.
func WithScope(r *http.Request, s Scope) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), scopeKey{}, s))
}

// ScopeOfRequest is ScopeOf of a request: in the rules of a widget (Allowed,
// AllowedFor).
func ScopeOfRequest(r *http.Request) Scope {
	return ScopeOf(eventContext(r))
}

// scoped is ctx in the scope of the panel: its record the page's (the
// {id} of its path — the events are at the page's URL; never a query's).
// ok false: a panel of a record with none, or one the user may not read —
// nothing of it is shown (not found).
func (pn *Panel) scoped(ctx *web.EventContext) (_ *web.EventContext, ok bool) {
	s := Scope{Panel: pn.id}
	if pn.record != nil {
		s.Record = cmp.Or(pn.recordID, ctx.R.PathValue(presets.ParamID))
		if pn.recordID == "" && len(pn.record.Parents()) > 0 {
			// under its parents, of the path: those of a page are in its context,
			// not those of an event at it
			if s.Parents = presets.ParentsModelID(ctx.R); len(s.Parents) == 0 {
				ids, err := pn.record.ParseParentsID(ctx.R)
				if err != nil {
					return ctx, false
				}
				s.Parents = ids
				ctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(ids)))
			}
		}
		if s.Record == "" || !pn.readable(ctx, s.Record) {
			return ctx, false
		}
		if pn.recordID != "" {
			s.Parents = pn.recordParents
		}
		// said to the widgets only when the user may read them: of an address,
		// nobody checked they are the record's. The record's own page is not
		// refused (one shared, its parents not)
		if !readsAll(ctx, pn.record.Parents(), s.Parents) {
			s.Parents = nil
		}
	}
	ctx.R = WithScope(ctx.R, s)
	return ctx, true
}

// readable says the user of the request may read the record id of mb: its
// permission of reading, and its fetch as its detail does it (the model's
// scope of reading: the records shared with the user, their own) — the
// parents of the request's path (none out of a page of the record: a
// nested model's record is then refused).
func readable(mb *presets.ModelBuilder) func(ctx *web.EventContext, id string) bool {
	return func(ctx *web.EventContext, id string) bool {
		mid, err := mb.ParseRecordID(id)
		if err != nil || mb.Permissioner().Reader(ctx.R, mid, presets.ParentsModelID(ctx.R)...).Denied() {
			return false
		}
		fetch := mb.Detailing().GetFetchFunc()
		return fetch != nil && fetch(mb.NewModel(), mid, ctx) == nil
	}
}

// paramPanel is the panel of an event (its query).
const paramPanel = "panel"

// panelOf is the panel of the request (its query's), the home's by default;
// nil one not made.
func (b *Builder) panelOf(r *http.Request) *Panel {
	id := cmp.Or(r.FormValue(paramPanel), PanelHome)
	for _, pn := range b.panels {
		if pn.id == id && pn.made {
			return pn
		}
	}
	return nil
}

// check panics on a group or a panel referred to (GetGroup, GetPanel) and
// never made: once every package registered its (Install's AfterBuild).
func (b *Builder) check() {
	for _, g := range b.groups {
		if !g.made {
			panic(fmt.Sprintf("dashboard: the group %q is referred to (GetGroup) but never made (Group)", g.g.ID))
		}
	}
	for _, g := range b.groups {
		for _, t := range g.templates {
			if s := t.t.checkScope(); s != "" {
				panic(fmt.Sprintf("dashboard: the scope of the template %q: %s", t.t.ID, s))
			}
		}
	}
	for _, pn := range b.panels {
		for _, i := range pn.instances {
			if !i.t.widget.Scope.accepts(pn.record) {
				panic(fmt.Sprintf("dashboard: the panel %q has the instance %q of the template %q, not of its scope (%s)", pn.id, i.name, i.t.ID, pn.scopeName()))
			}
		}
		if !pn.made {
			panic(fmt.Sprintf("dashboard: the panel %q is referred to (GetPanel) but never made (Panel)", pn.id))
		}
		// what it takes by name: of its scope (AllGroups skips the others)
		for _, id := range pn.groupIDs {
			if !b.GetGroup(id).g.Scope.accepts(pn.record) {
				panic(fmt.Sprintf("dashboard: the panel %q takes the group %q, not of its scope (%s)", pn.id, id, pn.scopeName()))
			}
		}
		for _, id := range pn.widgetIDs {
			if w := b.widget(id); w != nil && !b.scopeOf(w).accepts(pn.record) {
				panic(fmt.Sprintf("dashboard: the panel %q takes the widget %q, not of its scope (%s)", pn.id, id, pn.scopeName()))
			}
		}
	}
}

// scopeName says the scope of the panel: global, or the model of its record.
func (pn *Panel) scopeName() string {
	if pn.record == nil {
		return "global"
	}
	return "a record of " + pn.record.Info().URIName()
}
