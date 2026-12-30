package admin

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
)

// A revision from before the record inside was made: it is compared field by
// field with the one there is now, and the revert to it takes what is said
// there — the record inside, others linked to it, is kept.
func TestRevertBeforeOwnRecord(t *testing.T) {
	doc := &onlyKeyDoc{Title: "t1"}
	g := openGuard(t, doc, func(b *presets.Builder, mb *presets.ModelBuilder) {
		in := b.Model(&onlyKeyConf{})
		mb.Editing("Title", "Conf")
		mb.Editing().Field("Conf").Nested(presets.NestedStruct(in,
			presets.NewFieldsBuilder(b).Model(&onlyKeyConf{}).Defaults(presets.NewFieldDefaults(presets.WRITE)).Only("Mode", "On")))
	}, func() { *doc = onlyKeyDoc{ID: doc.ID, Title: "t1"} })

	c, _, err := g.mh.revertCompare(g.ctx(nil))
	if err != nil {
		t.Fatal(err)
	}
	now := onlyKeyDoc{ID: doc.ID, Title: "t2", Conf: &onlyKeyConf{ID: 7, Mode: "all", On: true}}
	left := map[string]json.RawMessage{}
	raw, _ := json.Marshal(now)
	_ = json.Unmarshal(raw, &left)
	target := &onlyKeyDoc{ID: doc.ID, Title: "t1"}
	snap := map[string]json.RawMessage{"Title": json.RawMessage(`"t1"`), "Conf": json.RawMessage("null")}
	if err = g.mh.fillOwned(target, snap, left); err != nil {
		t.Fatal(err)
	}
	if target.Conf == nil || *target.Conf != (onlyKeyConf{ID: 7}) {
		t.Fatalf("the record inside: %+v", target.Conf)
	}
	c.left.obj, c.left.snap, c.right.obj, c.right.snap = &now, left, target, snap
	var got []string
	for _, e := range c.entries([]string{"Title", "Conf"}) {
		got = append(got, e.field)
	}
	slices.Sort(got)
	if want := []string{"Conf.Mode", "Conf.On", "Title"}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}

	// none in the other either, or not kept by the revision: as they are
	for _, m := range []map[string]json.RawMessage{{"Conf": json.RawMessage("null")}, {}} {
		before := string(m["Conf"])
		if err = g.mh.fillOwned(nil, m, map[string]json.RawMessage{"Conf": json.RawMessage("null")}); err != nil || string(m["Conf"]) != before {
			t.Errorf("%s, was %q (%v)", m["Conf"], before, err)
		}
	}
}
