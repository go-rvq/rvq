package integration_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
)

// A form that fills its area (EditingBuilder.Fill, go-rvq/rvq#41): its
// dialog opened expanded, filled; its page of the class of a page that fills
// its area; the field marked (FieldBuilder.Fill) of the class of the field
// that takes the room. Not filling: none of it.
func TestFill(t *testing.T) {
	p, _ := fvApp(t)
	mb := p.GetModelByID("content")
	if mb == nil {
		t.Fatal("no field view")
	}
	get := func(url string, header ...string) string {
		return fvDo(t, p, http.MethodGet, url, "", header...).Body.String()
	}
	post := func(url string) string {
		return fvDo(t, p, http.MethodPost, url, "").Body.String()
	}

	// not filling
	if body := get("/admin/articles/1/content/edit"); strings.Contains(body, presets.PageFillClass) ||
		strings.Contains(body, presets.FieldFillClass) {
		t.Fatal("a form not filling its area marked so")
	}

	mb.Editing().Fill(true)
	mb.Editing().Field("Body").Fill(true)
	mb.Detailing().Fill(true)
	if body := get("/admin/articles/1/content/edit"); !strings.Contains(body, presets.PageFillClass) ||
		!strings.Contains(body, presets.FieldFillClass) {
		t.Error("the page of the form: not filling")
	}
	if body := get("/admin/articles/1/content"); !strings.Contains(body, presets.PageFillClass) {
		t.Error("the page of the detail: not filling")
	}
	// in a dialog: filled, expanded
	body := post("/admin/articles/1/content?__execute_event__=presets_Edit&overlay=Dialog")
	if !strings.Contains(body, "fill") || !strings.Contains(body, `:expanded`) || !strings.Contains(body, presets.FieldFillClass) {
		t.Errorf("the dialog of the form: not filled, expanded: %.300s", body)
	}
}
