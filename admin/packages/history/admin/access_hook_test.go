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

// The paths the revisions recorded that the form no longer has: offered as
// unknown, labelled only while a translation of them still exists.
func TestUnknownPaths(t *testing.T) {
	_, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "A", Body: "<p>one</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) == 0 {
		t.Fatal(err)
	}
	// a revision that recorded a field taken out since
	if err := mh.db.Table(mh.table).Where("hash = ?", revs[0].Hash).
		Update("changed_fields", `["Title", "Gone", "Body.old.key"]`).Error; err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions", nil)
	r = r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{id}))
	got := mh.unknownPaths(&web.EventContext{R: r}, map[string]bool{"Title": true, "Body": true})
	if len(got) != 2 || got[0].Path != "Body.old.key" || got[1].Path != "Gone" || !got[0].Unknown || got[1].Label != "" {
		t.Errorf("unknown paths: %+v", got)
	}
}

// A revision told apart (?highlight=<hash>): read from the request (a hash
// only); how many are newer than it — the page it is on —; of no revision
// of the record, none.
func TestHighlight(t *testing.T) {
	_, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "A", Body: "<p>one</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	for _, title := range []string{"B", "C"} {
		obj.Title = title
		save(t, mb, obj, id)
	}
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 3 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	// the oldest: two newer than it
	oldest := revs[0]
	for _, r := range revs {
		if r.CreatedAt.Before(oldest.CreatedAt) {
			oldest = r
		}
	}
	if n, ok := mh.newerThan(id.String(), oldest.Hash); !ok || n != 2 {
		t.Errorf("newer than the oldest: %d %v", n, ok)
	}
	if _, ok := mh.newerThan("another", oldest.Hash); ok {
		t.Error("a revision of another record")
	}
	ctx := func(q string) *web.EventContext {
		return &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs/"+id.String()+"/revisions?"+q, nil)}
	}
	if h := highlightOf(ctx(ParamHighlight + "=" + oldest.Hash.String())); h.String() != oldest.Hash.String() {
		t.Errorf("the hash asked: %s", h)
	}
	if h := highlightOf(ctx(ParamHighlight + "=zz")); h != nil {
		t.Errorf("not a hash: %s", h)
	}
}
