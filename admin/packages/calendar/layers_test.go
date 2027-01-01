package calendar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
)

type calMeeting struct {
	ID    uint
	Title string
	At    time.Time
}

func (m *calMeeting) String() string { return m.Title }

type layersApp struct {
	*app
	layers   []*Layer
	err      error
	meetings *Builder
	noMeet   bool
	noTasks  bool
	team     model.ID
}

func owner(o string) []*presets.SQLCondition {
	return []*presets.SQLCondition{{Query: "owner = ?", Args: []any{o}}}
}

// newLayersApp has the tasks of a team by their owner, and the meetings,
// another model's.
func newLayersApp(t *testing.T, configure ...func(a *layersApp)) *layersApp {
	t.Helper()
	la := &layersApp{}
	la.app = newApp(t, "DueAt", func(a *app) {
		la.app = a
		if err := a.db.AutoMigrate(&calMeeting{}); err != nil {
			t.Fatal(err)
		}
		a.p.Permission(perm.New().Policies(
			perm.PolicyFor("user").WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
			perm.PolicyFor("nomeet").WhoAre(perm.Denied).ToDo(perm.Anything).On("*:cal_meetings", "*:cal_meetings:*"),
			perm.PolicyFor("notasks").WhoAre(perm.Denied).ToDo(perm.Anything).On("*:tasks", "*:tasks:*"),
		).SubjectsFunc(func(*http.Request) []string {
			s := []string{"user"}
			if la.noMeet {
				s = append(s, "nomeet")
			}
			if la.noTasks {
				s = append(s, "notasks")
			}
			return s
		}))
		mm := a.p.Model(&calMeeting{}).URIName("meetings")
		mm.Detailing("Title")
		la.meetings = New().Date("At").Item(func(c *Context, obj any) Item {
			return Item{Text: obj.(*calMeeting).Title, Actions: h.Button("Go").Attr("data-go", "1", "@click", c.Reload())}
		})
		mm.Use(la.meetings)
		a.b.Layers("layers", func(ctx *web.EventContext, args url.Values) ([]*Layer, error) {
			return la.layers, la.err
		})
		for _, f := range configure {
			f(la)
		}
	})
	id, err := la.mb.Parent().ParseRecordID("1")
	if err != nil {
		t.Fatal(err)
	}
	la.team = id
	la.db.Where("1 = 1").Delete(&calMeeting{})
	la.layers = []*Layer{
		{ID: "ana", Label: "Ana's", Color: "primary", Source: la.src(owner("ana"))},
		{ID: "bob", Label: "Bob's", Color: "#AA00FF", Off: true, Source: la.src(owner("bob"))},
		{ID: "meet", Label: "Meetings", Group: "Others", Calendar: la.meetings},
	}
	return la
}

func (a *layersApp) src(conds []*presets.SQLCondition) *Source {
	return &Source{Parents: []model.ID{a.team}, Conditions: conds}
}

// draw is the calendar with what is turned on and off ("+a,-b").
func (a *layersApp) draw(l Level, day, choice string, extra ...string) string {
	return a.show("w", l, day, nil, append([]string{paramSource, "layers", paramLayers, choice}, extra...)...)
}

func (a *layersApp) fill() {
	a.db.Create([]calTask{
		{ID: 1, TeamID: 1, Title: "Rent", DueAt: at("2027-01-12 08:00"), Amount: -10, Currency: "BRL", Owner: "ana"},
		{ID: 2, TeamID: 1, Title: "Water", DueAt: at("2027-01-12 12:00"), Amount: -20, Currency: "BRL", Owner: "ana"},
		{ID: 3, TeamID: 1, Title: "Light", DueAt: at("2027-01-12 09:00"), Amount: -40, Currency: "BRL", Owner: "bob"},
		{ID: 4, TeamID: 2, Title: "Other team", DueAt: at("2027-01-12 09:00"), Amount: -1, Currency: "BRL", Owner: "ana"},
		{ID: 5, TeamID: 1, Title: "Hidden", DueAt: at("2027-01-12 09:00"), Amount: -1, Currency: "BRL", Owner: "ana", Secret: true},
	})
	a.db.Create([]calMeeting{{ID: 1, Title: "Kickoff", At: at("2027-01-12 10:00")}, {ID: 2, Title: "Far", At: at("2027-06-01 10:00")}})
}

func texts(s string) []string { return find(`rvq-cal-text rvq-cal-link'>\s*<span v-pre>([^<]*)<`, s) }

