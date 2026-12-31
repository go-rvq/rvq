package presets_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/i18n"
)

// An address ending in "/" goes to the one without it, but of a page that
// takes it (HttpPageBuilder.TrailingSlash): the page of a directory.
func TestTrailingSlash(t *testing.T) {
	b := presets.New(i18n.New()).URIPrefix("/admin")
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("rest=" + r.PathValue("rest")))
	})
	b.PagesRegistrator().AddHttpPage(
		presets.HttpPage("/dir/{id}/{rest...}").InMenu(false).TrailingSlash().Handler(echo),
		presets.HttpPage("/plain/{rest...}").InMenu(false).Handler(echo),
	)
	for _, c := range []struct {
		url, body, location string
	}{
		{"/admin/dir/7/", "rest=", ""},
		{"/admin/dir/7/index.html", "rest=index.html", ""},
		{"/admin/plain/a/", "", "//example.com/admin/plain/a"},
		{"/admin/plain/a/?q=1", "", "//example.com/admin/plain/a?q=1"},
		{"/admin/nothing/", "", "//example.com/admin/nothing"},
	} {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("GET", c.url, nil))
		if c.location != "" {
			if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != c.location {
				t.Errorf("%s: %d to %q, not to %q", c.url, w.Code, w.Header().Get("Location"), c.location)
			}
			continue
		}
		if w.Code != http.StatusOK || w.Body.String() != c.body {
			t.Errorf("%s: %d %q, not %q", c.url, w.Code, w.Body.String(), c.body)
		}
	}
}
