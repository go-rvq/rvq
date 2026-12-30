package admin

import (
	"context"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type refPlace struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

type refStyle struct {
	ID    uint `gorm:"primarykey"`
	Color string
	Size  int
}

type refDoc struct {
	ID      uint `gorm:"primarykey"`
	Title   string
	PlaceID *uint
	Place   *refPlace
	StyleID *uint
	Style   *refStyle
}

// A revert compares and saves the record loaded whole, as its form does: what
// did not change is not a change, a field inside a record it holds keeps the
// others of it, and a reference and its column say the same after it.
func TestRevertReferences(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&refPlace{}, &refStyle{}, &refDoc{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&refDoc{}).URIName("docs")
	mb.Editing("Title", "Place", "Style")
	mb.Editing().FetchFunc(func(obj any, id presets.ID, ctx *web.EventContext) error {
		return db.Preload("Place").Preload("Style").First(obj, id.Values[0]).Error
	})
	mh := New(db).Model(mb).Fields("Title", "Place", "Style").Build()
	a, z := &refPlace{Name: "a"}, &refPlace{Name: "z"}
	db.Create(a)
	db.Create(z)

	save := func(obj *refDoc, id model.ID) {
		t.Helper()
		if err := mb.Editing().Saver(obj, id, &web.EventContext{R: httptest.NewRequest("POST", "/admin/docs", nil)}); err != nil {
			t.Fatal(err)
		}
	}
	obj := &refDoc{Title: "one", Place: a, Style: &refStyle{Color: "red", Size: 1}}
	save(obj, model.ID{})
	id := mb.MustRecordID(obj)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 1 {
		t.Fatalf("the first revision: %d %v", len(revs), err)
	}
	first := revs[0].Hash
	load := func() *refDoc {
		t.Helper()
		out := &refDoc{}
		if err := db.Preload("Place").Preload("Style").First(out, obj.ID).Error; err != nil {
			t.Fatal(err)
		}
		return out
	}
	request := func(q url.Values) *web.EventContext {
		q.Set("record", id.String())
		q.Set("hash", first.String())
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+q.Encode(), nil)
		return &web.EventContext{R: r.WithContext(context.WithValue(web.WithSkipFormSign(r.Context()), presets.ParentsModelIDKey, model.IDSlice{id}))}
	}
	change := func() {
		t.Helper()
		doc := load()
		doc.Title, doc.Place, doc.PlaceID = "two", z, &z.ID
		doc.Style.Color, doc.Style.Size = "blue", 2
		if err := db.Save(doc.Style).Error; err != nil {
			t.Fatal(err)
		}
		save(doc, id)
	}

	// only the title differs: no reference is a change
	doc := load()
	doc.Title = "two"
	save(doc, id)
	_, entries, err := mh.revertCompare(request(url.Values{}))
	if err != nil || len(entries) != 1 || entries[0].field != "Title" {
		for _, e := range entries {
			t.Logf("%s: %q %q", e.field, e.file.Old, e.file.New)
		}
		t.Fatalf("the changes: %d %v", len(entries), err)
	}

	// the reference restored: its column too
	change()
	if err := mh.applyRevert(request(url.Values{"field": {"Place"}})); err != nil {
		t.Fatal(err)
	}
	if doc = load(); doc.Place == nil || doc.Place.Name != "a" || *doc.PlaceID != a.ID || doc.Title != "two" || doc.Style.Color != "blue" {
		t.Errorf("the reference: %+v %+v", doc, doc.Place)
	}

	// the record edited in the preview: the reference is restored with it
	change()
	if err := mh.applyRevert(request(url.Values{editedPrefix + "Title": {"three"}})); err != nil {
		t.Fatal(err)
	}
	if doc = load(); doc.Title != "three" || doc.Place.Name != "a" || *doc.PlaceID != a.ID {
		t.Errorf("edited: %+v %+v", doc, doc.Place)
	}

	// no record chosen in the revision: none after
	doc = load()
	doc.Place, doc.PlaceID = nil, nil
	if err := mh.syncReferences(doc, []string{"Place"}); err != nil || doc.PlaceID != nil {
		t.Errorf("none chosen: %v %v", doc.PlaceID, err)
	}
	doc = load()
	doc.PlaceID = &z.ID
	if err := mh.syncReferences(doc, []string{"PlaceID"}); err != nil || doc.Place != nil {
		t.Errorf("the column restored: %+v %v", doc.Place, err)
	}
}
