package dashboard

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type scTeam struct {
	ID     uint
	Name   string
	Closed bool
}

func (t *scTeam) String() string { return t.Name }

type scProject struct {
	ID     uint
	TeamID uint
	Name   string
	Secret bool
}

func (p *scProject) String() string { return p.Name }

// scList are the options of a template of the tasks of a project: of the
// scope, its team and its project; of the project, a label.
type scList struct {
	InstanceBase
	TeamID    uint
	ProjectID uint
	Filter    string
	Label     string
	// Mode is not in the form
	Mode string
}

// scApp is an admin of teams and their projects: two teams, the first of two
// projects (and a secret one), the other of one; the panel of a project born
// with two widgets of the template, the one of a team and the home taking
// it.
type scApp struct {
	t    *testing.T
	p    *presets.Builder
	d    *Builder
	db   *gorm.DB
	proj *Panel
	tpl  *presets.ModelBuilder
	// parents are how many the widget own/parents was told of
	parents int
}

func newScApp(t *testing.T) *scApp {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&scTeam{}, &scProject{}, &scList{}); err != nil {
		t.Fatal(err)
	}
	db.Create([]scTeam{{1, "Blue", false}, {2, "Red", false}})
	db.Create([]scProject{{10, 1, "Site", false}, {11, 1, "App", false}, {12, 1, "Hidden", true}, {20, 2, "Shop", false}})
	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.DataOperator(gorm2op.DataOperator(db))
	p.Permission(perm.New().AllowAll().SubjectsFunc(func(*http.Request) []string { return []string{"user"} }))
	helper.EnsureMessages(p.I18n())
	teams := p.Model(&scTeam{}).URIName("teams")
	teams.Detailing("Name")
	teams.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
			cb.Pre(func(state *gorm2op.CallbackState) error {
				state.DB = state.DB.Where("closed = ?", false)
				return nil
			})
		})
	})
	projects := presets.NewModelBuilder(p, &scProject{}, presets.ModelConfig().SetId("projects")).URIName("projects")
	teams.AddChild(projects)
	projects.Detailing("Name")
	projects.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
			cb.Pre(func(state *gorm2op.CallbackState) error {
				state.DB = state.DB.Where("secret = ?", false)
				if ids := presets.ParentsModelID(state.Ctx.R); len(ids) > 0 {
					state.DB = state.DB.Where("team_id = ?", ids[0].String())
				}
				return nil
			})
		})
	})

	d := New(p, db)
	if err := d.Install(); err != nil {
		t.Fatal(err)
	}
	g := d.Group("tasks").Title(titled("Tasks"))
	g.Template("list", &scList{}, func(tb *TemplateBuilder) {
		tb.Title(titled("List")).Scope("TeamID", teams).Scope("ProjectID", projects).ScopeDependents("Label").
			AllowedFor(func(r *http.Request, obj Instance) bool { return obj.(*scList).Filter != "refused" }).
			Load(func(ctx *web.EventContext, _ Period) ([]Block, error) {
				o := OptionsOf[*scList](ctx)
				if o.Label == "gone" {
					return nil, NeedsConfiguring("The label is gone.")
				}
				return []Block{&Note{Text: fmt.Sprintf("team %d project %d %s %s", o.TeamID, o.ProjectID, o.Filter, o.Mode)}}, nil
			})
		tb.Model().Editing("Filter", "Label", "Title")
	})
	app := &scApp{}
	d.Group("own").Title(titled("Own")).Records(projects).Widget("parents", func(w *WidgetBuilder) {
		w.Title(titled("Parents")).Records(projects).Load(func(ctx *web.EventContext, _ Period) ([]Block, error) {
			app.parents = len(ScopeOf(ctx).Parents)
			return nil, nil
		})
	})
	tb := g.GetTemplate("list")
	d.Panel(PanelHome).AllGroups().Home()
	d.Panel("team").Instance(tb, "week", &scList{Filter: "week"}).Record(teams, "/painel")
	proj := d.Panel("proj").Title(titled("Follow")).
		Instance(tb, "overdue", &scList{Filter: "overdue", Mode: "list"}, func(i *InstanceBuilder) { i.Title(titled("Overdue")).Size(Half) }).
		Instance(tb, "later", &scList{Filter: "later", Mode: "calendar"}, func(i *InstanceBuilder) { i.Title(titled("Later")).Size(Full) }).
		Group(d.GetGroup("own")).Record(projects, "/painel")
	p.Build()
	app.t, app.p, app.d, app.db, app.proj, app.tpl = t, p, d, db, proj, tb.Model()
	return app
}

