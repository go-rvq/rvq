package dashcal

import (
	"context"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/admin/role"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/dbtest"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/google/uuid"
	"golang.org/x/text/language"
	"gorm.io/gorm"
)

type dcTeam struct {
	ID     uint
	Name   string
	Closed bool
}

func (t *dcTeam) String() string { return t.Name }

type dcTask struct {
	ID     uint
	TeamID uint
	Title  string
	DueAt  time.Time
	DoneAt *time.Time
	Status string
}

func (t *dcTask) String() string { return t.Title }

type dcMeeting struct {
	ID    uint
	Title string
	At    time.Time
}

func (m *dcMeeting) String() string { return m.Title }

type dcUser struct {
	login.UserPass
	id uuid.UUID
}

func (u *dcUser) GetID() uuid.UUID              { return u.id }
func (u *dcUser) GetName() string               { return "Test" }
func (u *dcUser) String() string                { return u.GetName() }
func (u *dcUser) SetName(string)                {}
func (u *dcUser) SetEmail(string)               {}
func (u *dcUser) SetRegistrationDate(time.Time) {}
func (u *dcUser) GetStatus() string             { return "active" }
func (u *dcUser) GetRoles() role.Roles          { return nil }
func (u *dcUser) SetRoles(role.Roles)           {}
func (u *dcUser) SetID(v uuid.UUID)             { u.id = v }
func (u *dcUser) Anonymous() bool               { return false }
func (u *dcUser) GetAccountName() string        { return "test" }

var _ user.User = (*dcUser)(nil)

type app struct {
	t        *testing.T
	p        *presets.Builder
	db       *gorm.DB
	tpl      *dashboard.TemplateBuilder
	chart    *dashboard.TemplateBuilder
	denied   map[string]bool
	noTab    bool
	steps    func(ctx *web.EventContext) []NamedStep
	stepName func(ctx context.Context, s Step, from time.Time) string
}

func at(s string) time.Time {
	d, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return d
}

