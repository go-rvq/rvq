package admin

import (
	"encoding/json"
	"reflect"
	"testing"

	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/thirdpart/gorm/datatypes"
)

func snapOf(t *testing.T, s string) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// The paths below a field that changed: an object's keys, an object in it by
// its own; a list, a text, whole; none when the field is no object.
func TestChangedPaths(t *testing.T) {
	a := snapOf(t, `{"Settings": {"page": {"paper": "a5", "margins": {"top": 20, "inner": 20}}, "toc": {"show": true}, "tags": [1]}, "Title": "x"}`)
	b := snapOf(t, `{"Settings": {"page": {"paper": "a5", "margins": {"top": 25, "inner": 20}}, "toc": {"show": true}, "tags": [1, 2]}, "Title": "y"}`)
	got := changedPaths("Settings", b, a)
	want := []string{"Settings.page", "Settings.page.margins", "Settings.page.margins.top", "Settings.tags"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := changedPaths("Title", b, a); got != nil {
		t.Errorf("a text: %v", got)
	}
}

// A revision changed a path if it recorded it or a path below it; one that
// recorded the field alone (before the paths below were) is shown for any
// path of it; one with paths below that are not it, not.
func TestRevisionChangedPaths(t *testing.T) {
	rev := func(cf ...string) *histmodels.Revision {
		return &histmodels.Revision{ChangedFields: datatypes.NewJSONType(cf)}
	}
	paths := rev("Title", "Settings", "Settings.page", "Settings.page.margins", "Settings.page.margins.top")
	for field, want := range map[string]bool{
		"Settings": true, "Settings.page": true, "Settings.page.margins.top": true,
		"Settings.page.margins.inner": false, "Settings.toc": false, "Title": true, "Body": false,
	} {
		if got := revisionChanged(paths, field); got != want {
			t.Errorf("%s: %v, want %v", field, got, want)
		}
	}
	// an object added whole: the paths in it changed
	added := rev("Settings", "Settings.page", "Settings.page.margins", "Settings.page.sides")
	if !revisionChanged(added, "Settings.page.margins.top") || revisionChanged(added, "Settings.toc.depth") {
		t.Error("a path in an object added whole")
	}
	if !revisionChanged(rev("Settings"), "Settings.page.margins.top") {
		t.Error("a revision of the field alone hidden")
	}
	if !revisionChanged(&histmodels.Revision{}, "Settings") {
		t.Error("a legacy revision hidden")
	}
}
