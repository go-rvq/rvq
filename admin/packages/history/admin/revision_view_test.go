package admin

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web"
	"github.com/google/uuid"
)

// The detail of a revision (go-rvq/rvq#35): the record as it was, of the
// revision's fields alone — its record deleted since too, the bar saying
// when and by whom —; the reference of a comparison told apart.
func TestRevisionViewOfDeletedRecord(t *testing.T) {
	db, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "First title", Body: "<p>one</p>"}
	save(t, mb, obj, model.ID{})
	id := mb.MustRecordID(obj)
	obj.Title = "Second title"
	save(t, mb, obj, id)
	revs, err := mh.Chain(id.String())
	if err != nil || len(revs) != 2 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	first := revs[0]
	for _, r := range revs {
		if r.CreatedAt.Before(first.CreatedAt) {
			first = r
		}
	}
	key := id.String()
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs/"+key+"/revisions/"+first.Hash.String(), nil)}
	render := func(c h.HTMLComponent) string {
		var buf bytes.Buffer
		if err := h.Fprint(&buf, c, web.ContextWithEventContext(ctx.R.Context(), ctx)); err != nil {
			t.Fatalf("render: %v", err)
		}
		return buf.String()
	}

	if _, deleted := mh.deletion(key); deleted {
		t.Fatal("a record there is deleted")
	}
	if bar := render(mh.revisionBar(&first, ctx)); strings.Contains(bar, "data-history-record-deleted") ||
		!strings.Contains(bar, "data-history-revision") {
		t.Errorf("the bar of a record there: %s", bar)
	}

	if _, err := mh.RecordDeletion(obj, uuid.Nil, "Ana", nil); err != nil {
		t.Fatalf("the deletion: %v", err)
	}
	if err := db.Delete(&histDoc{}, obj.ID).Error; err != nil {
		t.Fatal(err)
	}
	del, deleted := mh.deletion(key)
	if !deleted || del == nil || del.Creator != "Ana" {
		t.Fatalf("the deletion: %v %v", del, deleted)
	}
	bar := render(mh.revisionBar(&first, ctx))
	if !strings.Contains(bar, "data-history-record-deleted") || !strings.Contains(bar, "Ana") {
		t.Errorf("the bar of a record deleted: %s", bar)
	}
	view, err := mh.revisionView(&first, ctx)
	if err != nil {
		t.Fatalf("the view of a record deleted: %v", err)
	}
	if out := render(view); !strings.Contains(out, "First title") || strings.Contains(out, "Second title") {
		t.Errorf("the record as of the revision: %s", out)
	}

	ref := &web.EventContext{R: httptest.NewRequest("GET", "/admin/docs/"+key+"/revisions?"+ParamReference+"="+first.Hash.String(), nil)}
	if got := referenceOf(ref); got.String() != first.Hash.String() {
		t.Errorf("the reference: %s", got)
	}
	if got := highlightOf(ref); got.String() != first.Hash.String() {
		t.Errorf("the reference told apart: %s", got)
	}
}

// Unchanged: a record as its last revision, that revision's hash; changed
// since, not; nothing recorded either way.
func TestUnchanged(t *testing.T) {
	db, mb, mh := setupHistory(t)
	obj := &histDoc{Title: "A", Body: "<p>one</p>"}
	save(t, mb, obj, model.ID{})
	revs, _ := mh.Chain(mb.MustRecordID(obj).String())
	last, ok, err := mh.Unchanged(obj)
	if err != nil || !ok || last.String() != revs[0].Hash.String() {
		t.Fatalf("as its revision: %s %v %v", last, ok, err)
	}
	obj.Title = "B"
	if _, ok, err := mh.Unchanged(obj); err != nil || ok {
		t.Errorf("changed: %v %v", ok, err)
	}
	var n int64
	db.Table(mh.Table()).Count(&n)
	if n != 1 {
		t.Errorf("recorded: %d revisions", n)
	}
	if _, ok, _ := mh.Unchanged(&histDoc{ID: 99, Title: "X"}); ok {
		t.Error("a record of no revision")
	}
}
