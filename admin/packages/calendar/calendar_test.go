package calendar

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/dbtest"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"golang.org/x/text/language"
	"gorm.io/gorm"
)

type calTeam struct {
	ID   uint
	Name string
}

type calTask struct {
	ID       uint
	TeamID   uint
	Title    string
	DueAt    time.Time
	Starts   time.Time `gorm:"type:date"`
	Amount   float64
	Currency string
	Secret   bool
	Owner    string
}

func (t *calTask) String() string { return t.Title }

type app struct {
	// page is where its event is asked (none: the tasks of the team 1)
	page     string
	t        *testing.T
	p        *presets.Builder
	db       *gorm.DB
	b        *Builder
	mb       *presets.ModelBuilder
	now      time.Time
	loc      *time.Location
	source   *Source
	denied   bool
	searches []*presets.SearchParams
	read     int
}

func at(s string) time.Time {
	d, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return d
}

func newApp(t *testing.T, field string, configure ...func(a *app)) *app {
	t.Helper()
	a := &app{t: t, db: dbtest.Open(t), now: at("2027-01-12 15:00"), loc: time.UTC, source: &Source{}}
	if err := a.db.AutoMigrate(&calTeam{}, &calTask{}); err != nil {
		t.Fatal(err)
	}
	p := presets.New(i18n.New().SupportLanguages(language.English, language.BrazilianPortuguese)).URIPrefix("/admin")
	p.DataOperator(gorm2op.DataOperator(a.db))
	p.NowFunc(func() time.Time { return a.now }).TimeLocationFunc(func(*http.Request) *time.Location { return a.loc })
	p.Permission(perm.New().Policies(
		perm.PolicyFor("user").WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
		perm.PolicyFor("none").WhoAre(perm.Denied).ToDo(perm.Anything).On(perm.Anything),
	).SubjectsFunc(func(*http.Request) []string {
		if a.denied {
			return []string{"none"}
		}
		return []string{"user"}
	}))
	a.p = p
	helper.EnsureMessages(p.I18n())
	teams := p.Model(&calTeam{}).URIName("teams")
	teams.Detailing("Name")
	a.mb = presets.NewModelBuilder(p, &calTask{}, presets.ModelConfig().SetId("tasks")).URIName("tasks")
	teams.AddChild(a.mb)
	a.mb.Detailing("Title")
	a.mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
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
	a.mb.Listing().WrapSearchFunc(func(in presets.SearchFunc) presets.SearchFunc {
		return func(m any, sp *presets.SearchParams, ctx *web.EventContext) (any, int, error) {
			a.searches = append(a.searches, sp)
			r, n, err := in(m, sp, ctx)
			if l, ok := r.([]*calTask); ok {
				a.read += len(l)
			}
			return r, n, err
		}
	})
	a.b = New().Date(field).
		Item(func(c *Context, obj any) Item {
			k := obj.(*calTask)
			return Item{Text: k.Title, Detail: fmt.Sprint(k.Amount), Color: "error",
				Actions: h.Button("Do").Attr("data-do", k.ID, "@click", c.Reload())}
		}).
		TotalBase("amount", "amount").
		Total("out", presets.SumIf("amount", "amount < 0"), func(t *TotalBuilder) {
			t.Label(func(*web.EventContext) string { return "To pay" }).
				Format(func(_ *web.EventContext, v TotalValue) string { return v.Group + " " + strings.TrimSuffix(v.Raw, ".0") }).
				Color(func(TotalValue) string { return "error" })
		}).
		TotalsGroupBy("currency", nil).
		Source("tasks", func(ctx *web.EventContext, args url.Values) (*Source, error) {
			if args.Get("refused") != "" {
				return nil, errors.New("refused: a secret of the server")
			}
			s := *a.source
			id, err := teams.ParseRecordID(args.Get("team"))
			if err != nil {
				return nil, err
			}
			s.Parents = append(s.Parents, id)
			if o := args.Get("owner"); o != "" {
				s.Conditions = append(s.Conditions, &presets.SQLCondition{Query: "owner = ?", Args: []any{o}})
			}
			return &s, nil
		})
	for _, f := range configure {
		f(a)
	}
	a.mb.Use(a.b)
	p.Build()
	// (the database is of the test: of each app, its own records)
	a.db.Where("1 = 1").Delete(&calTask{})
	a.db.Where("1 = 1").Delete(&calTeam{})
	a.db.Create([]calTeam{{1, "Blue"}, {2, "Red"}})
	return a
}

