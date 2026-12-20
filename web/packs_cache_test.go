package web

import (
	"net/http/httptest"
	"testing"
)

// The packs of assets: asked by their version, kept long; with none,
// revalidated at each load. The version is the app's commit (or the
// executable's time), in every build; an app may set its own.
func TestPacksCache(t *testing.T) {
	h := PacksHandler("text/javascript", ComponentsPack("var a = 1"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/main.js?123", nil))
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("versioned: %q", got)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/main.js", nil))
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("no version: %q", got)
	}
	if AssetsVersion == "" {
		t.Errorf("no version of the assets")
	}
	SetAssetsVersion("")
	if AssetsVersion == "" {
		t.Errorf("an empty version set")
	}
	prev := AssetsVersion
	defer func() { AssetsVersion = prev }()
	SetAssetsVersion("abc123")
	if AssetsVersion != "abc123" {
		t.Errorf("set: %q", AssetsVersion)
	}
}