func (a *scApp) do(u uuid.UUID, r *http.Request) string {
	w := httptest.NewRecorder()
	a.p.ServeHTTP(w, r.WithContext(context.WithValue(web.WithSkipFormSign(r.Context()), login.UserKey, &tplUser{id: u})))
	return w.Body.String()
}

func (a *scApp) get(u uuid.UUID, path string) string {
	// the page's template is JSON in its script
	return strings.ReplaceAll(html.UnescapeString(a.do(u, httptest.NewRequest("GET", path, nil))), `\"`, `"`)
}

// load is what the widget id of the panel at path shows.
func (a *scApp) load(u uuid.UUID, path, panel, id string) string {
	return a.event(u, path, EventLoad, url.Values{"panel": {panel}, "widget": {id}, "refresh": {"1"}}, nil)
}

func (a *scApp) event(u uuid.UUID, path, event string, q url.Values, fields map[string]string) string {
	mb := multipartestutils.NewMultipartBuilder().PageURL(path).EventFunc(event)
	for k, v := range q {
		mb.Query(k, v[0])
	}
	for k, v := range fields {
		mb.AddField(k, v)
	}
	return a.do(u, mb.BuildEventFuncRequest())
}

// form is an event of the form of the template, of the panel of the record
// chain.
func (a *scApp) form(u uuid.UUID, event, panel, chain string, q url.Values, fields map[string]string) string {
	if q == nil {
		q = url.Values{}
	}
	q.Set(paramPanel, panel)
	q.Set(presets.ParamOverlay, actions.RightDrawer.String())
	if chain != "" {
		q.Set(paramPanelRecord, chain)
	}
	return a.event(u, a.tpl.Info().ListingHref(), event, q, fields)
}

func (a *scApp) rows() (out []scList) {
	a.db.Order("created_at").Find(&out)
	return
}

func has(t *testing.T, name, body string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(body, s) {
			t.Errorf("%s: no %q in %.1500s", name, s, body)
		}
	}
}

func hasNot(t *testing.T, name, body string, not ...string) {
	t.Helper()
	for _, s := range not {
		if strings.Contains(body, s) {
			t.Errorf("%s: has %q", name, s)
		}
	}
}