// show is the event of the calendar id of a page, its body with no escape.
func (a *app) show(id string, l Level, day string, args url.Values, extra ...string) string {
	if args == nil {
		args = url.Values{}
	}
	if args.Get("team") == "" {
		args.Set("team", "1")
	}
	mb := multipartestutils.NewMultipartBuilder().PageURL(cmp.Or(a.page, "/admin/teams/1/tasks")).EventFunc(Event).
		Query(paramID, id).Query(paramSource, "tasks").Query(paramArgs, args.Encode()).
		Query(paramLevel, string(l)).Query(paramDate, day)
	for i := 0; i < len(extra); i += 2 {
		mb.Query(extra[i], extra[i+1])
	}
	w := httptest.NewRecorder()
	r := mb.BuildEventFuncRequest()
	a.p.ServeHTTP(w, r.WithContext(web.WithSkipFormSign(r.Context())))
	s := w.Body.String()
	for k, v := range map[string]string{`\u003c`: "<", `\u003e`: ">", `\u0026`: "&", `\"`: `"`, `\n`: "\n", `\t`: ""} {
		s = strings.ReplaceAll(s, k, v)
	}
	return html.UnescapeString(s)
}

func find(re, s string) (out []string) {
	for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return
}

func records(s string) []string { return find(`data-calendar-record='([^']*)'`, s) }

// part is the day k of a week or a month.
func part(s, k string) string {
	i := strings.Index(s, "data-calendar-day='"+k+"'")
	if i < 0 {
		return ""
	}
	s = s[i+10:]
	if j := strings.Index(s, "data-calendar-day"); j >= 0 {
		s = s[:j]
	}
	return s
}

