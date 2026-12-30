package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type editLook struct {
	Color string
	Line  bool
}

type editDoc struct {
	ID    uint `gorm:"primarykey"`
	Title string
	Count int
	Look  editLook `gorm:"serializer:json"`
}

// The side after a revert is edited by the input of each field: the form's, its
// text made by its setter; a part of a field, by what it is; one given.
func TestFieldEdit(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&editDoc{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&editDoc{}).URIName("docs")
	mb.Editing("Title", "Count", "Look")
	mb.Editing().Field("Look").PathOpener(func(field *presets.FieldContext, _ *web.EventContext) *presets.PathNode {
		look := field.Obj.(*editDoc).Look
		return &presets.PathNode{Kind: presets.PathStruct, Open: func(name string) *presets.PathNode {
			switch name {
			case "Line":
				return &presets.PathNode{Label: "Linha", Value: look.Line}
			case "Color":
				return &presets.PathNode{Label: "Cor", Value: look.Color,
					Detail: func() h.HTMLComponent {
						if look.Color == "red" {
							return h.Div(h.Text("Vermelho"))
						}
						return nil
					},
					Editor: func(bind string) h.HTMLComponent { return v.VSelect().Attr("v-model", bind) },
				}
			}
			return nil
		}}
	}).ComponentFunc(func(*presets.FieldContext, *web.EventContext) h.HTMLComponent { return h.Div(h.Text("whole")) })
	mh := New(db).Model(mb).Build()

	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs", nil)}
	side := func(label string, obj *editDoc) compareSide {
		snap := map[string]json.RawMessage{}
		for k, v := range map[string]any{"Title": obj.Title, "Count": obj.Count, "Look": obj.Look} {
			snap[k], _ = json.Marshal(v)
		}
		return compareSide{label: label, obj: obj, snap: snap}
	}
	c := &fieldsCompare{mh: mh, recordKey: "1", ctx: ctx, msgr: Messages_en_US,
		left:  side("now", &editDoc{ID: 1, Title: "a", Count: 1, Look: editLook{Color: "red"}}),
		right: side("then", &editDoc{ID: 1, Title: "b", Count: 2, Look: editLook{Line: true}})}

	draw := func(f string) string {
		comp := c.fieldEdit(f)
		if comp == nil {
			return ""
		}
		return html.UnescapeString(h.MustString(comp, web.ContextWithEventContext(ctx.R.Context(), ctx)))
	}
	for f, wants := range map[string][]string{
		"Title":      {"<vx-field-edit", `form["Title"]`, "pending.Title", "edited.Title", ":text='true'"},
		"Count":      {"pending.Count", ":text='false'"},
		"Look.Line":  {"<v-switch", "field.value"},
		"Look.Color": {"<v-select", "Vermelho", "field.value"},
	} {
		out := draw(f)
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in %s", f, want, out)
			}
		}
	}
	if e := c.entry("Look.Color"); !e.has(viewDetail) || !strings.Contains(h.MustString(e.view(viewDetail), ctx.R.Context()), "Vermelho") {
		t.Error("a part of a field is not said in words")
	}
	if out := draw("Look"); out != "" {
		t.Errorf("a struct whole has no input: %s", out)
	}

	// the text its setter makes, the record compared as it was
	if got, err := c.formText("Count", `{"Count":"7","Title":"other"}`, nil); err != nil || got != "7" {
		t.Errorf("Count: %q, %v", got, err)
	}
	if got, err := c.formText("Title", `{"Title":"x"}`, map[string]string{"Count": "9"}); err != nil || got != "x" {
		t.Errorf("Title: %q, %v", got, err)
	}
	if o := c.right.obj.(*editDoc); o.Count != 2 || o.Title != "b" {
		t.Errorf("the record compared was written: %+v", o)
	}
	if _, err := c.formText("Look[0]", `{"Look[0]":"x"}`, nil); err == nil {
		t.Error("a field not edited was read")
	}

	mb.Diffing().Reverting().Field("Title").ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
		return h.Div().Attr("data-given", field.Diff.Key+" "+field.Diff.Old.Text+" "+field.Diff.Current.Text)
	})
	if out := draw("Title"); !strings.Contains(out, "data-given='edited.Title a b'") || strings.Contains(out, "pending.Title") {
		t.Errorf("the input given: %s", out)
	}
}

