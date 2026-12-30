package seo

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/media/media_library"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// Each value of a Setting alone: its words, how it is read and written, and
// every field of the struct one of them.
func TestSettingParts(t *testing.T) {
	type rec struct{ Seo Setting }
	r := &rec{Seo: Setting{Title: "Old title", OpenGraphMetadata: []OpenGraphMetadata{{Property: "og:locale", Content: "pt_BR"}},
		Vars: []SettingVar{{Name: "City", Value: "Viçosa"}}}}
	req := httptest.NewRequest("GET", "/", nil)
	ctx := &web.EventContext{R: req}
	req = req.WithContext(web.ContextWithEventContext(req.Context(), ctx))
	ctx.R = req
	var fb presets.FieldsBuilder
	fb.Model(&rec{})
	fb.Field("Seo").PathOpener((&Builder{}).SettingPath)
	n := fb.PathNode(&presets.ToComponentOptions{SkipPermVerify: true}, nil, r, presets.FieldModeStack{presets.EDIT}, ctx).At("Seo")
	if n == nil {
		t.Fatal("no node")
	}

	var stored map[string]any
	raw, _ := json.Marshal(Setting{Title: "x", Description: "x", Keywords: "x", OpenGraphTitle: "x", OpenGraphDescription: "x", OpenGraphURL: "x",
		OpenGraphType: "x", OpenGraphImageURL: "x", OpenGraphMetadata: r.Seo.OpenGraphMetadata, EnabledCustomize: true, Vars: r.Seo.Vars})
	_ = json.Unmarshal(raw, &stored)
	for name := range stored {
		if in := n.At(name); in == nil || in.Label == "" || in.Read == nil || in.Editor == nil || !slices.Contains(n.Names(), name) {
			t.Errorf("%s: %+v", name, in)
		}
	}

	html := func(c h.HTMLComponent) string {
		if c == nil {
			return ""
		}
		b, err := h.Marshal(c, web.ContextWithEventContext(context.Background(), ctx))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if s := html(n.At("Title").Detail()); !strings.Contains(s, "Old title") {
		t.Errorf("the title: %s", s)
	}
	if s := html(n.At("Title").Editor("field.value")); !strings.Contains(s, "field.value") {
		t.Errorf("its input: %s", s)
	}
	if s := html(n.At("OpenGraphMetadata").Detail()); !strings.Contains(s, "og:locale") || !strings.Contains(s, "Content") {
		t.Errorf("the metadata: %s", s)
	}
	if s := html(n.At("Vars").Editor("field.value")); !strings.Contains(s, "vx-seo-vars") || !strings.Contains(s, "field.value = JSON.parse") {
		t.Errorf("the variables: %s", s)
	}
	image := n.At("OpenGraphImageFromMediaLibrary")
	if !image.FormKeys || image.Detail() != nil || image.Shown() != nil {
		t.Errorf("no image: %+v", image)
	}
	v, err := image.Read(map[string]any{"ID": "", "Url": "/a.png"})
	if m, ok := v.(media_library.MediaBox); err != nil || !ok || m.Url != "/a.png" {
		t.Errorf("the image read: %v %v", v, err)
	}
	v, err = n.At("OpenGraphMetadata").Read([]any{map[string]any{"Property": "og:x", "Content": "y"}})
	if raw, _ := json.Marshal(v); err != nil || string(raw) != `[{"Property":"og:x","Content":"y"}]` {
		t.Errorf("the metadata read: %s %v", raw, err)
	}
	if same := n.At("Vars").Same; !same(presets.DiffValue{Raw: json.RawMessage(`[{"name":"a","description":""}]`)}, presets.DiffValue{Raw: json.RawMessage(`[{"name":"a"}]`)}) ||
		same(presets.DiffValue{Raw: json.RawMessage(`[{"name":"a"}]`)}, presets.DiffValue{Raw: json.RawMessage(`[{"name":"b"}]`)}) {
		t.Error("the same variables")
	}
}