func has(t *testing.T, name, body string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("%s: no %q in %.1500s", name, w, body)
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

func TestLevels(t *testing.T) {
	a := newApp(t, "DueAt")
	task := func(id uint, title, due string, amount float64, cur string) calTask {
		return calTask{ID: id, TeamID: 1, Title: title, DueAt: at(due), Amount: amount, Currency: cur, Owner: "ana"}
	}
	a.db.Create([]calTask{
		task(1, "Rent", "2026-12-31 12:00", -100, "BRL"),
		task(2, "Water", "2027-01-12 08:00", -10, "BRL"),
		task(3, "Light", "2027-01-12 09:00", -20, "BRL"),
		task(4, "Gas", "2027-01-12 10:00", -5, "USD"),
		task(5, "Phone", "2027-01-12 11:00", 7, "BRL"),
		task(6, "Net", "2027-01-31 23:59", -40, "BRL"),
		task(7, "Next", "2027-02-01 00:00", -80, "BRL"),
	})
	a.db.Create([]calTask{
		{ID: 20, TeamID: 2, Title: "Other team", DueAt: at("2027-01-12 08:00"), Amount: -1000, Currency: "BRL"},
		{ID: 21, TeamID: 1, Title: "Hidden", DueAt: at("2027-01-12 08:00"), Amount: -1000, Currency: "BRL", Secret: true},
	})

	m := a.show("w1", Month, "2027-01-12", nil)
	has(t, "month", m, "January 2027", "data-calendar='w1'", "BRL -70", "USD -5", "data-calendar-total='5'", `"name":"calendar-w1"`)
	hasNot(t, "month", m, "Other team", "Hidden", "BRL -1070")
	day := part(m, "2027-01-12")
	if got := records(day); !slices.Equal(got, []string{"2", "3", "4"}) {
		t.Errorf("a day of the month: %v", got)
	}
	has(t, "a day of the month", day, "data-calendar-more='1'", "+1", "aria-current='date'", "January 12, 2027: 4 records, To pay BRL -30, To pay USD -5")
	// (the days of others in its weeks, their records too)
	if got := records(part(m, "2026-12-31")); !slices.Equal(got, []string{"1"}) {
		t.Errorf("a day of December: %v", got)
	}
	if got := records(part(m, "2027-02-01")); !slices.Equal(got, []string{"7"}) {
		t.Errorf("a day of February: %v", got)
	}
	// the list of the day it is at, for a narrow one: whole
	if got := records(m[strings.Index(m, "data-calendar-day-list"):]); !slices.Equal(got, []string{"2", "3", "4", "5"}) {
		t.Errorf("the list of the day: %v", got)
	}

	w := a.show("w1", Week, "2027-01-12", nil)
	has(t, "week", w, "Jan 10 – Jan 16, 2027", "data-do='5'")
	if got := records(w); !slices.Equal(got, []string{"2", "3", "4", "5"}) {
		t.Errorf("week: %v", got)
	}
	has(t, "week across the year", a.show("w1", Week, "2027-01-01", nil), "Dec 27 – Jan 2, 2027", "Rent")

	d := a.show("w1", Day, "2027-01-12", nil)
	has(t, "day", d, "Tuesday, January 12, 2027", "data-do='2'", `vars.$calendar_w1.id = "2"`, `.listing = "/admin/teams/1/tasks"`)
	if got := records(d); !slices.Equal(got, []string{"2", "3", "4", "5"}) {
		t.Errorf("day: %v", got)
	}
	e := a.show("w1", Day, "2027-01-13", nil)
	has(t, "an empty day", e, "data-calendar-empty", "data-calendar-nav='prev'", "data-calendar-nav='next'")
	has(t, "an empty month", a.show("w1", Month, "2030-05-01", nil), "May 2030", "data-calendar-day='2030-05-31'", "Nothing in this period")

	a.searches, a.read = nil, 0
	y := a.show("w1", Year, "2027-01-12", nil)
	if a.read != 0 {
		t.Errorf("the year read %d records", a.read)
	}
	has(t, "year", y, "5 records", "1 record", "data-calendar-total='6'", "BRL -150", "BRL -70", "BRL -80")
	if n := len(find(`data-calendar-month='([^']*)'`, y)); n != 12 {
		t.Errorf("year: %d months", n)
	}

	// what a source is asked with; a page of several
	a.db.Model(&calTask{}).Where("id = 3").Update("owner", "bob")
	two := a.show("w2", Day, "2027-01-12", url.Values{"owner": {"bob"}})
	if got := records(two); !slices.Equal(got, []string{"3"}) || !strings.Contains(two, `"name":"calendar-w2"`) || strings.Contains(two, "w1") {
		t.Errorf("another of the page: %v", got)
	}
	if !regexp.MustCompile(`owner=bob\S{1,8}team=1`).MatchString(two) {
		t.Error("its arguments do not go on")
	}

	// in another language
	r := a.show("w1", Month, "2027-01-12", nil, "lang", "pt-BR")
	has(t, "in Portuguese", r, "janeiro de 2027", "Hoje", "Semana")
}

// A month reads what it shows, however many its days have.
func TestMonthReadsWhatItShows(t *testing.T) {
	a := newApp(t, "DueAt")
	var ks []calTask
	for d := 1; d <= 31; d++ {
		for i := 0; i < 20; i++ {
			ks = append(ks, calTask{TeamID: 1, Title: "t", DueAt: Date(2027, 1, d).Add(time.Duration(i) * time.Hour), Amount: -1, Currency: "BRL"})
		}
	}
	a.db.CreateInBatches(ks, 100)
	m := a.show("m", Month, "2027-01-12", nil)
	has(t, "month", m, "data-calendar-more='17'", "BRL -620", "data-calendar-total='620'")
	if want := 30*3 + 20; a.read != want {
		t.Errorf("read %d records, not %d", a.read, want)
	}
	// the year, the sum of its months
	y := a.show("m", Year, "2027-01-12", nil)
	has(t, "year", y, "620 records", "data-calendar-total='620'")
}

// The day of an instant is the one of who uses the calendar; of a column of
// days, the same for all; of a zone of its own (InZone), there.
func TestZones(t *testing.T) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Skip(err)
	}
	tk, _ := time.LoadLocation("Asia/Tokyo")
	task := calTask{ID: 1, TeamID: 1, Title: "x", DueAt: at("2027-01-01 01:30"), Starts: Date(2027, 1, 1)}

	a := newApp(t, "DueAt")
	a.db.Create(&task)
	dayOfOne := func(a *app) string {
		for _, d := range []string{"2026-12-31", "2027-01-01"} {
			if len(records(a.show("z", Day, d, nil))) == 1 {
				return d
			}
		}
		return ""
	}
	a.loc = sp
	if d := dayOfOne(a); d != "2026-12-31" {
		t.Errorf("in São Paulo: %s", d)
	}
	has(t, "the year before", a.show("z", Year, "2026-06-01", nil), "data-calendar-total='1'")
	a.loc = tk
	if d := dayOfOne(a); d != "2027-01-01" {
		t.Errorf("in Tokyo: %s", d)
	}
	// today, the same instant
	a.now = at("2027-01-12 20:00")
	has(t, "today in Tokyo", part(a.show("z", Month, "2027-01-12", nil), "2027-01-13"), "aria-current='date'")
	a.loc = sp
	has(t, "today in São Paulo", part(a.show("z", Month, "2027-01-12", nil), "2027-01-12"), "aria-current='date'")

	b := newApp(t, "Starts")
	b.db.Create(&task)
	c := newApp(t, "DueAt", func(a *app) { a.b.InZone(time.UTC) })
	c.db.Create(&task)
	for _, loc := range []*time.Location{sp, tk, time.UTC} {
		b.loc, c.loc = loc, loc
		if d := dayOfOne(b); d != "2027-01-01" {
			t.Errorf("a day in %s: %s", loc, d)
		}
		if d := dayOfOne(c); d != "2027-01-01" {
			t.Errorf("of its zone, in %s: %s", loc, d)
		}
	}
	has(t, "a day in its month", part(b.show("z", Month, "2027-01-01", nil), "2027-01-01"), "data-calendar-record='1'")
}

