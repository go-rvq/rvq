package admin

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// Access: the history of a record the user may not read is none — its key
// not resolved for the reads, the compare, the revert (as of no record) —;
// the one they may, as before.
func TestAccessHook(t *testing.T) {
	_, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "A", Body: "<p>one</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	mh.Access(func(ctx *web.EventContext, key string) error {
		if ctx.R.Header.Get("X-User") != "owner" {
			return errors.New("not theirs")
		}
		return nil
	})
	ctxOf := func(user string) *web.EventContext {
		r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions", nil)
		r.Header.Set("X-User", user)
		r = r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{id}))
		return &web.EventContext{R: r}
	}
	if got := mh.recordKey(ctxOf("owner")); got != id.String() {
		t.Errorf("the owner's key: %q", got)
	}
	if got := mh.recordKey(ctxOf("other")); got != "" {
		t.Errorf("another's key: %q", got)
	}
	if _, err := mh.requestRecordKey(ctxOf("other")); err == nil {
		t.Error("another's request resolved")
	}
	if !mh.denied(ctxOf("other"), id.String()) || mh.denied(ctxOf("owner"), id.String()) {
		t.Error("denied")
	}
}

// The options of the field filter: each path with its labels from the top —
// the field's, then a sub-path's given (FieldSubPaths) —, joined by LabelSep.
func TestFieldPathsLabels(t *testing.T) {
	_, _, mh := setupHistory(t)
	mh.FieldSubPaths("Body", func(any) []FieldPath {
		return []FieldPath{{Path: "page.margins.top", Label: "Página" + LabelSep + "Margens" + LabelSep + "Superior"}}
	})
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs/1/revisions", nil)}
	got := map[string]string{}
	for _, p := range mh.fieldPaths(&histDoc{}, ctx) {
		got[p.Path] = p.Label
	}
	if got["Body.page.margins.top"] != "Body"+LabelSep+"Página"+LabelSep+"Margens"+LabelSep+"Superior" {
		t.Errorf("the sub-path's labels: %q", got["Body.page.margins.top"])
	}
	if got["Title"] != "Title" || got["Body"] != "Body" {
		t.Errorf("the fields' labels: %v", got)
	}
}
