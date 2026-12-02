package presets_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A guard of a model refuses its pages and their events, a record's too —
// added after the routes are mounted as well —; the other models as they
// were.
func TestModelGuard(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.AutoMigrate(&recFolder{})
	db.Create(&recFolder{ID: 1, Name: "F"})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	folders := b.Model(&recFolder{}).URIName("folders")
	folders.Detailing("Name")
	b.Build()
	refused := false
	folders.Guard(func(r *http.Request) error {
		if refused {
			return errors.New("no")
		}
		return nil
	})
	code := func(r *http.Request) int {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w.Code
	}
	get := func(uri string) int { return code(httptest.NewRequest("GET", uri, nil)) }
	if get("/admin/folders") != 200 || get("/admin/folders/1") != 200 {
		t.Fatal("not refused, not served")
	}
	refused = true
	for _, uri := range []string{"/admin/folders", "/admin/folders/1", "/admin/folders/1/edit"} {
		if c := get(uri); c != http.StatusNotFound {
			t.Errorf("%s: %d", uri, c)
		}
	}
	ev := multipartestutils.NewMultipartBuilder().PageURL("/admin/folders").EventFunc(actions.Edit).
		Query(presets.ParamID, "1").BuildEventFuncRequest()
	if c := code(ev); c != http.StatusNotFound {
		t.Errorf("an event: %d", c)
	}
}
