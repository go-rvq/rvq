package admin

import (
	"html"
	"net/url"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

type unitDoc struct {
	ID    uint `gorm:"primarykey"`
	Title string
	Note  string
	Mode  string
	List  string
}

func openUnit(t *testing.T) (*guard, *unitDoc, url.Values) {
	d := &unitDoc{Title: "t1", Note: "n1", Mode: "only", List: "a,b"}
	g := openGuard(t, d, func(_ *presets.Builder, mb *presets.ModelBuilder) { mb.Editing("Title", "Note", "Mode", "List") },
		func() { *d = unitDoc{ID: d.ID, Title: "t2", Note: "n2", Mode: "except", List: "c"} })
	g.mh.Together("Mode", "List")
	out, form := g.preview(g.ctx(nil))
	for _, want := range []string{`"keepKey":"kept.Title"`, `"unit":"Mode"`, ":parts"} {
		if !strings.Contains(out, want) {
			t.Errorf("the preview has no %s", want)
		}
	}
	if strings.Contains(out, `"edited.Mode"`) || strings.Contains(out, `"edited.List"`) {
		t.Error("a field of a unit is edited")
	}
	return g, d, form
}

func (g *guard) revert(form url.Values, kv ...string) error {
	q := url.Values{}
	for k, v := range form {
		q[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	return g.mh.applyRevert(g.ctx(q))
}

// What is not chosen stays; the fields that go together do so, chosen or asked
// for alone; nothing chosen, nothing is saved.
func TestRevertChosen(t *testing.T) {
	for name, c := range map[string]struct {
		kv   []string
		err  string
		want unitDoc
	}{
		"all":                  {nil, "", unitDoc{0, "t1", "n1", "only", "a,b"}},
		"one kept":             {[]string{"kept.Title", "1"}, "", unitDoc{0, "t2", "n1", "only", "a,b"}},
		"kept, and written in": {[]string{"kept.Title", "1", "edited.Title", "x", "kept.Note", ""}, "", unitDoc{0, "t2", "n1", "only", "a,b"}},
		"kept, its input sent": {[]string{"kept.Title", "1", "pending.Title", `{"Title":"x"}`}, "", unitDoc{0, "t2", "n1", "only", "a,b"}},
		"a unit kept":          {[]string{"kept.Mode", "1", "kept.List", "1"}, "", unitDoc{0, "t1", "n1", "except", "c"}},
		"a unit by one":        {[]string{"field", "Mode"}, "", unitDoc{0, "t2", "n2", "only", "a,b"}},
		"a part of a unit":     {[]string{"field", "Mode", "hunks", "0"}, "", unitDoc{0, "t2", "n2", "only", "a,b"}},
		"a unit split":         {[]string{"kept.Mode", "1"}, "only be reverted together", unitDoc{}},
		"none":                 {[]string{"kept.Title", "1", "kept.Note", "1", "kept.Mode", "1", "kept.List", "1"}, "Nothing to revert", unitDoc{}},
		"none, by its texts":   {[]string{"edited.Title", "t2", "edited.Note", "n2", "kept.Mode", "1", "kept.List", "1"}, "Nothing to revert", unitDoc{}},
		"not of the revert":    {[]string{"kept.ID", "1"}, "not in this revert", unitDoc{}},
	} {
		t.Run(name, func(t *testing.T) {
			g, d, form := openUnit(t)
			err := g.revert(form, c.kv...)
			if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Fatalf("error %v, want %q", err, c.err)
			}
			want := c.want
			if c.err != "" {
				want = unitDoc{0, "t2", "n2", "except", "c"}
			}
			want.ID = d.ID
			var got unitDoc
			if err := g.db.First(&got, d.ID).Error; err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("%+v, want %+v", got, want)
			}
			revs, _ := g.mh.Chain(g.id.String())
			if n := map[bool]int{true: 3, false: 2}[c.err == ""]; len(revs) != n {
				t.Errorf("%d revisions, want %d", len(revs), n)
			}
		})
	}
}

// Opened by the menu of the revision, its record is the revision.
func TestRevertByMenu(t *testing.T) {
	g, d, _ := openUnit(t)
	ctx := func(q url.Values) *web.EventContext {
		c := g.ctx(q)
		form := c.R.URL.Query()
		form.Del("hash")
		form.Set(presets.ParamID, g.first)
		c.R.URL.RawQuery = form.Encode()
		return c
	}
	out, form := g.preview(ctx(nil))
	if !strings.Contains(out, "vx-diff-browser") || !strings.Contains(out, g.first) {
		t.Fatalf("no preview: %.300s", out)
	}
	if err := g.mh.applyRevert(ctx(form)); err != nil {
		t.Fatal(err)
	}
	var got unitDoc
	if g.db.First(&got, d.ID); got.Title != "t1" {
		t.Errorf("%+v", got)
	}
}

// The buttons of a comparison and of a revert send their events to the address
// of the revisions: they may be in a dialog over the listing of the records,
// which does not know them.
func TestRevisionsEventsAddress(t *testing.T) {
	g, _, _ := openUnit(t)
	revs, err := g.mh.Chain(g.id.String())
	if err != nil {
		t.Fatal(err)
	}
	ctx := g.ctx(nil)
	compared, err := g.mh.compareInner(g.id.String(), revs[0].Hash, revs[1].Hash, ctx)
	if err != nil {
		t.Fatal(err)
	}
	c := &fieldsCompare{mh: g.mh, recordKey: g.id.String(), ctx: ctx}
	out := html.UnescapeString(h.MustString(compared, web.ContextWithEventContext(ctx.R.Context(), ctx)))
	url := `.url("/admin/docs/` + g.id.String() + `/revisions")`
	for name, s := range map[string]string{"compare": out, "view": c.viewEvent("Title").Go(), "reopen": html.UnescapeString(h.MustString(g.mh.reopen(ctx), ctx.R.Context()))} {
		events := strings.Split(s, "plaid()")[1:]
		if len(events) == 0 || name == "compare" && len(events) < 3 {
			t.Errorf("%s: %d events", name, len(events))
		}
		for _, e := range events {
			if !strings.Contains(e, url) {
				t.Errorf("%s: not to the revisions: %.200s", name, e)
			}
		}
	}
}