// Several layers, one over the other: the records of those turned on, in one
// order, each in the color and with the name of its own.
func TestLayers(t *testing.T) {
	a := newLayersApp(t)
	a.fill()

	d := a.draw(Day, "2027-01-12", "")
	if got := texts(d); !slices.Equal(got, []string{"Rent", "Kickoff", "Water"}) {
		t.Errorf("as it begins: %v", got)
	}
	has(t, "day", d, "Calendars 2/3", "data-calendar-total='3'", "--rvq-cal-c: rgb(var(--v-theme-primary, 120, 120, 120))",
		"data-calendar-of='meet'", "aria-label='Others'", "data-calendar-layer-count='2'", "data-go", "BRL -30",
		`.listing = "/admin/meetings"`, `.listing = "/admin/teams/1/tasks"`)
	hasNot(t, "day", d, "Light", "Hidden", "Other team")

	d = a.draw(Day, "2027-01-12", "+bob,-meet")
	if got := texts(d); !slices.Equal(got, []string{"Rent", "Light", "Water"}) {
		t.Errorf("one turned on, one off: %v", got)
	}
	// its events go on with it; what is the default, or of no layer, left out
	has(t, "its event", d, `"cal_layers", "+bob,-meet"`, "--rvq-cal-c: #aa00ff")
	hasNot(t, "the default", a.draw(Day, "2027-01-12", "+ana,-bob,+nope,-nope"), `"cal_layers", "`, "nope")

	// of a layer on alone, its totals in the days; of several, those asked
	hasNot(t, "the totals of several", part(a.draw(Week, "2027-01-12", "+bob"), "2027-01-12"), "BRL")
	has(t, "the totals of one", part(a.draw(Week, "2027-01-12", "-meet"), "2027-01-12"), "BRL -30")
	a.layers[1].Totals = true
	w := part(a.draw(Week, "2027-01-12", "+bob"), "2027-01-12")
	has(t, "the totals asked", w, "BRL -40", "Bob's To pay")
	hasNot(t, "the totals asked", w, "BRL -30", "BRL -70")

	// a month: the first of all of them, "+n" of all of them
	a.b.MonthItems(2)
	m := a.draw(Month, "2027-01-20", "+bob")
	cell := part(m, "2027-01-12")
	has(t, "month", cell, "data-calendar-more='2'", "Ana's, 2 records; Bob's, 1 record; Meetings, 1 record", "data-calendar-card-layer='ana'")
	if got := records(cell); !slices.Equal(got, []string{"1", "3"}) {
		t.Errorf("a day of the month: %v", got)
	}
	y := a.draw(Year, "2027-01-12", "+bob")
	for id, n := range map[string]int{"ana": 1, "bob": 1, "meet": 2} {
		if got := strings.Count(y, "data-calendar-count-of='"+id+"'"); got != n {
			t.Errorf("the year: %s in %d months", id, got)
		}
	}

	// none on: the grid, the navigation and the list are there
	a.searches = nil
	n := a.draw(Month, "2027-01-12", "-ana,-meet")
	has(t, "none", n, "Calendars 0/3", "data-calendar-nav='next'", "data-calendar-day='2027-01-31'", "data-calendar-total='0'")
	hasNot(t, "none", n, "data-calendar-record")
	if len(a.searches) != 0 {
		t.Errorf("none on, %d searches", len(a.searches))
	}
	// only those on are searched, three times each
	a.draw(Month, "2027-01-12", "")
	if len(a.searches) != 3 {
		t.Errorf("%d searches of a layer", len(a.searches))
	}
	has(t, "in Portuguese", a.draw(Month, "2027-01-12", "", "lang", "pt-BR"), "Agendas 2/3", "Só esta")
}

// Two layers of one model by two dates: a day before the hours; a record of
// both is in both.
func TestLayersOfTwoDates(t *testing.T) {
	a := newLayersApp(t)
	a.loc, _ = time.LoadLocation("America/Sao_Paulo")
	a.db.Create([]calTask{
		{ID: 1, TeamID: 1, Title: "Rent", DueAt: at("2027-01-13 01:00"), Starts: Date(2027, 1, 12)},
		{ID: 2, TeamID: 1, Title: "Water", DueAt: at("2027-01-12 11:00"), Starts: Date(2027, 1, 20)},
	})
	a.layers = []*Layer{
		{ID: "due", Source: a.src(nil)},
		{ID: "starts", Source: &Source{Date: "Starts", Parents: []model.ID{a.team}}},
	}
	d := a.draw(Day, "2027-01-12", "")
	if got := records(d); !slices.Equal(got, []string{"1", "2", "1"}) {
		t.Errorf("the whole day, then the hours: %v", got)
	}
	if got := find(`data-calendar-of='(\w+)'`, d); !slices.Equal(got, []string{"starts", "due", "due"}) {
		t.Errorf("of the layers: %v", got)
	}
	has(t, "a date alone", a.draw(Day, "2027-01-20", ""), "Water")
	a.layers[1].Source.Date = "Nope"
	has(t, "no such date", a.draw(Day, "2027-01-12", ""), "data-calendar-layer-error='starts'", "Water")
}

