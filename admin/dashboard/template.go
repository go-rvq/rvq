package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/features"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The widgets a user makes of a template (go-rvq/rvq#24): a template is a
// widget of a group whose options — the record a select chose (a task, a
// project), a choice — the user fills in a form, as many widgets of it as
// they make, each on a panel of theirs. Its options are a model of the app's
// (a gorm table, its struct embedding InstanceBase): its form, its fields,
// their select of a record, its validation, the presets' (TemplateBuilder.
// Model: New, Edit, Delete) — its records the user's own (UserID), of a
// panel (Panel). Each one is a widget of the panel as the others (dragged,
// resized, removed), its id "<group>/<template>~<instance>", what it shows
// the template's Load, its options in the context (OptionsOf).

// InstanceBase is what every widget made of a template keeps: its id, its
// user, its panel, its title (the user's; empty: the template's
// InstanceTitle). A template's model embeds it.
type InstanceBase struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Panel     string    `gorm:"size:120;not null;index"`
	Title     string    `gorm:"size:200"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Base is the instance itself (Instance).
func (b *InstanceBase) Base() *InstanceBase { return b }

// BeforeCreate gives it its id.
func (b *InstanceBase) BeforeCreate(*gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

// Instance is a widget made of a template: a record of its model.
type Instance interface {
	Base() *InstanceBase
}

// instanceSep separates a template's id and an instance's in the id of the
// widget made.
const instanceSep = "~"

// Template is a template of widgets: the widget it makes (its title, size,
// load, actions…), its model (the options), the title and the rule of each
// one made.
type Template struct {
	// ID is its group's and its name, "<group>/<name>".
	ID    string
	Group string
	Name  string
	// widget is what each one made is, but its id, title and rule
	widget Widget
	model  *presets.ModelBuilder
	// instanceTitle is the title of one made with no title of its user's
	instanceTitle func(ctx context.Context, obj Instance) string
	// allowedFor says the request's user may see the one made obj (the
	// records its options name still theirs)
	allowedFor func(r *http.Request, obj Instance) bool
}

// TemplateBuilder is a template: what of it is set.
type TemplateBuilder struct {
	t *Template
	g *GroupBuilder
}

// Template makes the template name of the group — its model the struct obj
// (a gorm model embedding InstanceBase) —, made by configure; a name
// registered twice is an error.
func (g *GroupBuilder) Template(name string, obj Instance, configure func(t *TemplateBuilder)) *GroupBuilder {
	if g.GetTemplate(name) != nil {
		panic(fmt.Sprintf("dashboard: the template %q of %q registered twice", name, g.g.ID))
	}
	id := g.g.ID + "/" + name
	t := &Template{ID: id, Group: g.g.ID, Name: name,
		widget: Widget{ID: id, Group: g.g.ID, Name: name, Size: SizeDefault}}
	sc := scopes(true, nil)
	t.widget.Scope = &sc
	b := g.b
	t.model = b.p.Model(obj, presets.ModelConfig().SetId("dashboard_template_"+strings.ReplaceAll(id, "/", "_"))).
		InMenu(false).URIName("dashboard-templates/" + id)
	b.ownInstances(t)
	tb := &TemplateBuilder{t: t, g: g}
	g.templates = append(g.templates, tb)
	if configure != nil {
		configure(tb)
	}
	// fail closed: who may see each one made is the app's to say
	if t.allowedFor == nil {
		panic(fmt.Sprintf("dashboard: the template %q has no AllowedFor (who may see each one made)", id))
	}
	return g
}

// GetTemplate is the template name of the group, nil none.
func (g *GroupBuilder) GetTemplate(name string) *TemplateBuilder {
	for _, t := range g.templates {
		if t.t.Name == name {
			return t
		}
	}
	return nil
}

// Templates are the templates of the group.
func (g *GroupBuilder) Templates() []*TemplateBuilder { return g.templates }

// Get is the template.
func (t *TemplateBuilder) Get() *Template { return t.t }

// ID is its id, "<group>/<name>".
func (t *TemplateBuilder) ID() string { return t.t.ID }

// Model is its model — the options of each one made —: its form (Editing:
// its fields, a select of a record by helper.ModelSelect), as any model's.
func (t *TemplateBuilder) Model() *presets.ModelBuilder { return t.t.model }

// Title is its title: the catalog's, the one made with no other. (Its
// model's labels, its fields', are the model's: Model.)
func (t *TemplateBuilder) Title(f func(ctx context.Context) string) *TemplateBuilder {
	t.t.widget.Title = f
	return t
}

func (t *TemplateBuilder) Size(v Size) *TemplateBuilder         { t.t.widget.Size = v; return t }
func (t *TemplateBuilder) Order(v int) *TemplateBuilder         { t.t.widget.Order = v; return t }
func (t *TemplateBuilder) Periodic() *TemplateBuilder           { t.t.widget.Periodic = true; return t }
func (t *TemplateBuilder) TTL(v time.Duration) *TemplateBuilder { t.t.widget.TTL = v; return t }
func (t *TemplateBuilder) Doc(v string) *TemplateBuilder        { t.t.widget.Doc = v; return t }
func (t *TemplateBuilder) Live(ds ...time.Duration) *TemplateBuilder {
	t.t.widget.Live = ds
	return t
}

// Feature, when given, must be on: its widgets are there only then.
func (t *TemplateBuilder) Feature(v *features.Feature) *TemplateBuilder {
	t.t.widget.Feature = v
	return t
}

// Allowed says whether the request's user may make and see its widgets (the
// permission of what they show).
func (t *TemplateBuilder) Allowed(f func(r *http.Request) bool) *TemplateBuilder {
	t.t.widget.Allowed = f
	return t
}

// Load is what each one made shows — its options: OptionsOf.
func (t *TemplateBuilder) Load(f func(ctx *web.EventContext, p Period) ([]Block, error)) *TemplateBuilder {
	t.t.widget.Load = f
	return t
}

// Action is what a button of its blocks does (its options: OptionsOf).
func (t *TemplateBuilder) Action(name string, f func(ctx *web.EventContext, arg string) error) *TemplateBuilder {
	if t.t.widget.Actions == nil {
		t.t.widget.Actions = map[string]func(ctx *web.EventContext, arg string) error{}
	}
	t.t.widget.Actions[name] = f
	return t
}

// Link is where the "open" of each one made goes (its options: OptionsOf).
func (t *TemplateBuilder) Link(f func(ctx *web.EventContext) string) *TemplateBuilder {
	t.t.widget.Link = f
	return t
}

// InstanceTitle is the title of one made whose user gave it none ("Mercado
// — Progresso").
func (t *TemplateBuilder) InstanceTitle(f func(ctx context.Context, obj Instance) string) *TemplateBuilder {
	t.t.instanceTitle = f
	return t
}

// AllowedFor says the request's user may see the one made obj — the records
// its options name still theirs (a task no longer shared with them): else
// it is not drawn, with no error; checked too when one is made or
// configured, before it is written. Required (a template without it
// panics: who sees each one made is the app's to say).
func (t *TemplateBuilder) AllowedFor(f func(r *http.Request, obj Instance) bool) *TemplateBuilder {
	t.t.allowedFor = f
	return t
}

type optionsKey struct{}

// OptionsOf are the options of the widget made of a template being loaded
// (its Load, its actions, its link): its record of the template's model;
// zero out of one.
func OptionsOf[T Instance](ctx *web.EventContext) (out T) {
	out, _ = ctx.R.Context().Value(optionsKey{}).(T)
	return
}

// withOptions is ctx with the options obj (OptionsOf).
func withOptions(ctx *web.EventContext, obj Instance) *web.EventContext {
	c := *ctx
	c.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), optionsKey{}, obj))
	return &c
}

// ownInstances makes the records of the model of t the user's own: read, of
// theirs only; made, theirs, of a panel of the request (a global one, taking
// t); saved and deleted, theirs only. Any user logged in makes widgets.
func (b *Builder) ownInstances(t *Template) {
	mb := t.model
	mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) error {
					var u uuid.UUID
					if state.Ctx != nil && state.Ctx.R != nil {
						u = userID(state.Ctx.R)
					}
					state.DB = state.DB.Where("user_id = ?", u)
					return nil
				})
			})
	})
	ed := mb.Editing()
	// the panel it is made on (its form's query), sent with the form
	ed.AppendHiddenFunc(func(obj any, ctx *web.EventContext) h.HTMLComponent {
		if obj.(Instance).Base().ID != uuid.Nil {
			return nil
		}
		return h.Input("").Type("hidden").Attr(web.VField(paramPanel, ctx.R.FormValue(paramPanel))...)
	})
	ed.WrapCreateFunc(func(in presets.CreateFunc) presets.CreateFunc {
		return func(obj any, ctx *web.EventContext) error {
			u := userID(ctx.R)
			pn := b.GetPanel(ctx.R.FormValue(paramPanel))
			if u == uuid.Nil || pn == nil || !pn.made || !pn.takesTemplate(t) || !t.widget.visible(ctx.R) {
				return perm.PermissionDenied
			}
			base := obj.(Instance).Base()
			base.ID, base.UserID, base.Panel = uuid.Nil, u, pn.id
			// its options: the template's rule, before it is written
			if !t.allowedFor(ctx.R, obj.(Instance)) {
				return perm.PermissionDenied
			}
			return in(obj, ctx)
		}
	})
	ed.WrapSaveFunc(func(in presets.SaveFunc) presets.SaveFunc {
		return func(obj any, id model.ID, ctx *web.EventContext) error {
			base := obj.(Instance).Base()
			if !b.instanceOf(t, ctx.R, base.ID) {
				return perm.PermissionDenied
			}
			// its owner and its panel as they were
			var was InstanceBase
			b.db.Model(mb.NewModel()).Select("user_id, panel").Where("id = ?", base.ID).Take(&was)
			base.UserID, base.Panel = was.UserID, was.Panel
			if !t.allowedFor(ctx.R, obj.(Instance)) {
				return perm.PermissionDenied
			}
			return in(obj, id, ctx)
		}
	})
	mb.Listing().WrapDeleteFunc(func(in presets.DeleteFunc) presets.DeleteFunc {
		return func(obj any, id model.ID, cascade bool, ctx *web.EventContext) error {
			if !b.instanceOf(t, ctx.R, obj.(Instance).Base().ID) {
				return perm.PermissionDenied
			}
			return in(obj, id, cascade, ctx)
		}
	})
	b.templateModels = append(b.templateModels, mb)
}

// instanceOf says the instance id of t is the request's user's.
func (b *Builder) instanceOf(t *Template, r *http.Request, id uuid.UUID) bool {
	u := userID(r)
	if u == uuid.Nil || id == uuid.Nil {
		return false
	}
	var n int64
	b.db.Model(t.model.NewModel()).Where("id = ? AND user_id = ?", id, u).Count(&n)
	return n > 0
}

// allowTemplateModels lets any user logged in reach the models of the
// templates (their records are each one's own: ownInstances).
func (b *Builder) allowTemplateModels() {
	if len(b.templateModels) == 0 || b.p.GetPermission() == nil {
		return
	}
	var ps []*perm.PolicyBuilder
	for _, mb := range b.templateModels {
		ps = append(ps, perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On("admin:"+mb.ID()+":*"))
	}
	b.p.GetPermission().CreatePolicies(ps...)
}

// takesTemplate says the panel takes the widgets made of t: a global one
// (of no record) taking its group or the template's id.
func (pn *Panel) takesTemplate(t *Template) bool {
	if pn.record != nil || slices.Contains(pn.without, t.ID) {
		return false
	}
	if slices.Contains(pn.widgetIDs, t.ID) || slices.Contains(pn.groupIDs, t.Group) {
		return true
	}
	return pn.allGroups && !slices.Contains(pn.withoutGroup, t.Group)
}

// templates are the templates whose widgets the panel takes, of the groups
// made.
func (pn *Panel) templates() (out []*Template) {
	for _, g := range pn.groups {
		if !g.made {
			continue
		}
		for _, t := range g.templates {
			if pn.takesTemplate(t.t) {
				out = append(out, t.t)
			}
		}
	}
	return
}

// forUser is the panel with the widgets the user of r made on it (of the
// templates it takes, that they may see).
func (pn *Panel) forUser(r *http.Request) *Panel {
	u := userID(r)
	ts := pn.templates()
	if u == uuid.Nil || len(ts) == 0 {
		return pn
	}
	c := *pn
	c.extra = nil
	for _, t := range ts {
		if !t.widget.visible(r) {
			continue
		}
		slice := reflect.New(reflect.SliceOf(reflect.TypeOf(t.model.NewModel())))
		if err := pn.db.Model(t.model.NewModel()).Where("user_id = ? AND panel = ?", u, pn.id).
			Order("created_at").Find(slice.Interface()).Error; err != nil {
			continue
		}
		for i := 0; i < slice.Elem().Len(); i++ {
			obj, ok := slice.Elem().Index(i).Interface().(Instance)
			if !ok {
				continue
			}
			c.extra = append(c.extra, t.instance(obj))
		}
	}
	return &c
}

// instance is the widget of the one made obj of t.
func (t *Template) instance(obj Instance) *Widget {
	base := obj.Base()
	w := t.widget
	w.ID = t.ID + instanceSep + base.ID.String()
	w.Name = t.Name + instanceSep + base.ID.String()
	w.Doc = cmpOr(t.widget.Doc, t.ID)
	w.template, w.instance = t, obj
	w.Title = func(ctx context.Context) string {
		switch {
		case base.Title != "":
			return base.Title
		case t.instanceTitle != nil:
			return t.instanceTitle(ctx, obj)
		case t.widget.Title != nil:
			return t.widget.Title(ctx)
		}
		return t.Name
	}
	allowed := t.widget.Allowed
	w.Allowed = func(r *http.Request) bool {
		if allowed != nil && !allowed(r) {
			return false
		}
		return t.allowedFor != nil && t.allowedFor(r, obj)
	}
	if load := t.widget.Load; load != nil {
		w.Load = func(ctx *web.EventContext, p Period) ([]Block, error) { return load(withOptions(ctx, obj), p) }
	}
	if len(t.widget.Actions) > 0 {
		w.Actions = map[string]func(ctx *web.EventContext, arg string) error{}
		for name, f := range t.widget.Actions {
			w.Actions[name] = func(ctx *web.EventContext, arg string) error { return f(withOptions(ctx, obj), arg) }
		}
	}
	if link := t.widget.Link; link != nil {
		w.Link = func(ctx *web.EventContext) string { return link(withOptions(ctx, obj)) }
	}
	return &w
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// tplHosts are the drawers of the forms of a template on a page: a new one
// made, one made configured.
type tplHosts struct {
	create, configure *presets.FormHostBuilder
}

// formHosts are the drawers of the forms of the templates the panel takes
// (each saved: the page again), by template.
func (pn *Panel) formHosts(ctx *web.EventContext) map[string]*tplHosts {
	out := map[string]*tplHosts{}
	for i, t := range pn.templates() {
		if !t.widget.visible(ctx.R) {
			continue
		}
		host := func(scope, event string) *presets.FormHostBuilder {
			portal := ctx.UID()
			load := web.Plaid().URL(t.model.Info().ListingHref()).EventFunc(event).
				Query(presets.ParamTargetPortal, portal).
				Query(presets.ParamOverlay, actions.RightDrawer.String()).
				Query(paramPanel, pn.id)
			if event == actions.Edit {
				load = load.Query(presets.ParamID, web.Var("vars."+scope+".id"))
			}
			return presets.FormHost(scope, portal, load).Var("id", "null").
				OnSave("window.location.reload()").InVars(true)
		}
		n := fmt.Sprintf("$dashTpl%d", i)
		out[t.ID] = &tplHosts{create: host(n+"New", actions.New), configure: host(n+"Edit", actions.Edit)}
	}
	return out
}

// all are the hosts' drawers.
func hostsOf(m map[string]*tplHosts) (out []*presets.FormHostBuilder) {
	for _, h := range m {
		out = append(out, h.create, h.configure)
	}
	slices.SortFunc(out, func(a, b *presets.FormHostBuilder) int { return strings.Compare(a.Ref(), b.Ref()) })
	return
}

// deleteInstance deletes the widget made id of the user of r.
func (pn *Panel) deleteInstance(r *http.Request, id string) bool {
	w := pn.widget(id)
	if w == nil || w.template == nil || w.instance == nil {
		return false
	}
	base := w.instance.Base()
	if base.UserID != userID(r) {
		return false
	}
	return pn.db.Where("id = ? AND user_id = ?", base.ID, base.UserID).Delete(w.template.model.NewModel()).Error == nil
}

// RecordBody is the panel of the record id (Record) drawn in another page —
// its events at the page of the record, the record read there again: the
// record of a list (a task) shown with its dashboard.
func (pn *Panel) RecordBody(ctx *web.EventContext, id string, parents ...model.ID) h.HTMLComponent {
	if pn.record == nil || id == "" {
		return nil
	}
	c := pn.atRecord(id, parents...)
	c.recordID = id
	return c.Body(ctx)
}

// templateID is the id of the template the widget w was made of ("" none).
func templateID(w *Widget) string {
	if w.template == nil {
		return ""
	}
	return w.template.ID
}