// The panel of a project born with its widgets (Instance): for everyone, of
// the project of its page; each user configures theirs, of that project
// alone, and restores it; removed, added back.
func TestRegisteredInstances(t *testing.T) {
	a := newScApp(t)
	ana, bob := uuid.New(), uuid.New()
	const site, app = "/admin/teams/1/projects/10/painel", "/admin/teams/1/projects/11/painel"
	const overdue, later = "tasks/list~overdue", "tasks/list~later"
	body := a.get(ana, site)
	has(t, "the panel", body, overdue, later, "Overdue", "Later", "data-dashboard-configure='"+overdue+"'")
	hasNot(t, "as registered", body, "data-dashboard-restore", "data-dashboard-delete='"+overdue)
	if strings.Index(body, overdue) > strings.Index(body, later) {
		t.Error("not in the order given")
	}
	has(t, "of the project", a.load(ana, site, "proj", overdue), "team 1 project 10 overdue list")
	has(t, "of another", a.load(ana, app, "proj", later), "team 1 project 11 later calendar")

	// a project under another team: not found
	has(t, "another team's", a.load(ana, "/admin/teams/2/projects/10/painel", "proj", overdue), "404")

	// its form: a new one of the program's options, titled by its name; the
	// team and the project shown, not asked
	form := a.form(ana, actions.New, "proj", "1/10", url.Values{paramRegistered: {"overdue"}}, nil)
	has(t, "its form", form, "Configure: Overdue", "Blue", "Site", "data-dashboard-scope-fixed", "overdue")
	hasNot(t, "its form", form, "data-dashboard-scope='")

	// configured: of ana, of this project; what the form does not show kept
	// (Mode); a forged project ignored
	a.form(ana, actions.Create, "proj", "1/10", url.Values{paramRegistered: {"overdue"}},
		map[string]string{"Filter": "mine", "ProjectID": "20", "TeamID": "2"})
	rows := a.rows()
	if len(rows) != 1 || rows[0].Registered != "overdue" || rows[0].PanelRecord != "10" || rows[0].ProjectID != 10 || rows[0].TeamID != 1 ||
		rows[0].Mode != "list" || rows[0].UserID != ana {
		t.Fatalf("configured: %+v", rows)
	}
	has(t, "configured", a.load(ana, site, "proj", overdue), "team 1 project 10 mine list")
	has(t, "another project", a.load(ana, app, "proj", overdue), "team 1 project 11 overdue")
	has(t, "another user", a.load(bob, site, "proj", overdue), "project 10 overdue")
	body = a.get(ana, site)
	has(t, "its menu", body, "data-dashboard-restore='"+overdue+"'", "Overdue")
	if n := strings.Count(body, "data-dashboard-widget='"+overdue+"'"); n != 1 {
		t.Errorf("drawn %d times", n)
	}

	// made twice (two tabs): the last one alone
	a.form(ana, actions.Create, "proj", "1/10", url.Values{paramRegistered: {"overdue"}}, map[string]string{"Filter": "again"})
	if rows = a.rows(); len(rows) != 1 || rows[0].Filter != "again" {
		t.Fatalf("twice: %+v", rows)
	}
	// edited, by the page of the project alone
	id := url.Values{presets.ParamID: {rows[0].ID.String()}}
	a.form(ana, actions.Update, "proj", "1/11", url.Values{presets.ParamID: id[presets.ParamID]}, map[string]string{"Filter": "wrong page"})
	a.form(bob, actions.Update, "proj", "1/10", url.Values{presets.ParamID: id[presets.ParamID]}, map[string]string{"Filter": "bob's"})
	if rows = a.rows(); rows[0].Filter != "again" {
		t.Errorf("edited from elsewhere: %+v", rows)
	}
	a.form(ana, actions.Update, "proj", "1/10", url.Values{presets.ParamID: id[presets.ParamID]}, map[string]string{"Filter": "edited"})
	if rows = a.rows(); rows[0].Filter != "edited" || rows[0].Registered != "overdue" || rows[0].PanelRecord != "10" {
		t.Errorf("edited: %+v", rows)
	}
	// loaded before, cached: the new options at once
	has(t, "not of the cache", a.event(ana, site, EventLoad, url.Values{"panel": {"proj"}, "widget": {overdue}}, nil), "edited")

	// restored: hers alone; deleted, never
	pref := func(u uuid.UUID, op, arg string) {
		a.event(u, site, EventPref, url.Values{"panel": {"proj"}, "op": {op}, "arg": {arg}}, nil)
	}
	pref(ana, "instance-delete", overdue)
	pref(bob, "instance-restore", overdue)
	if len(a.rows()) != 1 {
		t.Error("deleted, or restored by another")
	}
	pref(ana, "instance-restore", overdue)
	if len(a.rows()) != 0 {
		t.Error("not restored")
	}
	has(t, "restored", a.load(ana, site, "proj", overdue), "overdue list")

	// removed and added back
	pref(ana, "remove", later)
	hasNot(t, "removed", a.get(ana, site), "data-dashboard-widget='"+later+"'")
	has(t, "removed, offered", a.get(ana, site+"?customize=1"), "data-dashboard-removed='"+later+"'")
	pref(ana, "add", later)
	has(t, "added back", a.get(ana, site), "data-dashboard-widget='"+later+"'")
	// its own page
	has(t, "its page", a.get(ana, site+"/widget?id="+url.QueryEscape(later)), "data-dashboard-widget-page='"+later+"'", "href='"+site+"'")

	// a name not of the panel, a record not hers, no record: refused
	a.form(ana, actions.Create, "proj", "1/10", url.Values{paramRegistered: {"nope"}}, map[string]string{"Filter": "x"})
	a.form(ana, actions.Create, "proj", "1/12", url.Values{paramRegistered: {"later"}}, map[string]string{"Filter": "x"})
	a.form(ana, actions.Create, "proj", "2/10", url.Values{paramRegistered: {"later"}}, map[string]string{"Filter": "x"})
	a.form(ana, actions.Create, "proj", "", url.Values{paramRegistered: {"later"}}, map[string]string{"Filter": "x"})
	a.form(ana, actions.Create, "proj", "1/10", nil, map[string]string{"Filter": "refused"})
	if rows = a.rows(); len(rows) != 0 {
		t.Errorf("written: %+v", rows)
	}
}

