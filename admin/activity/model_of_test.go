package activity

import (
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/i18n"
)

type modelOfNote struct{ ID uint }

// The model a log names: by its type's name and its URI name; of the same
// type in two places, the one of the URI name; a name of no model, none.
func TestModelOf(t *testing.T) {
	pb := presets.New(i18n.New())
	a := pb.Model(&modelOfNote{}).URIName("notes")
	b := pb.Model(&modelOfNote{}, presets.ModelWithID("other_notes")).URIName("other-notes")
	if got := ModelOf(pb, "modelOfNote", "notes"); got != a {
		t.Errorf("notes: %v", got)
	}
	if got := ModelOf(pb, "modelOfNote", "other-notes"); got != b {
		t.Errorf("other-notes: %v", got)
	}
	if got := ModelOf(pb, "modelOfNote", "gone"); got != a {
		t.Errorf("a URI name gone: the first of the type, got %v", got)
	}
	if got := ModelOf(pb, "Nothing", "notes"); got != nil {
		t.Errorf("a type of no model: %v", got)
	}
}