// newApp is an admin of teams, their tasks and meetings, those two with a
// calendar; the panel of a team born with a calendar of its open tasks and of
// the meetings, the home taking the template.
func newApp(t *testing.T) *app {
	t.Helper()
	a := &app{t: t, db: dbtest.Open(t), denied: map[string]bool{}}
	if err := a.db.AutoMigrate(&dcTeam{}, &dcTask{}, &dcMeeting{}, &Widget{}, &Chart{}, &dashboard.Pref{}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []any{&dcTeam{}, &dcTask{}, &dcMeeting{}, &Widget{}, &Chart{}, &dashboard.Pref{}} {
		a.db.Where("1 = 1").Delete(m)
	}
	done := at("2027-01-20 10:00")
	a.db.Create([]dcTeam{{1, "Blue", false}, {2, "Red", false}, {3, "Old", true}})
	a.db.Create([]dcTask{
		{1, 1, "Rent", at("2027-01-12 09:00"), nil, "open"},
		{2, 1, "Water", at("2027-01-13 09:00"), &done, "done"},
		{3, 2, "Light", at("2027-01-12 10:00"), nil, "open"},
		{4, 1, "Late", at("2027-01-02 10:00"), nil, "open"},
	})
	a.db.Create([]dcMeeting{{1, "Board", at("2027-01-12 08:00")}})

	p := presets.New(i18n.New().SupportLanguages(language.English, language.BrazilianPortuguese)).URIPrefix("/admin")
	a.p = p
	p.DataOperator(gorm2op.DataOperator(a.db))
	p.NowFunc(func() time.Time { return at("2027-01-12 15:00") }).TimeLocationFunc(func(*http.Request) *time.Location { return time.UTC })
	p.Permission(perm.New().Policies(
		perm.PolicyFor("user").WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
		perm.PolicyFor("nomeetings").WhoAre(perm.Denied).ToDo(perm.Anything).On("*:meetings", "*:meetings:*"),
		perm.PolicyFor("noteams").WhoAre(perm.Denied).ToDo(perm.Anything).On("*:teams", "*:teams:*"),
	).SubjectsFunc(func(*http.Request) []string {
		s := []string{"user"}
		for k, v := range a.denied {
			if v {
				s = append(s, k)
			}
		}
		return s
	}))
	helper.EnsureMessages(p.I18n())
	teams := p.Model(&dcTeam{}, presets.ModelConfig().SetId("teams")).URIName("teams").SetLabel("Team").SetPluralLabel("Teams")
	teams.Detailing("Name")
	teams.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
			cb.Pre(func(state *gorm2op.CallbackState) error { state.DB = state.DB.Where("closed = ?", false); return nil })
		})
	})
	tasks := presets.NewModelBuilder(p, &dcTask{}, presets.ModelConfig().SetId("tasks")).URIName("tasks")
	tasks.SetLabel("Task").SetPluralLabel("Tasks")
	teams.AddChild(tasks)
	tasks.Detailing("Title")
	tasks.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
			cb.Pre(func(state *gorm2op.CallbackState) error {
				if ids := presets.ParentsModelID(state.Ctx.R); len(ids) > 0 {
					state.DB = state.DB.Where("team_id = ?", ids[0].String())
				}
				return nil
			})
		})
	})
	tasks.Listing("Title", "Status").FilterDataFunc(func(ctx *web.EventContext) vuetifyx.FilterData {
		return vuetifyx.FilterData{{Key: "status", Label: "Status", ItemType: vuetifyx.ItemTypeSelect, SQLCondition: "status {op} ?",
			Options: []*vuetifyx.SelectItem{{Text: "Open", Value: "open"}, {Text: "Done", Value: "done"}}}}
	}).FilterTabsFunc(func(ctx *web.EventContext) []*presets.FilterTab {
		if a.noTab {
			return nil
		}
		return []*presets.FilterTab{{ID: "done", Label: "Done ones", Query: url.Values{"status": {"done"}}}}
	})
	tasks.Use(measured(calendar.New().Dates("DueAt", "DoneAt")))
	meetings := p.Model(&dcMeeting{}, presets.ModelConfig().SetId("meetings")).URIName("meetings").SetLabel("Meeting").SetPluralLabel("Meetings")
	meetings.Detailing("Title")

	d := dashboard.New(p, a.db)
	d.Now = p.Now
	if err := d.Install(); err != nil {
		t.Fatal(err)
	}
	g := d.Group("general").Global().Records(teams).Title(func(context.Context) string { return "General" })
	a.tpl, a.chart = Install(g), InstallChart(g, func(t *ChartBuilder) {
		t.Steps(func(ctx *web.EventContext) []NamedStep {
			if a.steps == nil {
				return nil
			}
			return a.steps(ctx)
		})
		t.StepName(func(ctx context.Context, s Step, from time.Time) string {
			if a.stepName == nil {
				return ""
			}
			return a.stepName(ctx, s, from)
		})
	})
	// (installed after: found all the same)
	meetings.Use(calendar.New().Date("At"))
	d.Panel(dashboard.PanelHome).AllGroups().Home()
	team := d.Panel("team").Group(g)
	team.Instance(a.tpl, "week", &Widget{Level: string(calendar.Day), Connections: Connections{
		{ID: "tasks", Listing: "teams.tasks", Name: "To do", Color: "primary", Filter: "f_status=open"},
		{Listing: "meetings", Label: func(context.Context) string { return "Talks" }},
	}}).Instance(a.tpl, "gone", &Widget{Connections: Connections{{Listing: "nothing", Name: "Nothing"}, {ID: "tasks", Listing: "teams.tasks", Filter: "f_old=1"}}}).
		Instance(a.chart, "months", chartOfTeam(), func(i *dashboard.InstanceBuilder) { i.Order(-1) }).
		Record(teams, "/painel")
	// the page of the group of a team
	teams.Detailing().PagesRegistrator().New(presets.HttpPage("/area")).
		RecordLayout(func(ctx *web.EventContext, _ model.ID, _ []model.ID, _ func() (any, error)) (r web.PageResponse, err error) {
			r.Body = team.GroupPage(ctx, "general")
			return
		}).Build()
	p.Build()
	return a
}

