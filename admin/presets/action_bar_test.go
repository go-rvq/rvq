package presets_test

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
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

type barThing struct {
	ID   uint
	Name string
}

// The actions of the page, of the top bar and of a form in a drawer: each a
// row that does not cut them (vx-action-bar) — the new record, the save never
// in its menu (pinned).
func TestActionBars(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&barThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Model(&barThing{}).URIName("things").Editing("Name")
	b.Build()
	// the page goes as JSON: its HTML escaped (again in a script, in a portal)
	unescape := func(w *httptest.ResponseRecorder) string {
		s := w.Body.String()
		for range 4 {
			s = strings.NewReplacer("\\\\", "\\", "\\u003c", "<", "\\u003e", ">", "\\u0026", "&", "\\\"", "\"",
				"&#39;", "'", "\\n", " ", "\\t", " ").Replace(s)
		}
		return s
	}

	w := httptest.NewRecorder()
	b.ServeHTTP(w, httptest.NewRequest("GET", "/admin/things", nil))
	page := unescape(w)
	for _, want := range []string{
		`<vx-action-bar more-label='More actions' class='rvq-page-header__actions'`,
		`<vx-action-bar more-label='More actions' class='rvq-app-bar__user'`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has not %s", want)
		}
	}
	if !regexp.MustCompile(`<vx-action-bar-item :pinned='true'[^>]*>\s*<v-btn[^>]*data-event='new'`).MatchString(page) {
		i := strings.Index(page, "data-event='new'")
		t.Errorf("the new record is not pinned in the bar of the page: %q", page[max(i-300, 0):max(i, 0)])
	}

	r := multipartestutils.NewMultipartBuilder().PageURL("/admin/things").EventFunc(actions.New).
		AddField(presets.ParamOverlay, string(actions.RightDrawer)).BuildEventFuncRequest()
	w = httptest.NewRecorder()
	b.ServeHTTP(w, r)
	var resp struct {
		UpdatePortals []struct{ Body string } `json:"updatePortals"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || len(resp.UpdatePortals) == 0 {
		t.Fatalf("the form: %v %.200s", err, w.Body.String())
	}
	form := strings.ReplaceAll(resp.UpdatePortals[0].Body, "&#39;", "'")
	if !regexp.MustCompile(`<vx-action-bar[^>]*>\s*<vx-action-bar-item :pinned='true'`).MatchString(form) {
		i := strings.Index(form, "vx-action-bar")
		t.Errorf("the form in a drawer has not its save pinned in a bar: %.400s", form[max(i, 0):])
	}
}
