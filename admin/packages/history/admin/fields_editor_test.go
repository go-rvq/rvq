package admin

import (
	"encoding/json"
	"html"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/fields/tiptap"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type editorDoc struct {
	ID      uint `gorm:"primarykey"`
	Body    string
	Title   string
	Tags    []string        `gorm:"serializer:json"`
	Options *browsedOptions `gorm:"serializer:json"`
}

// A rich text is compared in its editor, the current bound to the form when it
// is edited; a field with nothing on one side is one put in, or taken out — a
// struct whole, drawn as the detail does —, however its nothing is written.
func TestFieldsBrowserEditor(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&editorDoc{}).URIName("docs")
	mb.Editing("Body", "Title", "Tags", "Options")
	mb.Editing().Field("Options").Nested(presets.NestedStruct(b.Model(&browsedOptions{}), presets.NewFieldsBuilder(b).
		Model(&browsedOptions{}).Defaults(presets.NewFieldDefaults(presets.WRITE)).Only("Layout", "Wide")))
	tiptap.New().Model(mb).Fields("Body").Build(presets.EDIT)
	mh := New(db).Model(mb).HTMLFields("Body").Build()

	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs", nil)}
	side := func(label string, obj *editorDoc, tags string) compareSide {
		snap := map[string]json.RawMessage{"Tags": json.RawMessage(tags)}
		for k, v := range map[string]any{"Body": obj.Body, "Title": obj.Title, "Options": obj.Options} {
			snap[k], _ = json.Marshal(v)
		}
		return compareSide{label: label, obj: obj, snap: snap}
	}
	l := side("now", &editorDoc{ID: 1, Body: "<p>a {{x}}</p>", Title: "gone"}, "[]")
	r := side("then", &editorDoc{ID: 1, Body: "<p>b</p>", Options: &browsedOptions{Layout: "grid"}}, `["x"]`)
	c := &fieldsCompare{mh: mh, recordKey: "1", left: l, right: r, ctx: ctx, msgr: Messages_en_US}

	entries := c.entries([]string{"Body", "Title", "Tags", "Options"})
	status := map[string]string{}
	for _, e := range entries {
		status[e.field] = e.file.Status
		if e.field == "Options" {
			detail := h.MustString(e.view(viewDetail), ctx.R.Context())
			if !strings.Contains(detail, "grid") || !strings.Contains(detail, "data-diff-empty") {
				t.Errorf("the struct put in: %s", detail)
			}
		}
	}
	for f, want := range map[string]string{"Body": "M", "Title": "D", "Tags": "A", "Options": "A"} {
		if status[f] != want {
			t.Errorf("%s: %q, not %q", f, status[f], want)
		}
	}

	draw := func(edit bool) string {
		return html.UnescapeString(h.MustString(c.browser(entries, browserOptions{height: "1px", edit: edit}), web.ContextWithEventContext(ctx.R.Context(), ctx)))
	}
	out := draw(true)
	for _, want := range []string{"<vx-editor-compare", ":editable='true'", ":edited='form' name='edited.Body' kept='kept.Body'", "v-model='side.value'"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %s", want, out)
		}
	}
	if out = draw(false); !strings.Contains(out, "<vx-editor-compare") || strings.Contains(out, `form["edited.Body"]`) {
		t.Errorf("only compared, it is not edited: %s", out)
	}

	// edited a block a line, saved with no line of it
	raw, err := c.rawOf("Body", "<p>b</p>\n<pre>1\n2</pre>")
	if err != nil {
		t.Fatal(err)
	}
	var s string
	if json.Unmarshal(raw, &s); s != "<p>b</p><pre>1\n2</pre>" {
		t.Errorf("saved %q", s)
	}
}
