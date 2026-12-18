package presets_test

import (
	"fmt"
	"net/http/httptest"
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

type tabbedThing struct {
	ID         uint
	Name, Note string
}

// A form in tabs drawn again — a row added, an error — opens the tab it was
// on (the form key FieldsTabFormKey, set as the tab changes), not the first;
// none in the form, the first.
func TestFieldsTabsKeptByTheForm(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tabbedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Model(&tabbedThing{}).URIName("things").Editing(presets.NewFieldsTabs("abas",
		&presets.FieldsGroup{Name: "a", Items: presets.FieldsLayout{"Name"}},
		&presets.FieldsGroup{Name: "b", Items: presets.FieldsLayout{"Note"}},
	))
	b.Build()
	form := func(tab string) string {
		mb := multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New)
		if tab != "" {
			mb.AddField(presets.FieldsTabFormKey("abas"), tab)
		}
		w := httptest.NewRecorder()
		b.ServeHTTP(w, mb.BuildEventFuncRequest())
		return w.Body.String()
	}
	if body := form("b"); !strings.Contains(body, "{tab: 1, last: 1}") {
		t.Errorf("the tab of the form not open: %.300s", body)
	}
	body := form("")
	if !strings.Contains(body, "{tab: 0, last: 0}") {
		t.Errorf("no tab in the form, not the first: %.300s", body)
	}
	// the tab chosen goes with the form
	if !strings.Contains(body, presets.FieldsTabFormKey("abas")) {
		t.Error("the change of tab does not set the form")
	}
}

// The FieldContextFunc of a group (a tab): the handler of a field's name, the
// fallback for the others of it, none for a field out of it; a group in it
// has them too (its own first). FieldTab: the tab titled by the field's
// label (as the field translates it), the field drawn with none
// (HiddenLabel); a field's own hidden label (SetHiddenLabel) the context's.
func TestFieldsGroupFieldContextFunc(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tabbedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&tabbedThing{}).URIName("things")
	mark := func(m string) presets.FieldContextFunc {
		return func(fctx *presets.FieldContext) { fctx.Label = m + fctx.Label }
	}
	inner := presets.NewFieldsGroup("inner", "ID").FieldContextFunc("ID", mark("in:"))
	two := presets.NewFieldsGroup("two", "Note", inner).
		FieldContextFunc("Note", mark("name:")).
		FieldContextFallback(mark("fallback:"))
	mb.Editing(presets.NewFieldsTabs("abas", presets.FieldTab("Name").Icon("mdi-tag"), two))
	ed := mb.Editing()
	ed.Field("Name").SetI18nLabelString("Nome traduzido")
	for _, n := range []string{"Name", "Note", "ID"} {
		ed.Field(n).ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
			return h.Span("["+field.Label+"|"+field.InputLabel()+"]").Attr("data-label-of", field.Name)
		})
	}
	b.Build()
	w := httptest.NewRecorder()
	b.ServeHTTP(w, multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New).BuildEventFuncRequest())
	body := w.Body.String()
	for _, want := range []string{
		"Nome traduzido", "mdi-tag", // the tab of the field: its label translated, its icon
		"[|]",                   // the field of its tab: no label
		"[name:Note|name:Note]", // a handler of its name
	} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %.800s", want, body)
		}
	}
	if strings.Contains(body, "[Nome traduzido|") {
		t.Error("the field of its tab with its label")
	}
}

// FieldContext.HiddenLabel: of the field's builder (SetHiddenLabel) the
// context's, its label and its input label empty.
func TestFieldContextHiddenLabel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tabbedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&tabbedThing{}).URIName("things")
	ed := mb.Editing("Name")
	ed.Field("Name").SetHiddenLabel(true).ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
		return h.Span(fmt.Sprintf("[%v|%s|%s]", field.HiddenLabel, field.Label, field.InputLabel()))
	})
	b.Build()
	w := httptest.NewRecorder()
	b.ServeHTTP(w, multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New).BuildEventFuncRequest())
	if !strings.Contains(w.Body.String(), "[true||]") {
		t.Errorf("hidden label: %.600s", w.Body.String())
	}
}

// A tab of a click of its own (OnClick): drawn, its click the JavaScript
// given, no window of its own; choosing it chooses again the tab before it.
// Its click "": the tab as any.
func TestFieldsTabClick(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tabbedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	clicked := "openIt()"
	b.Model(&tabbedThing{}).URIName("things").Editing(presets.NewFieldsTabs("abas",
		&presets.FieldsGroup{Name: "a", Items: presets.FieldsLayout{"Name"}},
		presets.FieldTab("Note").OnClick(func(any, *web.EventContext) string { return clicked }),
	))
	b.Build()
	form := func() string {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New).BuildEventFuncRequest())
		return w.Body.String()
	}
	body := form()
	for _, want := range []string{"data-fields-tab-click", "openIt()", "[1].includes($event)", "locals.tab = locals.last"} {
		if !strings.Contains(body, want) {
			t.Errorf("the tab of a click: no %q", want)
		}
	}
	if strings.Count(body, "v-window-item ") != 1 {
		t.Errorf("the tab of a click with a window of its own: %d windows", strings.Count(body, "v-window-item "))
	}
	clicked = ""
	if body = form(); strings.Contains(body, "data-fields-tab-click") || strings.Count(body, "v-window-item ") != 2 {
		t.Error("a tab of no click: not as any")
	}
}
