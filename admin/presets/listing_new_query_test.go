package presets_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type placedThing struct {
	ID   uint
	Name string
}

// The New of a listing carries the keys of its query it is told
// (NewCarriesQuery) — to its form, whose save carries them —; the others
// not.
func TestNewCarriesQuery(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&placedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&placedThing{}).URIName("things")
	mb.Editing("Name")
	mb.Listing().NewCarriesQuery("dir")
	b.Build()

	w := httptest.NewRecorder()
	b.ServeHTTP(w, httptest.NewRequest("GET", "/admin/things?dir=d42&keyword=x", nil))
	body := w.Body.String()
	if !strings.Contains(body, `"dir","d42"`) && !strings.Contains(body, `&#34;dir&#34;,&#34;d42&#34;`) && !strings.Contains(body, "dir=d42") {
		t.Fatalf("the New load does not carry dir")
	}
	// its form's save carries it on
	r := multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New).Query("dir", "d42").
		AddField(presets.ParamOverlay, string(actions.RightDrawer)).
		BuildEventFuncRequest()
	w = httptest.NewRecorder()
	b.ServeHTTP(w, r)
	if s := w.Body.String(); !strings.Contains(s, actions.Create) || !strings.Contains(s, "d42") {
		t.Error("the form of the New: no dir in its save")
	}
}

// What the menu of a row opens is drawn in a portal of the listing: a form
// saved there, of any model, loads the listing again.
func TestRowPortalReloadsListing(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&placedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Model(&placedThing{}).URIName("things")
	b.Build()
	w := httptest.NewRecorder()
	b.ServeHTTP(w, httptest.NewRequest("GET", "/admin/things", nil))
	body := w.Body.String()
	i := strings.Index(body, `--listing--Temp`)
	if i < 0 {
		t.Fatal("no portal of the rows")
	}
	tag := body[strings.LastIndex(body[:i], "<"):]
	if tag = tag[:strings.Index(tag, "</")]; !strings.Contains(tag, "onSaveCallbacks") || !strings.Contains(tag, "presetsListing?.loader?.go()") {
		t.Errorf("saved there, the listing is not loaded again: %s", tag)
	}
}