// A value edited by its input is saved: one inside a field restored whole as
// its editor reads it, one of the form not yet read by its setter; what else a
// whole field holds is not written in parts.
func TestFieldEditSaved(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&browsedDoc{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&browsedDoc{}).URIName("docs")
	mb.Editing("Title", "Config")
	mb.Editing().Field("Config").ComponentFunc(func(*presets.FieldContext, *web.EventContext) h.HTMLComponent { return nil }).
		PathOpener(func(field *presets.FieldContext, _ *web.EventContext) *presets.PathNode {
			return &presets.PathNode{Kind: presets.PathStruct, Open: func(name string) *presets.PathNode {
				return &presets.PathNode{Value: field.Obj.(*browsedDoc).Config[name],
					Editor: func(string) h.HTMLComponent { return h.Div().Attr("data-path", name) },
					Read: func(value any) (any, error) {
						n, err := strconv.Atoi(fmt.Sprint(value))
						if err != nil {
							return nil, errors.New("not a number")
						}
						return n, nil
					}}
			}}
		})
	mh := New(db).Model(mb).Fields("Title", "Script", "Config").WholeFields("Script", "Config").Build()
	save := func(obj *browsedDoc, id model.ID) {
		t.Helper()
		if err := mb.Editing().Saver(obj, id, revertCtx()); err != nil {
			t.Fatal(err)
		}
	}
	obj := &browsedDoc{Title: "one", Script: "a", Config: map[string]any{"top": 1, "left": 2}}
	save(obj, model.ID{})
	id := mb.MustRecordID(obj)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 1 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	obj.Title, obj.Script, obj.Config = "two", "b", map[string]any{"top": 3, "left": 4}
	save(obj, id)

	apply := func(values url.Values) error {
		values.Set("hash", revs[0].Hash.String())
		values.Set("record", id.String())
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+values.Encode(), nil)
		return mh.applyRevert(&web.EventContext{R: r.WithContext(context.WithValue(web.WithSkipFormSign(r.Context()), presets.ParentsModelIDKey, model.IDSlice{id}))})
	}
	for name, values := range map[string]url.Values{
		"what its editor does not read": {"edited.Config.top": {`"x"`}},
		"a whole field with no input":   {"edited.Script": {"c"}},
		"a whole field, all of it":      {"edited.Config": {"{}"}},
	} {
		if err := apply(values); err == nil {
			t.Errorf("%s: saved", name)
		}
	}
	if err := apply(url.Values{"edited.Config.top": {`"7"`}, "pending.Title": {`{"Title":"typed","Script":"no"}`}}); err != nil {
		t.Fatal(err)
	}
	var got browsedDoc
	if err := db.First(&got, obj.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Title != "typed" || got.Script != "a" || !reflect.DeepEqual(got.Config, map[string]any{"top": 7.0, "left": 2.0}) {
		t.Errorf("saved: %+v", got)
	}

	// one of them alone: the others of the same field as they are, one the
	// revision does not say taken out
	for field, want := range map[string]map[string]any{
		"Config.top":   {"top": 1.0, "left": 4.0, "extra": 5.0},
		"Config.extra": {"top": 3.0, "left": 4.0},
	} {
		obj.Title, obj.Config = "three", map[string]any{"top": 3, "left": 4, "extra": 5}
		save(obj, id)
		if err := apply(url.Values{"field": {field}}); err != nil {
			t.Fatal(err)
		}
		got = browsedDoc{}
		if err := db.First(&got, obj.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.Title != "three" || !reflect.DeepEqual(got.Config, want) {
			t.Errorf("%s alone: %+v", field, got)
		}
	}
}

// A record with nothing starts its form as an empty one, and is absent still.
func TestFieldStart(t *testing.T) {
	c := &fieldsCompare{roots: map[string]*presets.PathNode{}}
	for shown, want := range map[string][2]string{`{}`: {"{}", ""}, `[]`: {"[]", ""}, `null`: {"", ""}, `{"a":1}`: {`{"a":1}`, `{"a":1}`}} {
		node := &presets.PathNode{Shown: func() any { return json.RawMessage(shown) }, Editor: func(string) h.HTMLComponent { return nil }}
		side := compareSide{obj: &editDoc{}}
		c.mh = New(nil).Model(presets.New(i18n.New()).Model(&editDoc{}))
		c.roots = map[string]*presets.PathNode{
			fmt.Sprintf("%p|%d|%d", side.obj, presets.EDIT, 0): {Open: func(string) *presets.PathNode { return node }},
		}
		if got := [2]string{c.start(side, "Look"), c.shown(side, "Look")}; got != want {
			t.Errorf("%s: %q, want %q", shown, got, want)
		}
	}
}
