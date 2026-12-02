package admin

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// The record of a request of the revisions is its path's: a "record" it
// names, only that one — another refused (it would read, compare or revert
// a record the application did not decide of).
func TestRequestRecordKey(t *testing.T) {
	_, mb, mh := setupHistory(t)
	ctxOf := func(record string) *web.EventContext {
		r := httptest.NewRequest("POST", "/admin/docs/1/revisions?record="+record, nil)
		r = r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{mb.MustParseRecordID("1")}))
		return &web.EventContext{R: r}
	}
	if k, err := mh.requestRecordKey(ctxOf("")); err != nil || k != "1" {
		t.Errorf("the path's: %q %v", k, err)
	}
	if k, err := mh.requestRecordKey(ctxOf("1")); err != nil || k != "1" {
		t.Errorf("named, the path's: %q %v", k, err)
	}
	if _, err := mh.requestRecordKey(ctxOf("2")); err == nil {
		t.Error("another record taken")
	}
}