func request() *http.Request { return httptest.NewRequest("GET", "/", nil) }

func (a *app) do(u uuid.UUID, r *http.Request) string {
	w := httptest.NewRecorder()
	a.p.ServeHTTP(w, r.WithContext(context.WithValue(web.WithSkipFormSign(r.Context()), login.UserKey, &dcUser{id: u})))
	s := w.Body.String()
	for k, v := range map[string]string{`\u003c`: "<", `\u003e`: ">", `\u0026`: "&", `\"`: `"`, `\n`: "\n", `\t`: ""} {
		s = strings.ReplaceAll(s, k, v)
	}
	return html.UnescapeString(s)
}

func (a *app) event(u uuid.UUID, path, event string, q url.Values, fields url.Values) string {
	mb := multipartestutils.NewMultipartBuilder().PageURL(path).EventFunc(event)
	for k, v := range q {
		mb.Query(k, v[0])
	}
	for k, v := range fields {
		mb.AddField(k, v[0])
	}
	return a.do(u, mb.BuildEventFuncRequest())
}

func (a *app) load(u uuid.UUID, path, panel, id string) string {
	return a.event(u, path, dashboard.EventLoad, url.Values{"panel": {panel}, "widget": {id}, "refresh": {"1"}}, nil)
}

func (a *app) form(u uuid.UUID, event, panel, chain string, q, fields url.Values) string {
	if q == nil {
		q = url.Values{}
	}
	q.Set("panel", panel)
	q.Set(presets.ParamOverlay, actions.RightDrawer.String())
	if chain != "" {
		q.Set("panel_record", chain)
	}
	return a.event(u, a.tpl.Model().Info().ListingHref(), event, q, fields)
}

func (a *app) rows() (out []Widget) {
	if err := a.db.Order("created_at").Find(&out).Error; err != nil {
		a.t.Fatal(err)
	}
	return
}

func records(s string) (out []string) {
	for _, m := range regexp.MustCompile(`data-calendar-of='([^']*)'[^>]*data-calendar-record='([^']*)'|data-calendar-record='([^']*)'[^>]*data-calendar-of='([^']*)'`).FindAllStringSubmatch(s, -1) {
		out = append(out, m[1]+m[4]+":"+m[2]+m[3])
	}
	slices.Sort(out)
	// (a month has the list of its day too)
	return slices.Compact(out)
}

func has(t *testing.T, name, body string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("%s: no %q in %.2500s", name, w, body)
		}
	}
}

func hasNot(t *testing.T, name, body string, not ...string) {
	t.Helper()
	for _, w := range not {
		if strings.Contains(body, w) {
			t.Errorf("%s: has %q", name, w)
		}
	}
}

func equal(t *testing.T, name string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: %v, not %v", name, got, want)
	}
}

const week = "general/calendar~week"

// calEvent asks for the calendar of a widget again, as its buttons do.
func (a *app) calEvent(u uuid.UUID, ref url.Values, level, day string) string {
	return a.event(u, a.tpl.Model().Info().ListingHref(), calendar.Event, url.Values{
		"cal_id": {"w1"}, "cal_source": {source}, "cal_args": {ref.Encode()}, "cal_level": {level}, "cal_date": {day}}, nil)
}