// The days of the source: the others grey, no record, no step past them.
func TestLimits(t *testing.T) {
	a := newApp(t, "DueAt")
	for i, d := range []string{"2027-01-03", "2027-01-10", "2027-01-16", "2027-01-17"} {
		a.db.Create(&calTask{ID: uint(i + 1), TeamID: 1, Title: d, DueAt: at(d + " 12:00"), Amount: -1, Currency: "BRL"})
	}
	a.source.From, a.source.To = Date(2027, 1, 10), Date(2027, 1, 17)
	m := a.show("l", Month, "2027-01-12", nil)
	has(t, "month", m, "data-calendar-total='2'", "BRL -2")
	has(t, "a day out", part(m, "2027-01-17"), "aria-disabled='true'")
	hasNot(t, "a day out", part(m, "2027-01-17"), "data-calendar-record", "@click")
	disabled := func(s, nav string) bool {
		for _, b := range strings.Split(s, "<v-btn") {
			if strings.Contains(b, "data-calendar-nav='"+nav+"'") {
				return strings.Contains(b, ":disabled='true'")
			}
		}
		t.Errorf("no %s", nav)
		return false
	}
	if !disabled(m, "prev") || !disabled(m, "next") || disabled(m, "today") {
		t.Error("the navigation of the month")
	}
	if d := a.show("l", Day, "2027-01-15", nil); disabled(d, "next") || disabled(d, "prev") {
		t.Error("the navigation of a day within")
	}
	// a day out, asked: the nearest in
	has(t, "a day after", a.show("l", Day, "2027-03-01", nil), "data-calendar-date='2027-01-16'")
	has(t, "a day before", a.show("l", Day, "2020-03-01", nil), "data-calendar-date='2027-01-10'")
	y := a.show("l", Year, "2027-01-12", nil)
	if n := strings.Count(y, "disabled class") + strings.Count(y, "rvq-cal-off'"); n < 11 {
		t.Errorf("the months out: %d", n)
	}
}

