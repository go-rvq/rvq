package integration_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	. "github.com/go-rvq/rvq/admin/presets/integration"
	"github.com/go-rvq/rvq/web/multipartestutils"
)

// A list nested in a detail is read only, whatever draws it: the items, and
// nothing that adds, deletes or sorts them. Its form still has them.
func TestListEditorInDetailIsReadOnly(t *testing.T) {
	for name, cb := range map[string]func() presets.ListEditorComponentBuilder{
		"table": func() presets.ListEditorComponentBuilder { return presets.NewListEditorTableBuilder() },
		"list":  func() presets.ListEditorComponentBuilder { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			db, err := NewDB()
			if err != nil {
				t.Fatal(err)
			}
			if err = db.Create(&Product{ID: 1, Name: "P1", Items: []*Item{
				{ID: 1, ProductID: 1, Label: "first item"}, {ID: 2, ProductID: 1, Label: "second item", Pos: 1},
			}}).Error; err != nil {
				t.Fatal(err)
			}
			p := NewApp(db)
			p.DataOperator(gorm2op.DataOperator(db))
			mb := p.GetModel(&Product{})
			item := presets.NewModelBuilder(p, &Item{}, presets.ModelWithID("detail-item"))
			n := presets.NestedSlice(item, &item.Detailing("Label").FieldsBuilder)
			if c := cb(); c != nil {
				n.SetComponentBuilder(c)
			}
			mb.Detailing("Name", ItemsField).Field(ItemsField).Nested(n)

			get := func(uri string) string {
				w := httptest.NewRecorder()
				p.ServeHTTP(w, httptest.NewRequest("GET", uri, nil))
				return w.Body.String()
			}
			edits := []string{"mdi-delete-outline", "$listEditorAddItems =", actions.AddRowEvent, actions.SortEvent, presets.ListEditorPresentField}
			body := get("/admin/" + ProductURI + "/1")
			for _, want := range []string{"first item", "second item", "v-label theme--light text-caption"} {
				if !strings.Contains(body, want) {
					t.Errorf("the detail without %q", want)
				}
			}
			for _, not := range edits {
				if strings.Contains(body, not) {
					t.Errorf("the detail edits its list: %q", not)
				}
			}
			if body = get("/admin/" + ProductURI + "/1/edit"); !strings.Contains(body, "mdi-delete") {
				t.Error("the form without the delete of an item")
			}
		})
	}
}

// A list read only by hand in the form (SetReadOnly): nothing edits it, nothing
// of it is posted, and the save of the record leaves it as it was.
func TestListEditorSetReadOnly(t *testing.T) {
	db, err := NewDB()
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&Product{ID: 1, Name: "P1", Items: []*Item{
		{ID: 1, ProductID: 1, Label: "first item"}, {ID: 2, ProductID: 1, Label: "second item", Pos: 1},
	}}).Error; err != nil {
		t.Fatal(err)
	}
	p := NewApp(db)
	mb := p.GetModel(&Product{})
	item := presets.NewModelBuilder(p, &Item{}, presets.ModelWithID("read-only-item"))
	mb.Editing().Field(ItemsField).Nested(presets.NestedSlice(item, &item.Editing("Label").FieldsBuilder).
		SetComponentBuilder(presets.NewListEditorTableBuilder()).
		WithEditor(func(e *presets.ListEditorBuilder) { e.SetReadOnly(true) }))

	w := httptest.NewRecorder()
	p.ServeHTTP(w, httptest.NewRequest("GET", "/admin/"+ProductURI+"/1/edit", nil))
	body := w.Body.String()
	if !strings.Contains(body, "first item") || !has(body, `form\[.{1,20}Items\[0\]\.Label(?s:.{1,300}):disabled='true'`) {
		t.Error("the items not shown, their fields read only")
	}
	for _, not := range []string{"mdi-delete-outline", "$listEditorAddItems =", actions.SortEvent, presets.ListEditorPresentField} {
		if strings.Contains(body, not) {
			t.Errorf("the list is edited: %q", not)
		}
	}

	w = httptest.NewRecorder()
	p.ServeHTTP(w, multipartestutils.NewMultipartBuilder().
		PageURL("/admin/"+ProductURI).
		EventFunc(actions.Update).
		Query(presets.ParamID, "1").
		AddField("Name", "P2").
		AddField(presets.RecordStampFormKey, stampOf(t, body)).
		BuildEventFuncRequest())
	var got Product
	if err = db.Preload(ItemsField).First(&got, 1).Error; err != nil {
		t.Fatal(err)
	}
	if got.Name != "P2" || len(got.Items) != 2 {
		t.Errorf("saved %q with %d items: %.1500s", got.Name, len(got.Items), w.Body.String())
	}
}