// The calendar a panel of a team is born with: the tasks of that team, by the
// filter of their listing, and the meetings; its events read it again.
func TestOfThePanel(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	p := a.load(ana, "/admin/teams/1/painel", "team", week)
	equal(t, "its records", records(p), "meetings:1", "tasks:1")
	has(t, "it", p, "To do", "Talks", "data-calendar-level='day'")
	// what it is made of stays on the server
	hasNot(t, "in the browser", p, "f_status", "status=open")
	equal(t, "another team", records(a.load(ana, "/admin/teams/2/painel", "team", week)), "meetings:1", "tasks:3")

	ref := url.Values{"panel": {"team"}, "panel_record": {"1"}, "widget": {week}}
	equal(t, "its event", records(a.calEvent(ana, ref, "day", "2027-01-02")), "tasks:4")
	equal(t, "its list", records(a.calEvent(ana, ref, "list", "")), "meetings:1", "tasks:1", "tasks:4")
	for name, bad := range map[string]url.Values{
		"a team not the user's": {"panel": {"team"}, "panel_record": {"3"}, "widget": {week}},
		"no record":             {"panel": {"team"}, "widget": {week}},
		"no panel":              {"panel": {"other"}, "widget": {week}},
		"another widget":        {"panel": {"team"}, "panel_record": {"1"}, "widget": {"general/calendar~other"}},
		"none":                  {},
	} {
		p := a.calEvent(ana, bad, "day", "2027-01-12")
		has(t, name, p, "data-calendar-error")
		equal(t, name, records(p))
	}

	// who may not list a listing does not see it; of none of them, no widget
	a.denied["nomeetings"] = true
	p = a.load(ana, "/admin/teams/1/painel", "team", week)
	equal(t, "no meetings", records(p), "tasks:1")
	hasNot(t, "no meetings", p, "Talks", "data-calendar-layers")
}

// A connection no longer good is said, and never shown without what it lost.
func TestNoLongerGood(t *testing.T) {
	a := newApp(t)
	p := a.load(uuid.New(), "/admin/teams/1/painel", "team", "general/calendar~gone")
	has(t, "gone", p, "data-calendar-problem='nothing'", "Nothing: This listing is no longer available.",
		"data-calendar-problem='tasks'", "no longer has one of the chosen filters")
	equal(t, "gone", records(p))
}

func conn(id string, kv ...string) url.Values {
	q := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		q.Set(key(id, kv[i]), kv[i+1])
	}
	return q
}

func all(vs ...url.Values) url.Values {
	out := url.Values{}
	for _, v := range vs {
		for k, s := range v {
			if k == "Connections" && out.Has(k) {
				s = []string{out.Get(k) + "," + s[0]}
			}
			out[k] = s
		}
	}
	return out
}

// A user makes one, on the home: the same listing twice, of two teams, by two
// dates; nobody else has it.
func TestOfAUser(t *testing.T) {
	a := newApp(t)
	ana, bob := uuid.New(), uuid.New()
	has(t, "a new one", a.form(ana, actions.New, "home", "", nil, nil), "New Calendar", "Connected listings", "data-dashcal-add", "No listing is connected")

	made := a.form(ana, actions.Create, "home", "", nil, all(
		url.Values{"Title": {"Mine"}, "Period": {All}, "Level": {"month"}, "Connections": {"a,b,c"}},
		conn("a", "Listing", "teams.tasks", "Parent0", "1", "Date", "DueAt", "Filter", "f_status=open&page=3", "Tab", "", "On", "true", "Color", "#1e88e5"),
		conn("b", "Listing", "teams.tasks", "Parent0", "1", "Date", "DoneAt", "Tab", "done", "On", "true"),
		conn("c", "Listing", "teams.tasks", "Parent0", "2", "On", "false", "Name", "Red ones"),
	))
	rows := a.rows()
	if len(rows) != 1 {
		t.Fatalf("made: %+v: %s", rows, made)
	}
	cs := rows[0].Connections
	if len(cs) != 3 || cs[0].Filter != "active_filter_tab=&f_status=open" || cs[1].Date != "DoneAt" || cs[1].Filter != "active_filter_tab=done" ||
		!cs[2].Off || cs[2].Parents[0] != "2" || cs[2].Name != "Red ones" {
		t.Fatalf("its connections: %+v", cs)
	}
	id := "general/calendar~" + rows[0].ID.String()
	ref := url.Values{"panel": {"home"}, "widget": {id}}
	p := a.load(ana, "/admin", "home", id)
	equal(t, "its records", records(p), "a:1", "a:4", "b:2")
	has(t, "its names", p, "Tasks · Blue", "Red ones")
	has(t, "the second by another date", a.calEvent(ana, ref, "day", "2027-01-20"), "data-calendar-of='b'")

	// bob does not have it, whatever he asks for
	has(t, "bob's", a.calEvent(bob, ref, "month", "2027-01-12"), "data-calendar-error")
	// the team closed: its connections say so, the other goes on
	a.db.Model(&dcTeam{}).Where("id = ?", 1).Update("closed", true)
	p = a.calEvent(ana, ref, "month", "2027-01-12")
	has(t, "a team gone", p, "data-calendar-problem='a'", "Team: the chosen record was not found")
	equal(t, "a team gone", records(p))
	a.db.Model(&dcTeam{}).Where("id = ?", 1).Update("closed", false)
	// the tab gone
	a.noTab = true
	p = a.calEvent(ana, ref, "month", "2027-01-12")
	has(t, "a tab gone", p, "data-calendar-problem='b'")
	equal(t, "a tab gone", records(p), "a:1", "a:4")
	a.noTab = false
	// no right over the teams: nothing of it
	a.denied["noteams"] = true
	p = a.load(ana, "/admin", "home", id)
	equal(t, "no right", records(p))
	hasNot(t, "no right", p, "Tasks")
}