// A source of one calendar by another date of the record, in a zone of its
// own.
func TestSourceDate(t *testing.T) {
	a := newApp(t, "Starts", func(a *app) { a.b.InZone(time.UTC, "DueAt") })
	a.loc, _ = time.LoadLocation("America/Sao_Paulo")
	a.db.Create(&calTask{ID: 1, TeamID: 1, Title: "Rent", DueAt: at("2027-01-12 00:00"), Starts: Date(2027, 2, 1)})
	has(t, "its date", a.show("x", Day, "2027-02-01", nil), "Rent")
	a.source.Date = "DueAt"
	has(t, "another", a.show("x", Day, "2027-01-12", nil), "Rent")
	hasNot(t, "another", a.show("x", Day, "2027-02-01", nil), "Rent")
}

// Who may not list the records of a layer does not see it; of none of them,
// nothing. What one could not read is said in it, the others drawn.
func TestLayersRefused(t *testing.T) {
	a := newLayersApp(t)
	a.fill()
	a.noMeet = true
	d := a.draw(Day, "2027-01-12", "+meet")
	hasNot(t, "a model denied", d, "Meetings", "Kickoff")
	has(t, "a model denied", d, "Rent", "Calendars 1/2")
	a.noMeet, a.noTasks = false, true
	d = a.draw(Day, "2027-01-12", "")
	hasNot(t, "the calendar's own model denied", d, "Rent", "Ana's")
	has(t, "the calendar's own model denied", d, "Kickoff")
	a.noMeet = true
	d = a.draw(Day, "2027-01-12", "")
	hasNot(t, "all denied", d, "Rent", "Kickoff", "Meetings")
	a.noMeet, a.noTasks = false, false

	a.layers[0].Source.Conditions = []*presets.SQLCondition{{Query: "nope = 1"}}
	for _, day := range []string{"2027-01-12", ""} {
		d = a.draw(Day, day, "")
		has(t, "one in error", d, "data-calendar-layer-error='ana'", "could not be loaded", "Kickoff")
		hasNot(t, "one in error", d, "nope")
	}
	a.layers[0] = &Layer{ID: "new", Calendar: New().Date("At")}
	has(t, "one not installed", a.draw(Day, "2027-01-12", ""), "data-calendar-layer-error='new'", "Kickoff")

	for name, l := range map[string]*Layer{"a bad id": {ID: "x'y"}, "an id again": {ID: "meet"}} {
		a.layers[0] = l
		d = a.draw(Day, "2027-01-12", "")
		has(t, name, d, "data-calendar-error")
		hasNot(t, name, d, "Kickoff", "x'y")
	}
	a.err = errors.New("a secret of the server")
	d = a.draw(Day, "2027-01-12", "")
	has(t, "an error", d, "data-calendar-error")
	hasNot(t, "an error", d, "a secret")
}

// The days are those of any layer on; it opens at the record nearest to
// today, of those on.
func TestLayersLimits(t *testing.T) {
	a := newLayersApp(t)
	a.db.Create(&calTask{ID: 1, TeamID: 1, Title: "Rent", DueAt: at("2027-01-05 08:00"), Owner: "ana"})
	a.db.Create(&calMeeting{ID: 1, Title: "Kickoff", At: at("2027-01-22 10:00")})
	a.layers[0].Source.To = Date(2027, 1, 10)
	a.layers[2].Source = &Source{From: Date(2027, 1, 20), To: Date(2027, 1, 25)}
	m := a.draw(Month, "", "")
	has(t, "the nearest", m, "data-calendar-date='2027-01-05'")
	for day, off := range map[string]bool{"2027-01-09": false, "2027-01-15": true, "2027-01-21": false, "2027-01-26": true} {
		if strings.Contains(part(m, day), "aria-disabled") != off {
			t.Errorf("%s: off is not %v", day, off)
		}
	}
	has(t, "the nearest of the one on", a.draw(Month, "", "-ana"), "data-calendar-date='2027-01-22'")
	has(t, "a day out of all", a.draw(Day, "2027-01-17", ""), "data-calendar-date='2027-01-20'")
}

