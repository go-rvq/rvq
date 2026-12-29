package presets_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type eventsParent struct {
	ID uint
}

type eventsChild struct {
	ID             uint
	EventsParentID uint
}

// An event of a child model runs with the IDs of its parents, of the path —
// the hrefs it makes have them, not {parent_0_id} —, even when it is
// registered before the model is made a child.
func TestChildEventHasParentsID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&eventsParent{}, &eventsChild{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&eventsParent{ID: 7})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	parent := b.Model(&eventsParent{}).URIName("parents")
	child := presets.NewModelBuilder(b, &eventsChild{}).URIName("children")
	var href string
	child.RegisterEventFunc("child_href", func(ctx *web.EventContext) (r web.EventResponse, err error) {
		href = child.Info().ListingHrefCtx(ctx)
		return
	})
	parent.AddChild(child)
	b.Build()
	w := httptest.NewRecorder()
	b.ServeHTTP(w, httptest.NewRequest("POST", "/admin/parents/7/children?__execute_event__=child_href", nil))
	if href != "/admin/parents/7/children" {
		t.Errorf("the href of the event of a child: %q (status %d)", href, w.Code)
	}
}

// An event of the detailing runs with the record of its id, read by the
// detailing; none of an id not there.
func TestDetailingEvent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&eventsParent{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&eventsParent{ID: 7})
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	var got []uint
	b.Model(&eventsParent{}).URIName("parents").Detailing().
		RegisterEventFunc("detail_data", func(ctx *web.EventContext, obj any, mid model.ID, r *web.EventResponse) (h.HTMLComponent, error) {
			got = append(got, obj.(*eventsParent).ID)
			r.Data = "of " + mid.String()
			return nil, nil
		})
	b.Build()
	call := func(id string) string {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("POST", "/admin/parents/"+id+"?__execute_event__=detail_data", nil))
		return w.Body.String()
	}
	if body := call("7"); !strings.Contains(body, `"data":"of 7"`) {
		t.Errorf("the data of the event: %s", body)
	}
	call("8")
	if len(got) != 1 || got[0] != 7 {
		t.Errorf("the records of the event: %v", got)
	}
}