// The parents of the record of a panel come from an address: one the user may
// not read, no widget of it, no form, nothing written; a title is never a
// template of the page.
func TestScopeParentsRead(t *testing.T) {
	a := newScApp(t)
	ana := uuid.New()
	const site, overdue = "/admin/teams/1/projects/10/painel", "tasks/list~overdue"
	reg := url.Values{paramRegistered: {"overdue"}}

	a.db.Model(&scTeam{}).Where("id = 1").Update("name", "{{ 6*7 }}")
	form := a.form(ana, actions.New, "proj", "1/10", reg, nil)
	has(t, "a title of braces", form, `\u003cspan v-pre\u003e{{ 6*7 }}`)

	a.load(ana, site, "proj", "own/parents")
	if a.parents != 1 {
		t.Errorf("the parents of the record: %d", a.parents)
	}
	a.parents = -1
	a.db.Model(&scTeam{}).Where("id = 1").Update("closed", true)
	hasNot(t, "a team not theirs", a.get(ana, site), "data-dashboard-widget='"+overdue)
	// (the page is the project's: not refused, its parents not said)
	has(t, "a team not theirs", a.get(ana, site), "data-dashboard='proj'")
	a.load(ana, site, "proj", "own/parents")
	if a.parents != 0 {
		t.Errorf("the parents said to a widget: %d", a.parents)
	}
	hasNot(t, "a team not theirs, loaded", a.load(ana, site, "proj", overdue), "team 1")
	hasNot(t, "a team not theirs, its form", a.form(ana, actions.New, "proj", "1/10", reg, nil), "6*7", "Site")
	a.form(ana, actions.Create, "proj", "1/10", reg, map[string]string{"Filter": "x"})
	if rows := a.rows(); len(rows) != 0 {
		t.Errorf("written: %+v", rows)
	}
}