// The marked are of one listing: the first says which, its buttons are
// those of the bar.
func TestLayersSelection(t *testing.T) {
	a := newLayersApp(t)
	a.fill()
	mark := func(*Context, any) Mark { return Mark{} }
	bar := func(name string) func(c *Context) h.HTMLComponent {
		return func(c *Context) h.HTMLComponent { return h.Button(name).Attr("data-bar", name) }
	}
	hasNot(t, "no choice", a.draw(Day, "2027-01-12", ""), "data-calendar-mark", "data-calendar-selected")
	a.layers[0].Source.Mark, a.layers[0].Source.SelectionBar = mark, bar("pay")
	all := a.src(nil)
	all.Mark, all.SelectionBar = mark, bar("pay-too")
	a.layers[1] = &Layer{ID: "all", Source: all}
	a.layers[2].Source = &Source{Mark: mark, SelectionBar: bar("join")}
	d := a.draw(Day, "2027-01-12", "")
	has(t, "day", d, `"in":["ana","all"]`, `"in":["all"]`, `"in":["meet"]`, `"of":"/admin/meetings"`, "of another listing",
		"data-bar='pay'", "data-bar='join'", `.of === "/admin/teams/1/tasks"`, "data-marks='1'")
	// (the same listing twice: one bar)
	hasNot(t, "day", d, "pay-too")
	hasNot(t, "the one on", a.draw(Day, "2027-01-12", "-ana,-all"), "data-bar='pay")
}

// A color of the theme, of the web, of neither; none: one of the palette, the
// same with others after it.
func TestLayerColors(t *testing.T) {
	ls := []*Layer{{ID: "a", Color: "error"}, {ID: "b", Color: "#ABCDEF"}, {ID: "c", Color: "red; x: url(//e)"}, {ID: "d"}, {ID: "e", Color: "#fff"}}
	cs := layerColors(ls)
	if cs[0] != "rgb(var(--v-theme-error, 120, 120, 120))" || cs[1] != "#abcdef" {
		t.Errorf("said: %v", cs[:2])
	}
	for i := 2; i < len(cs); i++ {
		if !slices.Contains(palette, cs[i]) {
			t.Errorf("%s: %s", ls[i].ID, cs[i])
		}
	}
	var many []*Layer
	for i := range len(palette) + 3 {
		many = append(many, &Layer{ID: fmt.Sprint("layer", i)})
	}
	all := layerColors(many)
	if !slices.Equal(layerColors(many[:5]), all[:5]) {
		t.Error("others after them change their colors")
	}
	seen := map[string]bool{}
	for _, c := range all[:len(palette)] {
		if seen[c] {
			t.Errorf("%s twice, others free", c)
		}
		seen[c] = true
	}
}

// What is on is kept by the browser — the page opened restores it —, or by
// the application.
func TestLayersState(t *testing.T) {
	var choice LayersChoice
	var failing error
	saved := 0
	kept := func(a *layersApp) {
		a.b.LayersState(func(_ *web.EventContext, s Show) (LayersChoice, error) {
			if s.ID != "w" || s.Source != "layers" {
				t.Errorf("of %s %s", s.ID, s.Source)
			}
			return choice, failing
		}, func(_ *web.EventContext, _ Show, c LayersChoice) error {
			choice, saved = c, saved+1
			return failing
		})
	}
	paged := func(a *layersApp) {
		a.mb.RegisterEventFunc("page", func(ctx *web.EventContext) (r web.EventResponse, err error) {
			r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: "page",
				Body: a.b.Component(ctx, Show{ID: "w", Source: "layers", Level: Day, Date: Date(2027, 1, 12)})})
			return
		})
	}
	page := func(a *layersApp) string { return a.show("", "", "", nil, "__execute_event__", "page") }

	a := newLayersApp(t, paged)
	a.fill()
	p := page(a)
	has(t, "the browser's", p, "$storage.get(", "$storage.set(", "@mounted", "$calendar_w")
	again := a.draw(Day, "2027-01-12", "+bob")
	hasNot(t, "drawn again", again, "@mounted")
	if k := regexp.MustCompile(`\$storage\.set\("([^"]+)"`).FindStringSubmatch(again); k == nil || !strings.Contains(p, `$storage.get("`+k[1]+`")`) {
		t.Errorf("kept in another place: %v", k)
	}

	b := newLayersApp(t, paged, kept)
	b.fill()
	p = page(b)
	hasNot(t, "the application's", p, "$storage", "@mounted", "Light")
	has(t, "the application's", p, paramKeep)
	b.draw(Day, "2027-01-12", "+bob")
	if saved != 0 {
		t.Error("saved with nothing turned")
	}
	b.draw(Day, "2027-01-12", "+bob", paramKeep, "1", paramFocus, "layer-bob")
	if saved != 1 || !choice["bob"] || len(choice) != 1 {
		t.Errorf("saved: %v", choice)
	}
	has(t, "as it was left", page(b), "Light")
	failing = errors.New("no database")
	has(t, "not read", page(b), "Rent")
	has(t, "not kept", b.draw(Day, "2027-01-12", "+bob", paramKeep, "1"), "Light")
}

