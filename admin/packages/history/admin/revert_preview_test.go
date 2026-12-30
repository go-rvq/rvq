package admin

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// The preview of a revert browses the fields it changes: a file each, its
// value now and after the revert whole, side by side; a field that stays is
// not there.
func TestRevertPreviewSideBySide(t *testing.T) {
	_, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "same", Body: "<p>one</p>\n<p>two</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	obj.Body = "<p>one</p>\n<p>three</p>"
	save(t, mb, obj, id)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 2 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	seen := 0
	for _, rev := range revs {
		q := url.Values{"record": {id.String()}, "hash": {rev.Hash.String()}}
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+q.Encode(), nil)
		ctx := &web.EventContext{R: r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{id}))}
		_, changes, err := mh.revertChanges(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(changes) == 0 {
			continue
		}
		seen++
		files := mh.revertFiles(changes, ctx)
		if len(files) != 1 {
			t.Fatalf("the fields changed: %+v", files)
		}
		f := files[0]
		if f.Path != "Body" || f.Status != "M" || f.Language != "html" ||
			f.Old != "<p>one</p>\n<p>three</p>" || f.New != "<p>one</p>\n<p>two</p>" {
			t.Errorf("the field: %+v", f)
		}
		out := h.MustString(mh.revertPreview(ctx), web.ContextWithEventContext(ctx.R.Context(), ctx))
		for _, want := range []string{"<vx-diff-browser", "Current", "After the revert", `data-revert-changes='1'`} {
			if !strings.Contains(out, want) {
				t.Errorf("no %s in %s", want, out)
			}
		}
	}
	if seen != 1 {
		t.Errorf("reverts previewed: %d", seen)
	}

	// two fields of the same label: each a file of its own
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	files := mh.revertFiles([]revertChange{{field: "Title", reverted: "x"}, {field: "Title", current: "y"}}, ctx)
	if files[0].Path == files[1].Path || files[0].Status != "A" || files[1].Status != "D" {
		t.Errorf("the files: %+v", files)
	}
}
