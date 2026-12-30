package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// What was recorded is text, never a Vue template: a "{{ … }}" of a value, of
// an author, of a tag is drawn in a v-pre by the preview of a revert and by
// the comparison.
func TestRecordedIsNoTemplate(t *testing.T) {
	const evil = "{{evil}}"
	_, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "old " + evil, Body: "<p>old " + evil + "</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	obj.Title, obj.Body = "new "+evil+" more", "<p>new "+evil+" more</p>"
	save(t, mb, obj, id)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 2 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs", nil)}
	bare := regexp.MustCompile(`<[^<>]*>[^<>]*\{\{evil`)
	check := func(name string, c h.HTMLComponent) {
		t.Helper()
		var buf bytes.Buffer
		if err := h.Fprint(&buf, c, web.ContextWithEventContext(ctx.R.Context(), ctx)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out := buf.String()
		if !strings.Contains(out, "evil") {
			t.Errorf("%s: not drawn: %s", name, out)
		}
		// an HTML value is inside a v-pre, one tag below it
		out = strings.ReplaceAll(out, "v-pre>\n<p>", "v-pre>")
		out = strings.ReplaceAll(out, "v-pre><p>", "v-pre>")
		for _, tag := range bare.FindAllString(out, -1) {
			if !strings.Contains(tag, "v-pre") {
				t.Errorf("%s: read by Vue: %s", name, tag)
			}
		}
	}

	previews := 0
	for _, hash := range []string{revs[0].Hash.String(), revs[1].Hash.String()} {
		q := url.Values{"record": {id.String()}, "hash": {hash}}
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+q.Encode(), nil)
		pctx := &web.EventContext{R: r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{id}))}
		if _, by, err := mh.revertCompare(pctx); err != nil {
			t.Fatal(err)
		} else if len(by) > 0 {
			previews++
			check("the preview of a revert", mh.revertPreview(pctx))
		}
	}
	if previews == 0 {
		t.Error("no revert previewed")
	}

	rev := &histmodels.Revision{Creator: evil, Tag: evil}
	check("the header of a comparison", revInfoHeader(ctx, rev, getMessages(ctx.Context())))
	check("the bar of a revision", mh.revisionBar(rev, ctx))
	check("the items of a relation", refList(refItems(json.RawMessage(`[{"ID":"{{evil}}","Name":"{{evil}}"}]`)),
		func(refItem) refState { return refKept }))
	sideOf := map[string]json.RawMessage{"A.B": nil, "A": json.RawMessage(`{"B":"{{evil}}"}`)}
	oldC, newC, _, _ := RenderedDiff(&FieldDiffInput{MH: mh, Field: "A.B", OldSnap: sideOf, NewSnap: sideOf, Ctx: ctx})
	for _, c := range []h.HTMLComponent{oldC, newC} {
		check("a value compared", c)
	}
	// an HTML does not get out of its v-pre, nor runs anything
	oldC, newC, _ = literalSides(`</div>{{evil}}`, `<img src="x" onerror="evil()">`)
	left, right, _ := renderHunkSides(`</div>{{evil}}`, `<img src="x" onerror="evil()">`, true)
	out := h.MustString(oldC, ctx.R.Context()) + h.MustString(newC, ctx.R.Context()) + left + right
	if strings.Contains(out, "{{") || strings.Contains(out, "onerror") {
		t.Errorf("an HTML compared: %s", out)
	}
}