// What is not good is not saved.
func TestRefused(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	for name, c := range map[string]struct {
		fields url.Values
		want   string
	}{
		"none":               {url.Values{"Connections": {""}}, "No listing is connected"},
		"no listing":         {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "")), "Choose the listing"},
		"one of no calendar": {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams")), "no longer available"},
		"no team":            {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks", "Parent0", "")), "Team: choose the record."},
		"a team not theirs":  {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks", "Parent0", "3")), "was not found"},
		"a filter":           {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks", "Parent0", "1", "Filter", "f_status=other")), "chosen filters"},
		"a date":             {all(url.Values{"Connections": {"a"}}, conn("a", "Listing", "teams.tasks", "Parent0", "1", "Date", "ID")), "date is no longer"},
		"the days":           {all(url.Values{"Period": {Custom}, "From": {"2027-02-01"}, "To": {"2027-01-01"}, "Connections": {"a"}}, conn("a", "Listing", "meetings")), "before the first"},
	} {
		has(t, name, a.form(ana, actions.Create, "home", "", nil, c.fields), c.want)
		if len(a.rows()) != 0 {
			t.Errorf("%s: saved", name)
			a.db.Where("1 = 1").Delete(&Widget{})
		}
	}
}

// The form asks for what the listing chosen needs: the team, on the home, not
// on the panel of one; its dates, its tab, its filters.
func TestForm(t *testing.T) {
	a := newApp(t)
	ana := uuid.New()
	ev := func(panel, chain, op, id string, fields url.Values, more ...string) string {
		q := url.Values{paramOp: {op}, paramConn: {id}}
		for i := 0; i < len(more); i += 2 {
			q.Set(more[i], more[i+1])
		}
		return a.form(ana, eventForm, panel, chain, q, fields)
	}
	one := all(url.Values{"Title": {"Kept"}, "Connections": {"a"}}, conn("a", "Listing", "teams.tasks"))
	p := ev("home", "", opListing, "a", one)
	has(t, "a nested listing", p, "data-dashcal-parent='a-0'", "Teams › Tasks", "Kept", `"Connections.a.On": "true"`)
	hasNot(t, "a nested listing", p, "data-dashcal-filters", "no longer available")
	hasNot(t, "its next events", p, `query("dashcal_op", ["listing"])`)
	p = ev("home", "", opParent, "a", all(one, conn("a", "Parent0", "1")), paramAt, "0")
	has(t, "its team chosen", p, "data-dashcal-filters='a'", "data-dashcal-tab='a'", "Done ones", "DoneAt")
	p = ev("team", "1", opListing, "a", one)
	has(t, "on the panel of a team", p, "data-dashcal-filters='a'")
	hasNot(t, "on the panel of a team", p, "data-dashcal-parent=")

	// added, moved, taken out
	p = ev("home", "", opAdd, "", all(url.Values{"Connections": {"m"}}, conn("m", "Listing", "meetings")))
	has(t, "added", p, "data-dashcal-connections='2'")
	two := all(url.Values{"Connections": {"a,m"}}, conn("a", "Listing", "teams.tasks"), conn("m", "Listing", "meetings"))
	order := func(s string) (out []string) {
		for _, m := range regexp.MustCompile(`data-dashcal-connection='([^']*)'`).FindAllStringSubmatch(s, -1) {
			out = append(out, m[1])
		}
		return
	}
	equal(t, "moved", order(ev("home", "", opDown, "a", two)), "m", "a")
	equal(t, "taken out", order(ev("home", "", opRemove, "a", two)), "m")
}

// The user's configuration of the program's: of that team alone, the
// program's as it was.
func TestConfigured(t *testing.T) {
	a := newApp(t)
	ana, bob := uuid.New(), uuid.New()
	has(t, "its form", a.form(ana, actions.New, "team", "1", url.Values{"registered": {"week"}}, nil),
		"data-dashcal-connection='tasks'", "data-dashcal-connection='meetings'", "To do", "Talks", "f_status=open")
	a.form(ana, actions.Create, "team", "1", url.Values{"registered": {"week"}}, all(
		url.Values{"Level": {"day"}, "Connections": {"tasks"}},
		conn("tasks", "Listing", "teams.tasks", "Parent0", "2", "Name", "Mine", "On", "true")))
	if rows := a.rows(); len(rows) != 1 || rows[0].Registered != "week" || rows[0].PanelRecord != "1" {
		t.Fatalf("configured: %+v", rows)
	}
	// (the team of the panel, whatever was sent)
	p := a.load(ana, "/admin/teams/1/painel", "team", week)
	equal(t, "ana's", records(p), "tasks:1")
	hasNot(t, "one alone", p, "data-calendar-layers")
	equal(t, "of another team", records(a.load(ana, "/admin/teams/2/painel", "team", week)), "meetings:1", "tasks:3")
	p = a.load(bob, "/admin/teams/1/painel", "team", week)
	equal(t, "bob's", records(p), "meetings:1", "tasks:1")
	has(t, "bob's", p, "To do")
}

// The days of a widget.
func TestPeriods(t *testing.T) {
	a := newApp(t)
	k := &kit{cal: calendar.Of(a.p.GetModelByID("meetings"))}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for p, want := range map[string]string{
		All: "0001-01-01 0001-01-01", Overdue: "0001-01-01 2027-01-12", ThisWeek: "2027-01-10 2027-01-17",
		RestOfWeek: "2027-01-12 2027-01-17", AfterWeek: "2027-01-17 0001-01-01",
		NextWeeks: "2027-01-17 2027-02-14", Days7: "2027-01-12 2027-01-19", Days30: "2027-01-12 2027-02-11", Custom: "2027-03-01 2027-03-11",
	} {
		from, to := k.days(ctx, &Widget{Period: p, From: "2027-03-01", To: "2027-03-10"})
		if got := from.Format(time.DateOnly) + " " + to.Format(time.DateOnly); got != want {
			t.Errorf("%q: %s", p, got)
		}
	}
}

// Every text in both languages.
func TestTexts(t *testing.T) {
	en, pt := reflect.ValueOf(*Messages_en_US), reflect.ValueOf(*Messages_pt_BR)
	for i := range en.NumField() {
		if en.Field(i).Kind() == reflect.String && (en.Field(i).String() == "" || pt.Field(i).String() == "") {
			t.Errorf("no text of %s", en.Type().Field(i).Name)
		}
	}
	for _, p := range periods {
		if Messages_en_US.period(p) == "" || Messages_pt_BR.period(p) == "" {
			t.Errorf("no text of %q", p)
		}
	}
}
