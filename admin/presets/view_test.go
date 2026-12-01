package presets

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/account"
)

// The segment of a view in a path: taken out of a path of the admin (its
// name valid), put in one of it — after an account's /u/N —, never twice.
func TestViewPaths(t *testing.T) {
	for p, want := range map[string][3]string{
		"/admin/@site/posts": {"/admin/posts", "site", "true"},
		"/admin/@site":       {"/admin", "site", "true"},
		"/admin/posts":       {"/admin/posts", "", "false"},
		"/admin/@Bad/posts":  {"/admin/@Bad/posts", "", "false"},
		"/other/@site/x":     {"/other/@site/x", "", "false"},
		"/adminx/@site":      {"/adminx/@site", "", "false"},
	} {
		path, name, ok := SplitView("/admin", p)
		if path != want[0] || name != want[1] || (ok && want[2] != "true") || (!ok && want[2] == "true") {
			t.Errorf("SplitView %s: %s %s %v", p, path, name, ok)
		}
	}
	for p, want := range map[string]string{
		"/admin/posts":        "/admin/@site/posts",
		"/admin":              "/admin/@site",
		"/admin/u/1/posts":    "/admin/u/1/@site/posts",
		"/admin/u/1":          "/admin/u/1/@site",
		"/admin/@other/posts": "/admin/@other/posts",
		"/auth/login":         "/auth/login",
		"/admin/users/1":      "/admin/@site/users/1",
	} {
		if got := ViewPath("/admin", p, "site"); got != want {
			t.Errorf("ViewPath %s: %s, want %s", p, got, want)
		}
	}
	if got := ViewPath("/admin", "/admin/x", ""); got != "/admin/x" {
		t.Errorf("no view: %s", got)
	}
}

// A request of a view: its route sees the path without /@name, the view in
// its context — or in its header (an event of a page of it) —; its
// redirects in it; the admin's prefix of its links has it. Views off (no
// MenuView): the path as it is.
func TestViewRequests(t *testing.T) {
	b := menuBuilder().URIPrefix("/admin")
	b.MenuView(func(ctx *web.EventContext) *MenuView { return nil })
	var seenPath, seenView, prefix string
	b.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath, seenView, prefix = r.URL.Path, ViewOf(r.Context()), b.URIPrefixCtx(r.Context())
		if r.URL.Query().Get("go") != "" {
			http.Redirect(w, r, "/admin/posts", http.StatusFound)
		}
	})
	serve := func(r *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w
	}

	serve(httptest.NewRequest("GET", "/admin/@site/posts", nil))
	if seenPath != "/admin/posts" || seenView != "site" || prefix != "/admin/@site" {
		t.Errorf("by its path: %s %s %s", seenPath, seenView, prefix)
	}
	r := httptest.NewRequest("POST", "/admin/posts?__execute_event__=x", nil)
	r.Header.Set(ViewHeader, "site")
	serve(r)
	if seenPath != "/admin/posts" || seenView != "site" {
		t.Errorf("by its header: %s %s", seenPath, seenView)
	}
	r = httptest.NewRequest("POST", "/admin/posts", nil)
	r.Header.Set(ViewHeader, "Not Valid")
	serve(r)
	if seenView != "" {
		t.Errorf("a header of no valid name: %q", seenView)
	}
	if w := serve(httptest.NewRequest("GET", "/admin/@site/posts?go=1", nil)); w.Header().Get("Location") != "/admin/@site/posts" {
		t.Errorf("its redirect: %q", w.Header().Get("Location"))
	}
	// with an account (its /u/N taken out before, x/login)
	r = httptest.NewRequest("GET", "/admin/@site/posts", nil)
	r = r.WithContext(account.WithIndex(r.Context(), 1))
	serve(r)
	if prefix != "/admin/u/1/@site" {
		t.Errorf("an account's: %s", prefix)
	}

	// views off: the path as it is
	off := menuBuilder().URIPrefix("/admin")
	off.handler = b.handler
	w := httptest.NewRecorder()
	off.ServeHTTP(w, httptest.NewRequest("GET", "/admin/@site/posts", nil))
	if seenPath != "/admin/@site/posts" || seenView != "" {
		t.Errorf("views off: %s %s", seenPath, seenView)
	}
}

// The home of no view (a login, a bookmark): to where ViewHome says — an
// account's in it —; not an event, not a POST, not a page already of a view,
// not another page.
func TestViewHome(t *testing.T) {
	b := menuBuilder().URIPrefix("/admin")
	b.MenuView(func(ctx *web.EventContext) *MenuView { return nil })
	b.ViewHome(func(r *http.Request) string { return "/admin/@site/posts" })
	b.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	loc := func(r *http.Request) string {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)
		return w.Header().Get("Location")
	}
	if got := loc(httptest.NewRequest("GET", "/admin", nil)); got != "/admin/@site/posts" {
		t.Errorf("the home: %q", got)
	}
	r := httptest.NewRequest("GET", "/admin/", nil)
	r = r.WithContext(account.WithIndex(r.Context(), 2))
	if got := loc(r); got != "/admin/u/2/@site/posts" {
		t.Errorf("the home of an account: %q", got)
	}
	for name, r := range map[string]*http.Request{
		"an event":     httptest.NewRequest("GET", "/admin?"+web.EventFuncIDName+"=x", nil),
		"a POST":       httptest.NewRequest("POST", "/admin", nil),
		"of a view":    httptest.NewRequest("GET", "/admin/@other", nil),
		"another page": httptest.NewRequest("GET", "/admin/posts", nil),
	} {
		if got := loc(r); got != "" {
			t.Errorf("%s: sent to %q", name, got)
		}
	}
}