// It opens at the period of the record nearest to today.
func TestOpensAtTheNearest(t *testing.T) {
	for _, c := range []struct {
		want string
		days []string
	}{
		{"2027-01-12", nil},
		{"2027-01-12", []string{"2027-01-11", "2027-01-12", "2027-01-13"}},
		{"2026-12-20", []string{"2026-11-01", "2026-12-20", "2027-03-01"}},
		{"2027-02-01", []string{"2026-11-01", "2027-02-01", "2027-03-01"}},
		{"2026-11-01", []string{"2026-11-01"}},
	} {
		a := newApp(t, "DueAt")
		for _, d := range c.days {
			a.db.Create(&calTask{TeamID: 1, Title: d, DueAt: at(d + " 12:00")})
		}
		has(t, fmt.Sprint(c.days), a.show("n", Month, "", nil), "data-calendar-date='"+c.want+"'")
	}
}

// Who may not list them, no record; an error of the source, nothing of it
// said; what is not of the calendar, refused.
func TestRefused(t *testing.T) {
	a := newApp(t, "DueAt")
	a.db.Create(&calTask{ID: 1, TeamID: 1, Title: "Rent", DueAt: a.now})
	s := a.show("r", Day, "2027-01-12", url.Values{"refused": {"1"}})
	has(t, "refused", s, "data-calendar-error", "could not be loaded")
	hasNot(t, "refused", s, "secret of the server", "Rent")
	for name, body := range map[string]string{
		"an id":        a.show("x']<b>", Day, "2027-01-12", nil),
		"a day":        a.show("r", Day, "2027-13-12", nil),
		"no source":    a.show("r", Day, "2027-01-12", nil, paramSource+"x", ""),
		"an selection": a.show("r", Day, "2027-01-12", nil, paramSelection, "alert(1)"),
	} {
		if name == "an selection" {
			hasNot(t, name, body, "alert(1)")
			continue
		}
		if name != "no source" {
			hasNot(t, name, body, "Rent")
		}
	}
	a.denied = true
	hasNot(t, "denied", a.show("r", Day, "2027-01-12", nil), "Rent")
}

// A record of several marked: what may be, why not; no title a template of
// the page.
func TestSelection(t *testing.T) {
	a := newApp(t, "DueAt")
	a.db.Create([]calTask{
		{ID: 1, TeamID: 1, Title: "{{ 6*7 }}", DueAt: a.now, Owner: "ana"},
		{ID: 2, TeamID: 1, Title: "Locked", DueAt: a.now, Owner: "bob"},
	})
	d := a.show("s", Day, "2027-01-12", nil)
	hasNot(t, "no choice", d, "data-calendar-mark", "data-calendar-select")
	if n := strings.Count(d, "{{ 6*7 }}"); n == 0 || n != strings.Count(d, "<span v-pre class='rvq-cal-text'>{{ 6*7 }}")+strings.Count(d, "<span v-pre>{{ 6*7 }}") {
		t.Errorf("a title read as a template: %s", d)
	}
	a.source.Mark = func(_ *Context, obj any) Mark {
		k := obj.(*calTask)
		if k.Title == "Locked" {
			return Mark{Reason: "It is locked"}
		}
		return Mark{Group: k.Owner, GroupReason: "Of another owner", Data: k.Amount}
	}
	a.source.SelectionBar = func(c *Context) h.HTMLComponent {
		return h.Button("Pay").Attr("data-pay", c.SelectedIDs())
	}
	for _, l := range []Level{Day, Week, Month} {
		s := a.show("s", l, "2027-01-12", nil, paramSelection, "locals.chosen")
		has(t, string(l), s, "data-calendar-mark='1'", "data-calendar-mark='2'", "It is locked", "Of another owner",
			"Object.keys(locals.chosen.items)", "data-calendar-select")
		if l == Month {
			// (of the chip, not of its day too)
			has(t, string(l), s, "@click.stop='void 0'")
			// why not is its tooltip, no other over it
			if n := strings.Count(s, " title='Locked 0'"); n != 1 || !strings.Contains(s, `&& "It is locked" || "Locked 0"`) {
				t.Errorf("the tooltip of a record not to be marked: %d", n)
			}
		}
		hasNot(t, string(l), s, "calendarSelection")
	}
	y := a.show("s", Year, "2027-01-12", nil)
	has(t, "year", y, "Open a month to mark", "data-pay")
	hasNot(t, "year", y, "data-calendar-mark=")
}