// The ones a user makes on the panel of a record: of that record; their
// place in the layout kept when the panel of another is arranged.
func TestOwnInstancesOfARecord(t *testing.T) {
	a := newScApp(t)
	ana := uuid.New()
	const site, app = "/admin/teams/1/projects/10/painel", "/admin/teams/1/projects/11/painel"
	a.form(ana, actions.Create, "proj", "1/10", nil, map[string]string{"Filter": "own"})
	rows := a.rows()
	if len(rows) != 1 || rows[0].PanelRecord != "10" || rows[0].ProjectID != 10 || rows[0].Registered != "" {
		t.Fatalf("made: %+v", rows)
	}
	id := "tasks/list~" + rows[0].ID.String()
	body := a.get(ana, site)
	has(t, "its project", body, "data-dashboard-widget='"+id+"'", "data-dashboard-delete='"+id+"'")
	hasNot(t, "another project", a.get(ana, app), id)
	has(t, "loaded", a.load(ana, site, "proj", id), "project 10 own")

	pref := func(path, op, arg string) {
		a.event(ana, path, EventPref, url.Values{"panel": {"proj"}, "op": {op}, "arg": {arg}}, nil)
	}
	pref(site, "up", id)
	pref(app, "down", "tasks/list~overdue") // the page of another project
	layout := func() (ws []string) {
		for _, s := range a.proj.LoadPrefs(ana).Sections {
			if !slices.Contains(s.Widgets, "own/parents") {
				ws = append(ws, s.Widgets...)
			}
		}
		return
	}
	ws := layout()
	if !slices.Equal(ws, []string{"tasks/list~later", "tasks/list~overdue", id}) {
		t.Errorf("the layout: %v", ws)
	}
	pref(site, "instance-delete", id)
	if len(a.rows()) != 0 || slices.Contains(layout(), id) {
		t.Error("not deleted, or its place kept")
	}
}

// On the panel of a team, the project asked; on a global one, both: the
// project of the team chosen, one alone already chosen; what changes with
// the team cleared; a project of another team, or not theirs, refused; the
// access lost, not drawn, back when it is.
func TestScopeAsked(t *testing.T) {
	a := newScApp(t)
	ana := uuid.New()

	form := a.form(ana, actions.New, PanelHome, "", nil, nil)
	has(t, "global", form, "data-dashboard-scope='TeamID'", "data-dashboard-scope-wait='ProjectID'", "First choose")
	form = a.form(ana, actions.New, "team", "1", nil, nil)
	has(t, "of a team", form, "data-dashboard-scope-fixed='TeamID'", "data-dashboard-scope='ProjectID'")
	// the team of one project: chosen
	form = a.form(ana, actions.New, "team", "2", nil, nil)
	has(t, "one project", form, "Shop")

	// the team chosen: the form again, its values kept, what is of the team
	// before cleared
	form = a.form(ana, eventTemplateScope, PanelHome, "", url.Values{paramScopeField: {"TeamID"}},
		map[string]string{"TeamID": "1", "ProjectID": "20", "Filter": "kept", "Label": "dropped"})
	has(t, "the team chosen", form, "data-dashboard-scope='ProjectID'", "kept", "teams/1/projects")
	hasNot(t, "the team chosen", form, "dropped", "Shop")
	form = a.form(ana, eventTemplateScope, PanelHome, "", url.Values{paramScopeField: {"TeamID"}}, map[string]string{"TeamID": "2"})
	has(t, "a team of one project", form, "Shop")

	for name, f := range map[string]map[string]string{
		"of another team": {"TeamID": "1", "ProjectID": "20"},
		"not theirs":      {"TeamID": "1", "ProjectID": "12"},
		"no project":      {"TeamID": "1", "ProjectID": ""},
		"no team":         {"ProjectID": "10"},
		"none":            {},
	} {
		a.form(ana, actions.Create, PanelHome, "", nil, f)
		if rows := a.rows(); len(rows) != 0 {
			t.Fatalf("%s: written %+v", name, rows)
		}
	}
	a.form(ana, actions.Create, PanelHome, "", nil, map[string]string{"TeamID": "1", "ProjectID": "10", "Filter": "a"})
	a.form(ana, actions.Create, PanelHome, "", nil, map[string]string{"TeamID": "2", "ProjectID": "20", "Filter": "b"})
	a.form(ana, actions.Create, "team", "1", nil, map[string]string{"TeamID": "2", "ProjectID": "11", "Filter": "c"})
	rows := a.rows()
	if len(rows) != 3 || rows[2].TeamID != 1 || rows[2].ProjectID != 11 || rows[2].PanelRecord != "1" {
		t.Fatalf("made: %+v", rows)
	}
	ids := []string{"tasks/list~" + rows[0].ID.String(), "tasks/list~" + rows[1].ID.String()}
	has(t, "two projects on one panel", a.load(ana, "/admin", PanelHome, ids[0])+a.load(ana, "/admin", PanelHome, ids[1]),
		"team 1 project 10 a", "team 2 project 20 b")
	// edited to a project of another team: refused, as it was
	a.form(ana, actions.Update, PanelHome, "", url.Values{presets.ParamID: {rows[0].ID.String()}}, map[string]string{"ProjectID": "20"})
	if got := a.rows(); got[0].ProjectID != 10 {
		t.Errorf("edited: %+v", got[0])
	}

	a.db.Model(&scProject{}).Where("id = 10").Update("secret", true)
	body := a.get(ana, "/admin")
	hasNot(t, "access lost", body, ids[0])
	has(t, "access lost", body, ids[1])
	hasNot(t, "access lost, loaded", a.load(ana, "/admin", PanelHome, ids[0]), "project 10")
	a.db.Model(&scProject{}).Where("id = 10").Update("secret", false)
	has(t, "access back", a.get(ana, "/admin"), ids[0])

	// of the program's on the panel of a team: there to be configured
	const week = "tasks/list~week"
	has(t, "not configured", a.get(ana, "/admin/teams/1/painel"), "data-dashboard-configure='"+week+"'")
	has(t, "not configured", a.load(ana, "/admin/teams/1/painel", "team", week), "data-dashboard-needs-configuring", "not configured yet")
	// options no longer good: said
	a.db.Model(&scList{}).Where("id = ?", rows[1].ID).Update("label", "gone")
	has(t, "needs configuring", a.load(ana, "/admin", PanelHome, ids[1]), "The label is gone.", "choose Configure")
}

