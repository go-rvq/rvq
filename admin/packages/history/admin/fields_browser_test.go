package admin

import (
	"context"
	"encoding/json"
	"html"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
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

type browsedOptions struct {
	Layout string
	Wide   bool
}

type browsedDoc struct {
	ID      uint `gorm:"primarykey"`
	Title   string
	Notes   string
	Kind    string
	Script  string
	Body    string
	Options browsedOptions `gorm:"serializer:json"`
	Config  map[string]any `gorm:"serializer:json"`
}

// The fields that changed, as the comparison and the preview of a revert
// browse them: a structured one a folder of what changed inside it, each
// drawn as the detail does — a code, as text.
func TestFieldsBrowser(t *testing.T) {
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
	mb.Editing("Title", "Notes", "Kind", "Script", "Body", "Options", "Config")
	mb.Editing().Field("Notes").ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
		return v.VTextarea().Attr(web.VField(field.FormKey, field.StringValue())...)
	})
	mb.Editing().Field("Kind").ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
		return v.VSelect().Items([]string{"a", "b"}).Attr(web.VField(field.FormKey, field.StringValue())...)
	})
	options := b.Model(&browsedOptions{})
	mb.Editing().Field("Options").Nested(presets.NestedStruct(options, presets.NewFieldsBuilder(b).
		Model(&browsedOptions{}).Defaults(presets.NewFieldDefaults(presets.WRITE)).Only("Layout", "Wide")))
	mb.Editing().Validators.AppendFunc(func(obj any, _ presets.FieldModeStack, _ *web.EventContext) (verr web.ValidationErrors) {
		if obj.(*browsedDoc).Script == "bad" {
			verr.FieldError("Script", "a bad script")
		}
		return
	})
	mh := New(db).Model(mb).HTMLFields("Body").FieldLanguage("Script", "gad").Build()

	put := func(obj *browsedDoc, id model.ID) {
		t.Helper()
		if err := mb.Editing().Saver(obj, id, &web.EventContext{R: httptest.NewRequest("POST", "/admin/docs", nil)}); err != nil {
			t.Fatal(err)
		}
	}
	obj := &browsedDoc{Title: "one {{evil}}", Notes: "a\nb", Kind: "a", Script: "a := 1", Body: "<p>one</p><p>same</p>",
		Options: browsedOptions{Layout: "list"}, Config: map[string]any{"page": map[string]any{"top": 1, "left": 2}, "a.b": 1}}
	put(obj, model.ID{})
	id := mb.MustRecordID(obj)
	obj.Notes, obj.Kind = "a\nc", "b"
	obj.Title, obj.Script, obj.Body = "two", "a := 2", "<p>two</p><p>same</p>"
	obj.Options = browsedOptions{Layout: "grid", Wide: true}
	obj.Config = map[string]any{"page": map[string]any{"top": 3, "left": 2}, "a.b": 1}
	put(obj, id)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 2 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	first := revs[0]
	if m, _ := fieldMap(&revs[0]); !strings.Contains(fieldValue(m, "Title"), "one") {
		first = revs[1]
	}
	request := func(q url.Values) *web.EventContext {
		q.Set("record", id.String())
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+q.Encode(), nil)
		return &web.EventContext{R: r.WithContext(context.WithValue(web.WithSkipFormSign(r.Context()), presets.ParentsModelIDKey, model.IDSlice{id}))}
	}

	ctx := request(url.Values{"hash": {first.Hash.String()}})
	c, entries, err := mh.revertCompare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*fieldEntry{}
	for _, e := range entries {
		got[e.file.Path] = e
	}
	for path, want := range map[string]struct{ field, start, language, old, new string }{
		"Title":           {"Title", viewText, "", "two", "one {{evil}}"},
		"Notes":           {"Notes", viewText, "", "a\nc", "a\nb"},
		"Kind":            {"Kind", viewDetail, "", "b", "a"},
		"Script":          {"Script", viewText, "gad", "a := 2", "a := 1"},
		"Body":            {"Body", viewDetail, "html", "<p>two</p>\n<p>same</p>", "<p>one</p>\n<p>same</p>"},
		"Options/Layout":  {"Options.Layout", viewText, "", "grid", "list"},
		"Options/Wide":    {"Options.Wide", viewDetail, "", "true", "false"},
		"Config/page/top": {"Config.page.top", viewText, "", "3", "1"},
	} {
		e := got[path]
		if e == nil {
			t.Errorf("no %s", path)
			continue
		}
		if e.field != want.field || e.start != want.start || e.file.Language != want.language || e.file.Old != want.old || e.file.New != want.new {
			t.Errorf("%s: %s %s %+v", path, e.field, e.start, e.file)
		}
		delete(got, path)
	}
	for path := range got {
		t.Errorf("not a change: %s", path)
	}
	out := h.MustString(c.browser(entries, browserOptions{height: "1px", edit: true}), web.ContextWithEventContext(ctx.R.Context(), ctx))
	for _, want := range []string{"<vx-diff-browser", "Current", "After the revert", "data-history-fields='8'", `"Options/Layout"`, ":edited='form'"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s", want)
		}
	}

	// compared with the current one: each field may be taken back, the code
	// by parts; a key of a map only with the map
	comp, err := mh.compareInner(id.String(), first.Hash, revs[0].Hash, ctx)
	if string(revs[0].Hash) == string(first.Hash) {
		comp, err = mh.compareInner(id.String(), first.Hash, revs[1].Hash, ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	out = h.MustString(comp, web.ContextWithEventContext(ctx.R.Context(), ctx))
	for _, want := range []string{
		`"Script":{"field":"Script","start":"text","views":["text","partial"],"revert":true}`,
		`"Config/page/top":{"field":"Config.page.top","start":"text","views":["text"],"revert":false}`,
		`"Title":{"field":"Title","start":"text","views":["text","partial"],"revert":true}`,
		`"Kind":{"field":"Kind","start":"detail","views":["detail","text","partial"],"revert":true}`,
		"old-label='Revision' new-label='Current'",
	} {
		if !strings.Contains(html.UnescapeString(out), want) {
			t.Errorf("no %s in %s", want, regexp.MustCompile(`"Script":\{[^}]*\}`).FindString(html.UnescapeString(out)))
		}
	}

	// the older on the left, whatever is asked first
	for _, two := range [][2]int{{0, 1}, {1, 0}} {
		comp, err := mh.compare(id.String(), revs[two[0]].Hash, revs[two[1]].Hash, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if out := h.MustString(comp, web.ContextWithEventContext(ctx.R.Context(), ctx)); !strings.Contains(out, "old-label='Revision' new-label='Current'") {
			t.Errorf("%v: the older is not on the left", two)
		}
	}

	// inverted: each side keeps its name
	latest := revs[0]
	if string(latest.Hash) == string(first.Hash) {
		latest = revs[1]
	}
	if comp, err = mh.compareInner(id.String(), latest.Hash, first.Hash, ctx); err != nil {
		t.Fatal(err)
	}
	if out := h.MustString(comp, web.ContextWithEventContext(ctx.R.Context(), ctx)); !strings.Contains(out, "old-label='Current' new-label='Revision'") {
		t.Error("inverted: the names do not follow their sides")
	}

	// the preview edited: what it says is what is saved — a text, a value
	// inside a struct, a key of a map —, the others as the revision has them
	edited := func(texts map[string]string) url.Values {
		q := url.Values{"hash": {first.Hash.String()}}
		for f, text := range texts {
			q.Set(editedPrefix+f, text)
		}
		return q
	}
	before := *obj
	for name, texts := range map[string]map[string]string{
		"a bad script": {"Script": "bad"}, "Options": {"Options.Wide": "maybe"}, "not in this revert": {"ID": "9"},
	} {
		if err := mh.applyRevert(request(edited(texts))); err == nil || !strings.Contains(err.Error()+h.MustString(validationAlertOf(err), context.Background()), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
	var stored browsedDoc
	if err := db.First(&stored, before.ID).Error; err != nil || stored.Title != "two" {
		t.Fatalf("refused, written: %+v %v", stored, err)
	}
	if err := mh.applyRevert(request(edited(map[string]string{
		"Script": "a := 1\r\nb := 3", "Options.Layout": "cards", "Config.page.top": "7",
	}))); err != nil {
		t.Fatal(err)
	}
	stored = browsedDoc{}
	if err := db.First(&stored, before.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Title != "one {{evil}}" || stored.Script != "a := 1\nb := 3" || stored.Options != (browsedOptions{Layout: "cards"}) ||
		!reflect.DeepEqual(stored.Config, map[string]any{"page": map[string]any{"top": 7.0, "left": 2.0}, "a.b": 1.0}) {
		t.Errorf("the proposal saved: %+v", stored)
	}
	*obj = before
	put(obj, id)

	// a change of an HTML taken from the record as it is; its view drawn again
	q := url.Values{"hash": {first.Hash.String()}, "view_field": {"Body"}, "take": {"0"}}
	r, err := mh.revertViewEvent(request(q))
	if err != nil || r.RunScript != `form["edited.Body"] = "\u003cp\u003etwo\u003c/p\u003e\n\u003cp\u003esame\u003c/p\u003e"` || len(r.UpdatePortals) == 0 {
		t.Errorf("a change taken: %q %v", r.RunScript, err)
	}

	// a field inside another taken back alone
	if err := mh.RevertField(obj, first.Hash, "Options.Layout", request(url.Values{})); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(obj.Options, browsedOptions{Layout: "list", Wide: true}) || obj.Title != "two" {
		t.Errorf("one field reverted: %+v", obj)
	}
}

func validationAlertOf(err error) h.HTMLComponent {
	verr, _ := err.(*web.ValidationErrors)
	if c := validationAlert(verr); c != nil {
		return c
	}
	return h.Text("")
}

// A value set inside a field versioned whole and by a field of it too.
func TestWithRaw(t *testing.T) {
	m := map[string]json.RawMessage{"A": json.RawMessage(`{"B":{"C":1,"D":2}}`), "A.B": json.RawMessage(`{"C":1,"D":2}`), "A.B.C": json.RawMessage(`1`), "X": json.RawMessage(`0`)}
	for _, c := range []struct{ f, value, want string }{
		{"A.B.C", `5`, `{"A":{"B":{"C":5,"D":2}},"A.B":{"C":5,"D":2},"A.B.C":5,"X":0}`},
		{"A.B", `{"C":7}`, `{"A":{"B":{"C":7}},"A.B":{"C":7},"A.B.C":7,"X":0}`},
		{"A.B.D", ``, `{"A":{"B":{"C":1}},"A.B":{"C":1},"A.B.C":1,"X":0}`},
		{"N.O", `1`, `{"A":{"B":{"C":1,"D":2}},"A.B":{"C":1,"D":2},"A.B.C":1,"N":{"O":1},"X":0}`},
	} {
		var value json.RawMessage
		if c.value != "" {
			value = json.RawMessage(c.value)
		}
		if got, _ := json.Marshal(withRaw(m, c.f, value)); string(got) != c.want {
			t.Errorf("%s: %s", c.f, got)
		}
	}
}

// None and an empty list are the same; none and a value are not.
func TestDiffers(t *testing.T) {
	c := &fieldsCompare{mh: &ModelHistory{}}
	for _, x := range []struct {
		l, r string
		want bool
	}{{`null`, `[]`, false}, {`{}`, `null`, false}, {`""`, `null`, false}, {`null`, `[1]`, true}, {`null`, `false`, true}, {`[]`, `0`, true}} {
		c.left.snap = map[string]json.RawMessage{"A.B": nil, "A": json.RawMessage(`{"B":` + x.l + `}`)}
		c.right.snap = map[string]json.RawMessage{"A": json.RawMessage(`{"B":` + x.r + `}`)}
		if got := c.differs("A.B"); got != x.want {
			t.Errorf("%s %s: %v", x.l, x.r, got)
		}
	}
}

func TestTakeHunk(t *testing.T) {
	l, r := "<p>a</p><p>b</p><p>c</p>", "<p>x</p><p>b</p><p>y</p>"
	for take, want := range map[string]string{"0": "<p>a</p><p>b</p><p>y</p>", "1": "<p>x</p><p>b</p><p>c</p>", "9": r} {
		if got := takeHunk(l, r, take); got != want {
			t.Errorf("%s: %s", take, got)
		}
	}
}