// fnExp is how Vue tells an @click that is a function — the handler itself,
// made as the page is drawn — from a script to run at the click
// (compiler-core fnExpRE).
var fnExp = regexp.MustCompile(`^\s*(async\s*)?(?:\([^)]*?\)|[\w$_]+)\s*(:[^=]+)?=>`)

// No click of the calendar is taken for a function: it would run as it is
// drawn (the detail of a record opened by itself).
func TestClicksAreScripts(t *testing.T) {
	a := newApp(t, "DueAt")
	a.db.Create(&calTask{ID: 1, TeamID: 1, Title: "Rent", DueAt: a.now})
	for _, l := range []Level{Day, Week, Month, Year} {
		clicks := find(`@click='([^']*)'`, a.show("c", l, "2027-01-12", nil))
		if len(clicks) == 0 || (l != Year && !strings.Contains(strings.Join(clicks, "\n"), ".show = true")) {
			t.Errorf("%s: no click that opens the record: %q", l, clicks)
		}
		for _, c := range clicks {
			if fnExp.MatchString(c) {
				t.Errorf("%s: run as it is drawn: %s", l, c)
			}
		}
	}
}

// On a page: its portal, its selection (or the page's), where it opens a
// record; drawn again, the portal alone.
func TestComponent(t *testing.T) {
	var s Show
	a := newApp(t, "DueAt", func(a *app) {
		a.mb.RegisterEventFunc("page", func(ctx *web.EventContext) (r web.EventResponse, err error) {
			r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: "page", Body: a.b.Component(ctx, s)})
			return
		})
	})
	a.db.Create(&calTask{ID: 1, TeamID: 1, Title: "Rent", DueAt: a.now})
	page := func() string { return a.show("", "", "", nil, "__execute_event__", "page") }

	s = Show{ID: "my-tasks", Source: "tasks", Args: url.Values{"team": {"1"}}, Level: Week}
	p := page()
	has(t, "a page", p, "calendar-my-tasks", "data-calendar='my-tasks'", "data-calendar-level='week'", "Rent",
		"calendarSelection: {on: false", "$calendar_my$tasks", "refresh?.()")
	hasNot(t, "drawn again", a.show("my-tasks", Week, "", nil), "refresh?.()", "calendarSelection: {on: false")

	s.Selection = "vars.chosen"
	hasNot(t, "the selection of the page", page(), "calendarSelection")

	s.ID = "a'b"
	p = page()
	has(t, "a bad id", p, "could not be loaded")
	hasNot(t, "a bad id", p, "Rent")
}

func TestInstallErrors(t *testing.T) {
	for name, b := range map[string]*Builder{
		"no date":    New(),
		"no field":   New().Date("Nope"),
		"no level":   New().Date("DueAt").Levels(),
		"a bad one":  New().Date("DueAt").Levels("decade"),
		"installed!": nil,
	} {
		p := presets.New(i18n.New())
		mb := p.Model(&calTask{})
		if b == nil {
			b = New().Date("DueAt")
			mb.Use(b)
		}
		if b.ModelInstall(p, mb) == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