// What is wrong with a scope or an instance, when registered or once built.
func TestInstanceErrors(t *testing.T) {
	p := presets.New(i18n.New())
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	p.DataOperator(gorm2op.DataOperator(db))
	teams := p.Model(&scTeam{})
	projects := presets.NewModelBuilder(p, &scProject{})
	teams.AddChild(projects)
	allowed := func(*http.Request, Instance) bool { return true }
	d := New(p, db)
	g := d.Group("g")
	g.Template("note", &tplNote{}, func(tb *TemplateBuilder) { tb.AllowedFor(allowed) })
	g.Template("list", &scList{}, func(tb *TemplateBuilder) { tb.AllowedFor(allowed).Scope("TeamID", teams) })
	note, list := g.GetTemplate("note"), g.GetTemplate("list")
	home := d.Panel(PanelHome)
	home.Instance(note, "one", &tplNote{})
	for name, f := range map[string]func(){
		"twice":        func() { home.Instance(note, "one", &tplNote{}) },
		"a bad name":   func() { home.Instance(note, "a/b", &tplNote{}) },
		"a uuid":       func() { home.Instance(note, uuid.NewString(), &tplNote{}) },
		"of another":   func() { home.Instance(note, "two", &scList{}) },
		"no field":     func() { list.Scope("Nope", teams) },
		"no key field": func() { list.Scope("InstanceBase", teams) },
	} {
		if !panics(f) {
			t.Errorf("%s: no panic", name)
		}
	}
	if panics(d.check) {
		t.Error("all right: a panic")
	}
	// a template of no record on the panel of one
	team := d.Panel("team").Instance(note, "one", &tplNote{})
	team.record = teams
	if !panics(d.check) {
		t.Error("an instance not of the scope of its panel: no panic")
	}
	team.instances = nil
	g.Template("bad", &scList{}, func(tb *TemplateBuilder) { tb.AllowedFor(allowed).Scope("ProjectID", projects) })
	if !panics(d.check) {
		t.Error("a project with no team in the scope: no panic")
	}
}
