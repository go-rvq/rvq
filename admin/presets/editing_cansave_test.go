package presets_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type savedElsewhere struct {
	ID   uint
	Name string
}

type savedHere struct {
	ID   uint
	Name string
}

// CanSaveFunc: the form of a mode it refuses (here the edit) has no Save —
// its fields still there; the hint in its place —, and the save sent anyway
// is refused, nothing written; the creation, which it allows, saves as ever.
// Refusing the creation (NEW) refuses its save too. Unset, nothing changes.
func TestEditingCanSaveFunc(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&savedElsewhere{}, &savedHere{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&savedElsewhere{Name: "First"})
	db.Create(&savedHere{Name: "Here"})

	allowNew := true
	const hint = "Saved by the table's Save page."
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	b.Model(&savedElsewhere{}).URIName("things").Editing("Name").
		CanSaveFunc(func(obj any, mode presets.FieldMode, ctx *web.EventContext) bool {
			return mode == presets.NEW && allowNew
		}).
		CanSaveHintFunc(func(obj any, mode presets.FieldMode, ctx *web.EventContext) string { return hint })
	b.Model(&savedHere{}).URIName("here").Editing("Name")
	b.Build()

	serve := func(uri, event string, fields ...string) string {
		t.Helper()
		mb := multipartestutils.NewMultipartBuilder().PageURL(uri).EventFunc(event)
		for i := 0; i+1 < len(fields); i += 2 {
			mb.AddField(fields[i], fields[i+1])
		}
		// the stamp of the edit (the optimistic lock) is not what this test is
		// about: a request of trusted code skips it
		r := mb.BuildEventFuncRequest()
		r = r.WithContext(web.WithSkipFormSign(r.Context()))
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w.Body.String()
	}
	drawer := string(actions.RightDrawer)
	save := func(event string) string { return fmt.Sprintf("data-event='%s'", event) }

	// the edit: its fields, no Save, the hint in its place
	edit := serve("/admin/things?"+presets.ParamID+"=1", actions.Edit, presets.ParamOverlay, drawer)
	if strings.Contains(edit, save(actions.Update)) {
		t.Errorf("the edit has a Save: %.400s", edit)
	}
	if !strings.Contains(edit, "First") || !strings.Contains(edit, "data-save-hint") || !strings.Contains(edit, "table") {
		t.Errorf("the edit lost its fields or has no hint: %.600s", edit)
	}
	// its save sent anyway: refused, with the hint, nothing written
	body := serve("/admin/things?"+presets.ParamID+"=1", actions.Update, "Name", "Changed", presets.ParamOverlay, drawer)
	var stored savedElsewhere
	db.First(&stored, 1)
	if stored.Name != "First" {
		t.Errorf("the refused update was written: %q", stored.Name)
	}
	if !strings.Contains(body, "table") {
		t.Errorf("the refusal does not say why: %.400s", body)
	}

	// the creation: its Save, and it saves
	if body := serve("/admin/things", actions.New, presets.ParamOverlay, drawer); !strings.Contains(body, save(actions.Create)) {
		t.Errorf("the new form has no Save: %.400s", body)
	}
	serve("/admin/things", actions.Create, "Name", "Second", presets.ParamOverlay, drawer)
	var n int64
	db.Model(&savedElsewhere{}).Where("name = ?", "Second").Count(&n)
	if n != 1 {
		t.Errorf("the creation allowed was not saved: %d", n)
	}

	// the creation refused: not saved either
	allowNew = false
	serve("/admin/things", actions.Create, "Name", "Third", presets.ParamOverlay, drawer)
	db.Model(&savedElsewhere{}).Where("name = ?", "Third").Count(&n)
	if n != 0 {
		t.Errorf("the creation refused was saved")
	}

	// unset: the Save and the save as ever
	if body := serve("/admin/here?"+presets.ParamID+"=1", actions.Edit, presets.ParamOverlay, drawer); !strings.Contains(body, save(actions.Update)) {
		t.Errorf("a model without CanSaveFunc lost its Save: %.400s", body)
	}
	serve("/admin/here?"+presets.ParamID+"=1", actions.Update, "Name", "Changed", presets.ParamOverlay, drawer)
	var here savedHere
	db.First(&here, 1)
	if here.Name != "Changed" {
		t.Errorf("a model without CanSaveFunc did not save: %q", here.Name)
	}
}
