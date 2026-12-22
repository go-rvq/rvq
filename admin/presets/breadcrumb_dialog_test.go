package presets_test

import (
	"context"
	"html"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type trailThing struct {
	ID   uint
	Name string
}

type trailPlain struct {
	ID   uint
	Name string
}

type trailOwnListing struct {
	ID   uint
	Name string
}

// unescaped is a page or an event's body as its HTML: the JSON of an event
// and the entities of the attributes undone, its spaces one.
func unescaped(s string) string {
	s = strings.NewReplacer("\\u003c", "<", "\\u003e", ">", "\\u0026", "&", `\"`, `"`, `\n`, " ", `\t`, " ").Replace(s)
	return regexp.MustCompile(`\s+`).ReplaceAllString(html.UnescapeString(s), " ")
}

// crumbOf is the <a> of the trail to href, "" with none.
func crumbOf(page, href string) string {
	return regexp.MustCompile(`<a href='` + regexp.QuoteMeta(href) + `'[^>]*>`).FindString(page)
}

// The steps of a trail open over the page (go-rvq/rvq#46): the record of a
// form its detail's dialog, the form itself Edit; a listing its dialog; a
// page of a layout of the presets its dialog of its own, one of its own
// layout (Raw), of Dialog(false), an iframe; a listing of a page of its own
// an iframe; a model of no detail, the record as text. Every step a link: the
// middle button, Ctrl, the browser's.
func TestTrailOpensOver(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&trailThing{}, &trailPlain{}, &trailOwnListing{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&trailThing{Name: "Livro"})
	db.Create(&trailPlain{Name: "Simples"})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	things := b.Model(&trailThing{}).URIName("things")
	things.Editing("Name")
	things.Detailing("Name")
	plain := b.Model(&trailPlain{}).URIName("plain")
	plain.Editing("Name")
	own := b.Model(&trailOwnListing{}).URIName("own")
	own.Listing().PageFunc(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("monitor")
		return
	})
	pages := b.PagesRegistrator()
	report := pages.New(presets.HttpPage("/report").TitleFunc(func(context.Context) string { return "Relatório" }))
	report.Layout(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = web.Portal(h.Text("nav")).Name(presets.PortalsOf(ctx).New("nav"))
		return
	})
	report.SubPage("/day").Layout(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("dia")
		return
	}).Build()
	report.Build()
	raw := pages.New(presets.HttpPage("/raw").TitleFunc(func(context.Context) string { return "Cru" }))
	raw.Raw(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("raw")
		return
	})
	raw.SubPage("/in").Layout(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("dentro")
		return
	}).Build()
	raw.Build()
	off := pages.New(presets.HttpPage("/off").TitleFunc(func(context.Context) string { return "Fora" }))
	off.Layout(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("off")
		return
	}).Dialog(false)
	off.SubPage("/in").Layout(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		r.Body = h.Text("dentro")
		return
	}).Build()
	off.Build()
	b.Build()

	get := func(uri string) string {
		t.Helper()
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("GET", uri, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %.300s", uri, w.Code, w.Body.String())
		}
		return unescaped(w.Body.String())
	}

	// the form of a record: the record, its detail's dialog with Ctrl (a
	// plain click goes to it); the listing, its dialog; the form itself, Edit
	page := get("/admin/things/1/edit")
	rec := crumbOf(page, "/admin/things/1")
	if !strings.Contains(rec, "@click.ctrl.exact.prevent=") || !strings.Contains(rec, "@click.meta.exact.prevent=") ||
		strings.Contains(rec, "@click.exact.prevent=") || !strings.Contains(rec, actions.Detailing) ||
		!strings.Contains(rec, `query("overlay", "Dialog")`) || !strings.Contains(rec, `query("target_portal", "`+actions.Dialog.PortalName()+`")`) {
		t.Errorf("the record: %q", rec)
	}
	if l := crumbOf(page, "/admin/things"); !strings.Contains(l, actions.OpenListingDialog) {
		t.Errorf("the listing: %q", l)
	}
	if !regexp.MustCompile(`rvq-breadcrumbs__current[^>]*>\s*<span v-pre>Edit</span>`).MatchString(page) {
		t.Errorf("the form itself not Edit: %.400s", page[strings.Index(page, "rvq-breadcrumbs__current"):])
	}
	// the form of a new one: the listing, then New — Nova of a feminine
	// model
	page = get("/admin/things/new")
	if l := crumbOf(page, "/admin/things"); !strings.Contains(l, actions.OpenListingDialog) ||
		!regexp.MustCompile(`rvq-breadcrumbs__current[^>]*>\s*<span v-pre>New</span>`).MatchString(page) {
		t.Errorf("the form of a new one: %q", l)
	}
	if pt := presets.Messages_pt_BR; pt.NewLabel(true) != "Nova" || pt.NewLabel(false) != "Novo" {
		t.Errorf("NewLabel: %q, %q", pt.NewLabel(true), pt.NewLabel(false))
	}
	// of no detail: the record as text
	page = get("/admin/plain/1/edit")
	if crumbOf(page, "/admin/plain/1") != "" || !strings.Contains(page, "<span class='rvq-breadcrumbs__group'><span v-pre>Trail Plain#1</span>") {
		t.Errorf("a record of no detail: %q", crumbOf(page, "/admin/plain/1"))
	}
	// a listing of a page of its own: an iframe
	if c := crumbOf(get("/admin/own/new"), "/admin/own"); !strings.Contains(c, "vars.presetsFrame") {
		t.Errorf("a listing of a page of its own: %q", c)
	}

	// the pages above: of a layout, its dialog; Raw, Dialog(false): an iframe
	if c := crumbOf(get("/admin/report/day"), "/admin/report"); !strings.Contains(c, actions.PageDialog) ||
		!strings.Contains(c, presets.PageDialogPortalName) {
		t.Errorf("a page of a layout: %q", c)
	}
	for _, p := range []string{"/admin/raw", "/admin/off"} {
		if c := crumbOf(get(p+"/in"), p); !strings.Contains(c, "vars.presetsFrame = {show: true, src: \""+p+"\"") {
			t.Errorf("%s: not an iframe: %q", p, c)
		}
	}
	// the layout has the dialog of an iframe and the portal of a page's
	if page := get("/admin/report"); !strings.Contains(page, `data-presets-frame-dialog`) ||
		!strings.Contains(page, `name='`+presets.PageDialogPortalName+`'`) {
		t.Error("the layout has no dialog of an iframe, no portal of a page's dialog")
	}
	// the page of its own: its portal's name as ever
	if page := get("/admin/report"); !strings.Contains(page, `name='nav'`) {
		t.Error("the page's portal not its name")
	}

	// the dialog of a page: the content in <target>--page, its base; its
	// portals nested in it; its events to it with the base; its reload the
	// dialog again
	mb := multipartestutils.NewMultipartBuilder().PageURL("/admin/report?x=1").EventFunc(actions.PageDialog).
		AddField(presets.ParamTargetPortal, presets.PageDialogPortalName)
	w := httptest.NewRecorder()
	b.ServeHTTP(w, mb.BuildEventFuncRequest())
	body := unescaped(w.Body.String())
	base := presets.PageDialogPortalName + "--page"
	for _, want := range []string{
		`"name":"` + presets.PageDialogPortalName + `"`,
		`name='` + base + `'`,
		`name='` + base + `--nav'`,
		`<go-plaid-event-base url='/admin/report?x=1'`,
		`:query='{"portal_id":"` + base + `"}'`,
		`reload-event='` + actions.PageDialog + `'`,
		`Relatório`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the dialog of the page: no %q in %.900s", want, body)
		}
	}
	if strings.Contains(body, "rvq-page-header") {
		t.Error("the dialog of the page drew the layout")
	}
}