// The focus goes back to what was used in the list, a name of its own alone.
func TestLayersFocus(t *testing.T) {
	a := newLayersApp(t)
	has(t, "focus", a.draw(Day, "2027-01-12", "", paramFocus, "layer-ana"), `[data-calendar-focus="layer-ana"]`)
	hasNot(t, "focus", a.draw(Day, "2027-01-12", "", paramFocus, `"]');alert(1)`), "alert(1)")
	for _, l := range []Level{Day, Month, Year} {
		for _, c := range find(`@click='([^']*)'`, a.draw(l, "2027-01-12", "")) {
			if fnExp.MatchString(c) {
				t.Errorf("%s: run as it is drawn: %s", l, c)
			}
		}
	}
}

func TestLayersNameAgain(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a source and layers of one name")
		}
	}()
	New().Source("x", nil).Layers("x", func(*web.EventContext, url.Values) ([]*Layer, error) { return nil, nil }).
		Layers("x", nil)
}

func newRequest() *http.Request {
	r, _ := http.NewRequest("GET", "/", nil)
	return r
}

// What draws a record of a layer reads there whose it is, on any page; what it
// opens is out of the calendar, and done, the calendars are drawn again.
func TestLayerContextAndDo(t *testing.T) {
	a := newLayersApp(t, func(a *layersApp) {
		a.b.OnDone("others()").Item(func(c *Context, obj any) Item {
			ids := presets.ParentsModelID(c.R)
			return Item{Text: "under " + ids.Last().String(), Actions: h.Button("Do").Attr("@click", c.Do("open()", c.EndSelection()), "data-in", c.DialogPortal(), "@contextmenu", c.Redraw(), "@dblclick", c.New("/admin/bills", "'tasks=' + 1"))}
		})
	})
	a.fill()
	// (the page of another team: the layer says the first)
	s := a.draw(Day, "2027-01-12", "")
	has(t, "the layer", s, "under 1<", "data-in='calendar-w-dialogs'", "data-calendar-reload='w'")
	do := find(`<button @click='([^']*)' data-in`, s)
	if len(do) == 0 {
		t.Fatalf("no action: %.2000s", s)
	}
	for _, want := range []string{"vars.$calendar_w.refresh = ", "calendarSelection.on = false", `"[data-calendar-reload]"`, "others()", "($event.view.document); open()"} {
		if !strings.Contains(do[0], want) {
			t.Errorf("the action has no %q: %s", want, do[0])
		}
	}
	if fnExp.MatchString(do[0]) {
		t.Error("run as it is drawn")
	}
	now := find(`@contextmenu='([^']*)'`, s)
	if len(now) == 0 || !strings.Contains(now[0], `"[data-calendar-reload]"`) || !strings.Contains(now[0], "others()") || fnExp.MatchString(now[0]) {
		t.Errorf("drawn again now: %v", now)
	}
	has(t, "a new record", s, `vars.$calendarNew_w.listing = "/admin/bills", vars.$calendarNew_w.query = 'tasks=' + 1, vars.$calendar_w.refresh = `)
	page := h.MustString(a.b.Component(&web.EventContext{R: newRequest()}, Show{ID: "w", Source: "layers"}), context.Background())
	has(t, "the page", page, "calendar-w-dialogs", "$calendarNew_w", `parseUrl(vars.$calendarNew_w.listing + "?" + vars.$calendarNew_w.query)`, "scope.presetsListing.loader")
}

// A guard of the model refuses a layer as its listing: under its parents.
func TestLayerGuarded(t *testing.T) {
	refused := true
	a := newLayersApp(t, func(a *layersApp) {
		a.mb.Guard(func(r *http.Request) error {
			if ids := presets.ParentsModelID(r); refused && len(ids) > 0 && ids.Last().String() == "1" {
				return perm.PermissionDenied
			}
			return nil
		})
	})
	a.fill()
	pr := func() string { return a.show("w", Day, "2027-01-12", nil, paramSource, "layers") }
	// (the event of the calendar is at the page of a listing: of another team)
	a.page = "/admin/teams/2/tasks"
	s := pr()
	hasNot(t, "refused", s, "Rent", "Ana's", "data-calendar-error")
	has(t, "the others", s, "Kickoff")
	refused = false
	has(t, "allowed", pr(), "Rent")
}
