package presets_test

import (
	"encoding/json"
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

type continuedThing struct {
	ID   uint
	Name string
}

type lockedThing struct {
	ID   uint
	Name string
}

// "Save and keep editing" (SaveContinueBtn): beside the save of a new
// record's form only — not where its model is not edited —; the record
// made, its edit in the same place: in a drawer, the form of its edit in it
// (not closed), of the record as stored; on its page, the page of its edit;
// without it, the creation as ever (closed).
func TestSaveAndContinueEditing(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&continuedThing{}, &lockedThing{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Model(&continuedThing{}).URIName("things").Editing("Name")
	locked := b.Model(&lockedThing{}).URIName("locked")
	locked.Editing("Name")
	locked.SetEditingDisabled(true)
	b.Build()

	serve := func(uri, event string, fields ...string) string {
		t.Helper()
		mb := multipartestutils.NewMultipartBuilder().PageURL(uri).EventFunc(event)
		for i := 0; i+1 < len(fields); i += 2 {
			mb.AddField(fields[i], fields[i+1])
		}
		w := httptest.NewRecorder()
		b.ServeHTTP(w, mb.BuildEventFuncRequest())
		return w.Body.String()
	}
	const btn = actions.Create + "-continue"
	drawer := string(actions.RightDrawer)

	// the button: in the form of a new one, beside its save; not of a model
	// not edited, not in an edit
	if body := serve("/admin/things", actions.New, presets.ParamOverlay, drawer); !strings.Contains(body, btn) {
		t.Errorf("the new form has no button to keep editing")
	}
	if body := serve("/admin/locked", actions.New, presets.ParamOverlay, drawer); strings.Contains(body, btn) {
		t.Errorf("a model not edited offers to keep editing")
	}

	// in a drawer: its edit in it, not closed
	body := serve("/admin/things?"+presets.ParamContinue+"=1", actions.Create,
		"Name", "First", presets.ParamOverlay, drawer)
	var first continuedThing
	db.First(&first, "name = ?", "First")
	if first.ID == 0 {
		t.Fatalf("not created: %.300s", body)
	}
	if !strings.Contains(body, `closer.replaceUrl(\"/admin/things/`+jsonID(first.ID)+`/edit\")`) {
		t.Errorf("drawer: its address not its edit's: %.600s", body)
	}
	// saved: the guard of its form not holding a close for the new one's
	// values
	if !strings.Contains(body, "closer.saved()") {
		t.Errorf("drawer: its guard not told it was saved: %.600s", body)
	}
	if closes(body) || !strings.Contains(body, actions.Update) || strings.Contains(body, btn) {
		t.Errorf("drawer: not its edit in it (closed %v, update %v, the new's button %v): %.400s",
			closes(body), strings.Contains(body, actions.Update), strings.Contains(body, btn), body)
	}

	// in a dialog: the same
	body = serve("/admin/things?"+presets.ParamContinue+"=1", actions.Create,
		"Name", "Dialogued", presets.ParamOverlay, string(actions.Dialog))
	if closes(body) || !strings.Contains(body, actions.Update) {
		t.Errorf("dialog: not its edit in it: %.400s", body)
	}

	// on its page: the page of its edit
	body = serve("/admin/things/new?"+presets.ParamContinue+"=1", actions.Create, "Name", "Second")
	var second continuedThing
	db.First(&second, "name = ?", "Second")
	var r struct {
		PushState struct {
			URL string `json:"url"`
		} `json:"pushState"`
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatalf("%v: %.300s", err, body)
	}
	if want := "/admin/things/" + jsonID(second.ID) + "/edit"; second.ID == 0 || r.PushState.URL != want {
		t.Errorf("page: pushed %q, not %q", r.PushState.URL, want)
	}

	// without it: closed, as ever
	if body := serve("/admin/things", actions.Create, "Name", "Third", presets.ParamOverlay, drawer); !closes(body) {
		t.Errorf("a plain creation not closed: %.300s", body)
	}
}

// closes says the response closes the overlay it came from (its script:
// the drawer's own close button has one too, in its body).
func closes(body string) bool {
	var r struct {
		RunScript string `json:"runScript"`
	}
	_ = json.Unmarshal([]byte(body), &r)
	return strings.Contains(r.RunScript, "closer.show = false")
}

func jsonID(id uint) string {
	b, _ := json.Marshal(id)
	return string(b)
}
