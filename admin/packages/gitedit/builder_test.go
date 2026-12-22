package gitedit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// app is the admin with the editor of the site's files, the policies given.
func app(t *testing.T, invalid *error, policies ...*perm.PolicyBuilder) (http.Handler, *Repo, string) {
	t.Helper()
	pb := perm.New().AllowAll()
	pb.CreatePolicies(policies...)
	h, repo, served, _ := appWith(t, invalid, pb)
	return h, repo, served
}

// appWith is the admin with the editor of the site's files, by the
// permissions pb; its builder too.
func appWith(t *testing.T, invalid *error, pb *perm.Builder, group ...string) (http.Handler, *Repo, string, *Builder) {
	t.Helper()
	repo, served := site(t)
	h, b := appOn(t, repo, invalid, pb, nil, group...)
	return h, repo, served, b
}

// appOn is appWith on repo, the default files defaults (nil: none).
func appOn(t *testing.T, repo *Repo, invalid *error, pb *perm.Builder, defaults fs.FS, group ...string) (http.Handler, *Builder) {
	t.Helper()
	p := presets.New(i18n.New()).URIPrefix("/admin")
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	p.DataOperator(gorm2op.DataOperator(db))
	p.Permission(pb.SubjectsFunc(func(*http.Request) []string { return []string{"editor"} }))
	b := &Builder{Repo: repo,
		Identity: func(*http.Request) (string, Author) { return "u1", Author{"Ana", "ana@x"} },
		Validate: func(context.Context, string) error { return *invalid },
		// the site of the draft: what it was given
		PreviewPath: "/site-preview",
		Preview: func(w http.ResponseWriter, r *http.Request, d *Draft, prefix string) {
			b, _ := os.ReadFile(filepath.Join(d.Dir, "index.gadx"))
			w.Write([]byte(prefix + " " + r.URL.Path + " " + string(b)))
		},
		Defaults: defaults, DefaultsDirs: []string{"templates"}, DefaultsKeep: []string{".gitignore"}}
	if err := b.Install(p); err != nil {
		t.Fatal(err)
	}
	for _, g := range group {
		b.Page().Page().SetMenuGroup(p.MenuGroup(g))
	}
	mux := http.NewServeMux()
	p.Build(mux)
	return mux, b
}

func doAction(h http.Handler, action string, query [][2]string, form [][2]string) *httptest.ResponseRecorder {
	b := multipartestutils.NewMultipartBuilder().PageURL("/admin/site-files").EventFunc(actions.DoAction).
		Query(presets.ParamAction, action)
	for _, q := range query {
		b = b.Query(q[0], q[1])
	}
	for _, f := range form {
		b = b.AddField(f[0], f[1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, b.BuildEventFuncRequest())
	return w
}

// The page: the draft edited by the IDE, committed with a message — refused
// when the files do not work —, a change discarded, published: the site
// changes only then.
func TestBuilder(t *testing.T) {
	var invalid error
	h, repo, served := app(t, &invalid)
	draft := filepath.Join(repo.DraftsDir, "u1")

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	// the page: the draft, the editor's page in a tab of the browser; its
	// parts — the files, the sharings, the drafts — pages under it, in the
	// menu as its children
	if body := w.Body.String(); w.Code != 200 || strings.Contains(body, "vx-gad-ide src=") ||
		!strings.Contains(body, "href=&#39;/admin/site-files/editor&#39;") {
		t.Fatalf("the page: %d %.300s", w.Code, body)
	}
	// (no DB: no sharings)
	for _, part := range []string{"/admin/site-files/files", "/admin/site-files/drafts"} {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("%s not in the menu", part)
		}
	}
	// the IDE, by the component, in the page of the files
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/files", nil))
	if body := w.Body.String(); w.Code != 200 || !strings.Contains(body, "vx-gad-ide src=") ||
		!strings.Contains(body, "/admin/site-files/ide/gadide.js?") ||
		!strings.Contains(body, "base=&#39;/admin/site-files/ide/&#39;") {
		t.Fatalf("the files: %d %.300s", w.Code, body)
	}
	// its floating button (the IDE over the whole window); its trail: the
	// page it is under, linked (its title, Ctrl+click opening it over the
	// page)
	if body := w.Body.String(); !strings.Contains(body, "data-ide-full") ||
		!strings.Contains(body, `href=&#39;/admin/site-files&#39; title=&#39;Site files`) {
		t.Errorf("the files: the button, the trail: %s", body[strings.Index(body, "breadcrumbs"):][:600])
	}
	// the texts of the IDE and of its Git panels (IdeMessages): merged into
	// the page's vue-i18n once (gadIde, gadGit; vuetifyx's vx), no prop
	if body := w.Body.String(); strings.Contains(body, ":messages=") || !strings.Contains(body, "mergeLocaleMessage") ||
		!strings.Contains(body, "gadIde") || !strings.Contains(body, "gadGit") || !strings.Contains(body, "Choose a commit.") ||
		!strings.Contains(body, "filterClearAll") {
		i := strings.Index(body, "mergeLocaleMessage")
		if i < 0 {
			i = 0
		}
		t.Errorf("the IDE's messages: %.300s", body[i:])
	}
	// the site of the draft, under the admin
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-preview/en-us/about", nil))
	if got := w.Body.String(); got != "/admin/site-preview /en-us/about old\n" {
		t.Errorf("the preview: %d %q", w.Code, got)
	}
	// the editor: a page of the admin with no menu — the IDE under a header:
	// the brand (the page's title, no Brand), the user, the admin, the theme
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/editor", nil))
	body := w.Body.String()
	for _, want := range []string{"vx-gad-ide src=", "base=&#39;/admin/site-files/ide/&#39;", "data-editor-brand",
		"ana@x", "Admin panel", "href=&#39;/admin&#39;", "vx-theme-toggle", "Light theme"} {
		if w.Code != 200 || !strings.Contains(body, want) {
			t.Errorf("the editor: %d, no %q", w.Code, want)
		}
	}
	// no LogoutURL: no button to sign out; no menu of the admin
	if strings.Contains(body, "data-editor-logout") || strings.Contains(body, "v-navigation-drawer") {
		t.Error("the editor: a sign out with no LogoutURL, or the menu")
	}
	// the IDE, under the page
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PUT", "/admin/site-files/ide/api/ide/file",
		strings.NewReader(`{"path":"index.gadx","content":"new\n"}`)))
	if w.Code != 200 {
		t.Fatalf("the IDE writing: %d %s", w.Code, w.Body.String())
	}
	// an image of the draft, as it is: shown by the IDE
	os.WriteFile(filepath.Join(draft, "logo.png"), []byte("\x89PNG\r\n\x1a\n"), 0o644)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/ide/api/ide/file?raw=1&path=logo.png", nil))
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("the IDE's image: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	os.Remove(filepath.Join(draft, "logo.png"))
	os.WriteFile(filepath.Join(draft, "wip.txt"), []byte("wip"), 0o644)
	doAction(h, ActionDiscard, [][2]string{{"path", "wip.txt"}}, nil)
	if _, err := os.Stat(filepath.Join(draft, "wip.txt")); err == nil {
		t.Error("not discarded")
	}

	invalid = errors.New("index.gadx:1: unexpected token")
	doAction(h, ActionCommit, nil, [][2]string{{"Message", "the index"}})
	d, _ := repo.Draft(context.Background(), "u1")
	if log, _ := d.Log(context.Background(), 1); log[0].Subject == "the index" {
		t.Error("committed files that do not work")
	}
	invalid = nil
	doAction(h, ActionCommit, nil, [][2]string{{"Message", "the index"}})
	if log, _ := d.Log(context.Background(), 1); log[0].Subject != "the index" || log[0].Author != "Ana" {
		t.Fatalf("not committed: %+v", log)
	}
	if b, _ := os.ReadFile(filepath.Join(served, "index.gadx")); string(b) != "old\n" {
		t.Errorf("committed, the site changed: %q", b)
	}
	doAction(h, ActionPublish, nil, nil)
	if b, _ := os.ReadFile(filepath.Join(served, "index.gadx")); string(b) != "new\n" {
		t.Errorf("published, the site has %q", b)
	}
}

// Each action asks the page's permission of it; the IDE writes by "!edit".
func TestBuilderPermissions(t *testing.T) {
	var invalid error
	deny := func(res string) *perm.PolicyBuilder {
		return perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(perm.Anything).On(res)
	}
	h, repo, served := app(t, &invalid, deny("admin:/site-files:!publish"), deny("admin:/site-files:!edit"),
		deny("admin:/site-files:!preview"))
	// the IDE's code: served with no permission (the same for everybody)
	for _, f := range []string{"gadide.js", "gadide.css"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/ide/"+f, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("%s of the IDE not served: %d", f, w.Code)
		}
	}
	if w := httptest.NewRecorder(); func() int {
		h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-preview/", nil))
		return w.Code
	}() != http.StatusForbidden {
		t.Error("the preview with no !preview")
	}
	draft := filepath.Join(repo.DraftsDir, "u1")

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PUT", "/admin/site-files/ide/api/ide/file",
		strings.NewReader(`{"path":"index.gadx","content":"new\n"}`)))
	if w.Code != http.StatusForbidden {
		t.Errorf("the IDE wrote with no !edit: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/ide/api/ide/file?path=index.gadx", nil))
	if w.Code != 200 {
		t.Errorf("the IDE reading: %d", w.Code)
	}
	os.WriteFile(filepath.Join(draft, "index.gadx"), []byte("new\n"), 0o644)
	doAction(h, ActionCommit, nil, [][2]string{{"Message", "m"}})
	doAction(h, ActionPublish, nil, nil)
	if b, _ := os.ReadFile(filepath.Join(served, "index.gadx")); string(b) != "old\n" {
		t.Errorf("published with no !publish: %q", b)
	}
}

// The IDE's code is served with no permission — the same for everybody —;
// the editor and the IDE's API ask the page's @get.
func TestBuilderIDEAssets(t *testing.T) {
	var invalid error
	h, _, _ := app(t, &invalid, perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(perm.Anything).On("admin:/site-files:@get"))
	for path, want := range map[string]int{
		"/admin/site-files/ide/gadide.js":             http.StatusOK,
		"/admin/site-files/ide/gadide.css":            http.StatusOK,
		"/admin/site-files/ide/api/ide/workspace":     http.StatusForbidden,
		"/admin/site-files/ide/api/ide/file?path=a.x": http.StatusForbidden,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", path, w.Code, want)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/editor", nil))
	if strings.Contains(w.Body.String(), "vx-gad-ide") {
		t.Errorf("the editor with no @get: %d", w.Code)
	}
}

// With Brand and LogoutURL: the header of the editor shows the admin's name
// and logo, and signs out.
func TestEditorBrand(t *testing.T) {
	var invalid error
	repo, _ := site(t)
	p := presets.New(i18n.New()).URIPrefix("/admin")
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	p.DataOperator(gorm2op.DataOperator(db))
	p.Permission(perm.New().AllowAll().SubjectsFunc(func(*http.Request) []string { return []string{"editor"} }))
	b := &Builder{Repo: repo, LogoutURL: func() string { return "/auth/logout" },
		Identity: func(*http.Request) (string, Author) { return "u1", Author{"Ana", "ana@x"} },
		Validate: func(context.Context, string) error { return invalid },
		Brand:    func(*web.EventContext) (string, string) { return "Zz Admin", "/system/logo.png" }}
	if err := b.Install(p); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	p.Build(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/editor", nil))
	for _, want := range []string{"Zz Admin", "src=&#39;/system/logo.png&#39;", "data-editor-logout", "href=&#39;/auth/logout&#39;"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("the editor's header: no %q", want)
		}
	}
}

// The permissions of a path, recursive ("<static/*>"), with the page's: a deny
// of the path denies; an allow of the page allows; a deny of the page denies,
// whatever the path; with nothing of the page, an allow of the path allows.
func TestAllowedOpPaths(t *testing.T) {
	var invalid error
	r := httptest.NewRequest("GET", "/admin/site-files", nil)
	policy := func(effect, res string) *perm.PolicyBuilder {
		return perm.PolicyFor(perm.Anybody).WhoAre(effect).ToDo(perm.Anything).On(res)
	}

	// everything allowed, config/ denied for editing; creating denied on the
	// page, allowed under static/ — the page's deny wins
	pb := perm.New().AllowAll()
	pb.CreatePolicies(policy(perm.Denied, "admin:/site-files:<config/*>:!edit"),
		policy(perm.Denied, "admin:/site-files:!create"), policy(perm.Allowed, "admin:/site-files:<static/*>:!create"))
	_, _, _, b := appWith(t, &invalid, pb)
	for _, c := range []struct {
		op   IdeOp
		path string
		want bool
	}{
		{IdeEdit, "config/layout_config.gad", false},
		{IdeEdit, "config/sub/deep.gad", false}, // recursive
		{IdeEdit, "templates/main.gad", true},
		{IdeEdit, "", true},
		{IdeCreate, "static/new.css", false},
		{IdeCreate, "templates/new.gadx", false},
	} {
		if got := b.AllowedOp(r, c.op, c.path); got != c.want {
			t.Errorf("%s %q: %v", opPerms[c.op], c.path, got)
		}
	}

	// only under static/: nothing of the page, editing allowed of static/
	pb = perm.New()
	pb.CreatePolicies(policy(perm.Allowed, "admin:/site-files:@get"),
		policy(perm.Allowed, "admin:/site-files:<static/*>:!edit"))
	_, _, _, b = appWith(t, &invalid, pb)
	for p, want := range map[string]bool{"static/css/a.css": true, "static/x": true, "templates/main.gad": false, "": false} {
		if got := b.AllowedOp(r, IdeEdit, p); got != want {
			t.Errorf("only static/: %q: %v", p, got)
		}
	}
	if b.AllowedOp(r, IdeDelete, "static/css/a.css") {
		t.Error("only static/: deleting allowed with editing")
	}
	if !b.AllowedOp(r, IdeRead, "templates/main.gad") {
		t.Error("only static/: reading denied")
	}
}

// The WebDAV on the draft asks what the IDE asks, by its method.
func TestDavAllowed(t *testing.T) {
	var invalid error
	pb := perm.New()
	allow := func(res string) *perm.PolicyBuilder {
		return perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(res)
	}
	pb.CreatePolicies(allow("admin:/site-files:@get"), allow("admin:/site-files:!edit"), allow("admin:/site-files:!rename"))
	_, repo, _, b := appWith(t, &invalid, pb)
	if _, err := repo.Draft(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	req := func(method string) *http.Request { return httptest.NewRequest(method, "/x", nil) }
	for _, c := range []struct {
		method, p, dest string
		write, want     bool
	}{
		{"GET", "/index.gadx", "", false, true},
		{"PUT", "/index.gadx", "", true, true}, // there: !edit
		{"PUT", "/new.gadx", "", true, false},  // not there: !create
		{"MKCOL", "/dir", "", true, false},     // !create
		{"DELETE", "/index.gadx", "", true, false},
		{"MOVE", "/index.gadx", "/main.gadx", true, true},       // in its folder: !rename
		{"MOVE", "/index.gadx", "/sub/index.gadx", true, false}, // to another: !move
		{"COPY", "/index.gadx", "/copy.gadx", true, false},      // !create
		{"PROPPATCH", "/index.gadx", "", true, true},            // !edit
	} {
		if got := b.DavAllowed(req(c.method), c.p, c.dest, c.write); got != c.want {
			t.Errorf("%s %s %s: %v", c.method, c.p, c.dest, got)
		}
	}
}

// The examples of the documentation (user_docs …/05-permissions, "Examples by
// path"), each its policies on the page's resource out of its group, do what
// it says — the page in a group of the menu.
func TestPermissionExamples(t *testing.T) {
	var invalid error
	r := httptest.NewRequest("GET", "/admin/site-files", nil)
	// the page in a group, the policies out of it — by its unique name, what
	// admin.page("/site-files").uniqueResource is
	const res = "admin:/site-files:"
	type rule struct{ effect, perm string }
	type check struct {
		op   IdeOp
		path string
		want bool
	}
	for _, ex := range []struct {
		name   string
		rules  []rule
		checks []check
	}{
		{"only the styles", []rule{{perm.Allowed, "@get"}, {perm.Allowed, "<static/css/*>:!edit"}, {perm.Allowed, "<static/css/*>:!create"}},
			[]check{{IdeEdit, "static/css/site.css", true}, {IdeCreate, "static/css/new.css", true}, {IdeEdit, "static/js/a.js", false},
				{IdeEdit, "templates/main.gad", false}, {IdeDelete, "static/css/site.css", false}, {IdeRead, "templates/main.gad", true}}},
		{"all but config, read only", []rule{{perm.Allowed, "*"}, {perm.Denied, "<config/*>:!*"}},
			[]check{{IdeEdit, "templates/main.gad", true}, {IdeDelete, "static/a.css", true}, {IdeEdit, "config/layout_config.gad", false},
				{IdeCreate, "config/new.gad", false}, {IdeDelete, "config/layout_config.gad", false}, {IdeRead, "config/layout_config.gad", true}}},
		{"images into static/img", []rule{{perm.Allowed, "@get"}, {perm.Allowed, "<static/img/*>:!import"},
			{perm.Allowed, "<static/img/*>:!create"}, {perm.Allowed, "<static/img/*>:!edit"}},
			[]check{{IdeImport, "static/img/logo.png", true}, {IdeCreate, "static/img/logo.png", true}, {IdeImport, "static/css/a.css", false},
				{IdeImport, "", false}}},
		{"layouts never deleted nor moved", []rule{{perm.Allowed, "*"}, {perm.Denied, "<templates/layouts/*>:!delete"},
			{perm.Denied, "<templates/layouts/*>:!move"}, {perm.Denied, "<templates/layouts/*>:!rename"}},
			[]check{{IdeDelete, "templates/layouts/default.gadx", false}, {IdeMove, "templates/layouts/default.gadx", false},
				{IdeRename, "templates/layouts/default.gadx", false}, {IdeEdit, "templates/layouts/default.gadx", true},
				{IdeDelete, "templates/main.gad", true}}},
		{"rename and move inside static", []rule{{perm.Allowed, "@get"}, {perm.Allowed, "<static/*>:!rename"}, {perm.Allowed, "<static/*>:!move"}},
			[]check{{IdeMove, "static/a.css", true}, {IdeMove, "static/css/a.css", true}, {IdeMove, "templates/a.css", false},
				{IdeRename, "static/a.css", true}, {IdeRename, "config/x.gad", false}}},
		{"a single file", []rule{{perm.Allowed, "@get"}, {perm.Allowed, "<config/layout_config.gad>:!edit"}},
			[]check{{IdeEdit, "config/layout_config.gad", true}, {IdeEdit, "config/other.gad", false}}},
	} {
		pb := perm.New()
		for _, ru := range ex.rules {
			pb.CreatePolicies(perm.PolicyFor(perm.Anybody).WhoAre(ru.effect).ToDo(perm.Anything).On(res + ru.perm))
		}
		_, _, _, b := appWith(t, &invalid, pb, "site")
		for _, c := range ex.checks {
			if got := b.AllowedOp(r, c.op, c.path); got != c.want {
				t.Errorf("%s: %s %q: %v", ex.name, opPerms[c.op], c.path, got)
			}
		}
	}
	// a move asks both paths: out of static/ is denied
	pb := perm.New()
	pb.CreatePolicies(perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(res+"<static/*>:!move"),
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(res+"@get"))
	_, _, _, b := appWith(t, &invalid, pb, "site")
	needs := asks("rename", &ideBody{Path: "static/a.css", To: "templates/a.css"}, "")
	allowed := true
	for _, n := range needs {
		allowed = allowed && b.AllowedOp(r, n.Op, n.Path)
	}
	if allowed {
		t.Error("a move out of static/ allowed")
	}
}

// In a group of the menu the page has two resources: by the group
// ("admin:site/:/site-files:") and by its unique name, out of the group
// ("admin:/site-files:"), which decides first — for the page's actions and
// for the paths alike.
func TestPermissionsByUniqueName(t *testing.T) {
	var invalid error
	r := httptest.NewRequest("GET", "/admin/site/site-files", nil)
	const group, unique = "admin:site/:/site-files:", "admin:/site-files:"
	policy := func(effect, res string) *perm.PolicyBuilder {
		return perm.PolicyFor(perm.Anybody).WhoAre(effect).ToDo(perm.Anything).On(res)
	}
	_, _, _, b := appWith(t, &invalid, perm.New(), "site")
	v := b.Page().Page().ActionVerifier(r, "!edit")
	if v.Resource() != group || v.PreferredResource() != unique {
		t.Fatalf("the resources: %q, %q", v.Resource(), v.PreferredResource())
	}
	for _, c := range []struct {
		name     string
		policies []*perm.PolicyBuilder
		op       IdeOp
		path     string
		want     bool
	}{
		{"the group allows", []*perm.PolicyBuilder{policy(perm.Allowed, group+"!edit")}, IdeEdit, "a.css", true},
		{"the unique name denies over the group", []*perm.PolicyBuilder{policy(perm.Allowed, group+"!edit"),
			policy(perm.Denied, unique+"!edit")}, IdeEdit, "a.css", false},
		{"the unique name allows over the group", []*perm.PolicyBuilder{policy(perm.Denied, group+"!edit"),
			policy(perm.Allowed, unique+"!edit")}, IdeEdit, "a.css", true},
		{"a path denied by the unique name, the group allowing", []*perm.PolicyBuilder{policy(perm.Allowed, group+"*"),
			policy(perm.Denied, unique+"<config/*>:!edit")}, IdeEdit, "config/x.gad", false},
		{"a path allowed by the unique name, nothing of the page", []*perm.PolicyBuilder{
			policy(perm.Allowed, unique+"<static/*>:!edit")}, IdeEdit, "static/a.css", true},
		{"a path allowed by the group, the unique name denying the page", []*perm.PolicyBuilder{
			policy(perm.Allowed, group+"<static/*>:!edit"), policy(perm.Denied, unique+"!edit")}, IdeEdit, "static/a.css", false},
	} {
		pb := perm.New()
		pb.CreatePolicies(c.policies...)
		_, _, _, b := appWith(t, &invalid, pb, "site")
		if got := b.AllowedOp(r, c.op, c.path); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// The tab Git, to whoever may (!git): a section each repository — the
// draft's, the site's —, its URL, the clone, the permissions it asks, each
// marked had (✓) or not (✗) — the site's to whoever may not publish too, its
// !publish ✗ —, and the hook.
func TestPageGit(t *testing.T) {
	var invalid error
	page := func(policies ...*perm.PolicyBuilder) string {
		pb := perm.New().AllowAll()
		pb.CreatePolicies(policies...)
		h, _, _, b := appWith(t, &invalid, pb)
		b.GitURL = func(_ *http.Request, draft string) string {
			if draft != "" {
				return "https://example.com/admin/site-files-draft.git"
			}
			return "https://example.com/admin/site-files.git"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
		return strings.NewReplacer("&#39;", "'", `\u003c`, "<", `\u003e`, ">").Replace(w.Body.String())
	}
	deny := func(res string) *perm.PolicyBuilder {
		return perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(perm.Anything).On(res)
	}
	section := func(body, kind string) string {
		i := strings.Index(body, "data-git-repo='"+kind+"'")
		if i < 0 {
			return ""
		}
		rest := body[i+1:]
		if j := strings.Index(rest, "data-git-repo="); j >= 0 {
			rest = rest[:j]
		}
		return rest
	}
	permOK := func(sec, p string) string {
		i := strings.Index(sec, "data-git-perm='"+p+"'")
		if i < 0 {
			return "none"
		}
		rest := sec[i:]
		j := strings.Index(rest, "data-git-perm-ok=")
		if j < 0 {
			return "none"
		}
		if strings.HasPrefix(rest[j:], "data-git-perm-ok='true'") {
			return "ok"
		}
		return "no"
	}

	all := page()
	if !strings.Contains(all, "Git") || !strings.Contains(all, "data-git-repo='draft'") || !strings.Contains(all, "data-git-repo='site'") {
		t.Fatalf("the tab Git, its sections:\n%.400s", all)
	}
	draft, site := section(all, "draft"), section(all, "site")
	for _, want := range []string{"example.com/admin/site-files-draft.git", "git clone https://example.com/admin/site-files-draft.git",
		"admin:/site-files:!git", "admin:/site-files:@get", "admin:/site-files:!edit", "commit-msg"} {
		if !strings.Contains(draft, want) {
			t.Errorf("the draft's section: no %q", want)
		}
	}
	if strings.Contains(draft, "!publish") || !strings.Contains(site, "admin:/site-files:!publish") ||
		!strings.Contains(site, "example.com/admin/site-files.git") {
		t.Error("the site's section: its URL, !publish its own")
	}
	// all of them, one permission, to copy
	if !strings.Contains(draft, "admin:/site-files:{@get,!git,!create,!edit,!rename,!move,!delete}") ||
		!strings.Contains(site, "admin:/site-files:{@get,!git,!create,!edit,!rename,!move,!delete,!publish}") {
		t.Error("all the permissions, one: not shown")
	}
	if permOK(draft, "!git") != "ok" || permOK(site, "!publish") != "ok" {
		t.Error("a permission had not marked ✓")
	}

	// no !publish: the site's shown, its !publish ✗; the draft's all ✓
	got := page(deny("admin:/site-files:!publish"))
	if site := section(got, "site"); site == "" || permOK(site, "!publish") != "no" || permOK(site, "!git") != "ok" {
		t.Error("with no !publish: the site's section, its !publish ✗")
	}
	if permOK(section(got, "draft"), "!git") != "ok" {
		t.Error("with no !publish: the draft's !git")
	}
	// no !edit: ✗ in both
	got = page(deny("admin:/site-files:!edit"))
	if permOK(section(got, "draft"), "!edit") != "no" || permOK(section(got, "site"), "!edit") != "no" {
		t.Error("with no !edit: not ✗")
	}
	// no !git: no tab
	if got := page(deny("admin:/site-files:!git")); strings.Contains(got, "data-git-repo") || strings.Contains(got, "example.com") {
		t.Error("with no !git: the tab shown")
	}
}

// The language of a file, as the code viewer highlights its diff in it.
func TestCodeLanguage(t *testing.T) {
	for path, want := range map[string]string{
		"templates/comps.gadx": "gadx", "config/layout_config.gad": "gad", "a/b.gadt": "gadt",
		"config/locale_messages.yaml": "yaml", "x.yml": "yaml", "README.md": "markdown",
		"static/a.css": "css", "static/js/app.js": "javascript", "index.html": "markup",
		"Dockerfile": "docker", "Makefile": "makefile", "data.json": "json", "LICENSE": "",
		"img/logo.png": "",
	} {
		if got := CodeLanguage(path); got != want {
			t.Errorf("CodeLanguage(%q) = %q, want %q", path, got, want)
		}
	}
}

// The changes, browsed: the page sends the tree's summary only — no
// content —, and how to ask for a file's diff (:load); the event answers a
// tab with the diff of a change (content.value), or with why it has none
// (content.error); the card is drawn again by its event (a file saved in the
// IDE meanwhile is there).
func TestDiffBrowserEvents(t *testing.T) {
	var invalid error
	h, repo, _ := app(t, &invalid)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	if w.Code != 200 {
		t.Fatalf("the page: %d", w.Code)
	}
	draft := filepath.Join(repo.DraftsDir, "u1")
	if err := os.WriteFile(filepath.Join(draft, "index.gadx"), []byte("brand new body\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	event := func(name string, query ...[2]string) map[string]any {
		t.Helper()
		b := multipartestutils.NewMultipartBuilder().PageURL("/admin/site-files").EventFunc(name)
		for _, q := range query {
			b = b.Query(q[0], q[1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, b.BuildEventFuncRequest())
		var r map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
		return r
	}

	// the card, drawn again: the file saved meanwhile in its summary
	r := event(eventDraft)
	card := fmt.Sprint(r["updatePortals"])
	if !strings.Contains(card, "vx-diff-browser") || !strings.Contains(card, "index.gadx") ||
		!strings.Contains(card, ":load") || !strings.Contains(card, eventDiff) {
		t.Fatalf("the card: %.600s", card)
	}
	if strings.Contains(card, "brand new body") {
		t.Error("the summary has the file's content")
	}

	// a tab asks for its file's diff
	r = event(eventDiff, [2]string{"path", "index.gadx"}, [2]string{"status", "M"})
	script, _ := r["runScript"].(string)
	if !strings.HasPrefix(script, "content.value = ") || !strings.Contains(script, "brand new body") ||
		!strings.Contains(script, `"old":"old\n"`) || !strings.Contains(script, `"added":[1]`) {
		t.Errorf("the diff: %s", script)
	}
	// a file not changed (committed or discarded meanwhile): why there is none
	r = event(eventDiff, [2]string{"path", "nothing.gadx"})
	if script, _ := r["runScript"].(string); !strings.HasPrefix(script, "content.error = ") {
		t.Errorf("a file not changed: %s", script)
	}
}

// A file edited in the diff browser is saved by its event as the IDE saves
// it: written in the draft (content.saved); a path of .git, or out of it,
// refused (content.error).
func TestDiffBrowserSave(t *testing.T) {
	var invalid error
	h, repo, _ := app(t, &invalid)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	draft := filepath.Join(repo.DraftsDir, "u1")

	save := func(path, content string) string {
		t.Helper()
		b := multipartestutils.NewMultipartBuilder().PageURL("/admin/site-files").EventFunc(eventSave).
			Query("path", path).AddField("content", content)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, b.BuildEventFuncRequest())
		var r map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		s, _ := r["runScript"].(string)
		return s
	}
	if s := save("index.gadx", "edited in the diff\n"); s != "content.saved = true" {
		t.Fatalf("saving: %s", s)
	}
	if b, _ := os.ReadFile(filepath.Join(draft, "index.gadx")); string(b) != "edited in the diff\n" {
		t.Errorf("the draft has %q", b)
	}
	// a form ends its lines by CRLF: a file with \n keeps \n
	if s := save("index.gadx", "one\r\ntwo\r\n"); s != "content.saved = true" {
		t.Fatalf("saving: %s", s)
	}
	if b, _ := os.ReadFile(filepath.Join(draft, "index.gadx")); string(b) != "one\ntwo\n" {
		t.Errorf("the line endings: %q", b)
	}
	for _, bad := range []string{".git/config", "../outside.gadx", ""} {
		if s := save(bad, "x"); !strings.HasPrefix(s, "content.error = ") {
			t.Errorf("%q: %s", bad, s)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(draft), "outside.gadx")); err == nil {
		t.Error("a file written out of the draft")
	}
}

// The IDE's Changes and Git panels: the workspace says it is in git; the
// summary, a file's diff and its save, by the IDE's API (api/ide/git/…), as
// the IDE's own operations ask; the branches and commits, gad's (read only).
func TestIDEChanges(t *testing.T) {
	var invalid error
	h, repo, _ := app(t, &invalid)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	draft := filepath.Join(repo.DraftsDir, "u1")
	if err := os.WriteFile(filepath.Join(draft, "index.gadx"), []byte("changed in the IDE\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string) (int, map[string]any) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/admin/site-files/ide/api/ide/"+path, strings.NewReader(body)))
		var r map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &r)
		return w.Code, r
	}
	if _, r := call("GET", "workspace", ""); r["git"] != true {
		t.Errorf("the workspace: %v", r)
	}
	code, r := call("GET", "git/changes", "")
	if files, _ := r["files"].([]any); code != 200 || len(files) != 1 || files[0].(map[string]any)["path"] != "index.gadx" {
		t.Fatalf("the summary: %d %v", code, r)
	}
	code, r = call("GET", "git/diff?path=index.gadx", "")
	if code != 200 || r["old"] != "old\n" || r["new"] != "changed in the IDE\n" {
		t.Errorf("the diff: %d %v", code, r)
	}
	if code, _ := call("GET", "git/diff?path=nothing.gadx", ""); code != 404 {
		t.Errorf("a file not changed: %d", code)
	}
	code, r = call("POST", "git/save", `{"path":"index.gadx","content":"saved\r\nhere\r\n"}`)
	if code != 200 || r["saved"] != true {
		t.Fatalf("saving: %d %v", code, r)
	}
	if b, _ := os.ReadFile(filepath.Join(draft, "index.gadx")); string(b) != "saved\nhere\n" {
		t.Errorf("the draft has %q", b)
	}
	if code, _ := call("POST", "git/save", `{"path":".git/config","content":"x"}`); code != 403 {
		t.Errorf("saving .git: %d", code)
	}

	// the Git panel: gad's IDE on the draft
	code, r = call("GET", "git/branches", "")
	if bs, _ := r["branches"].([]any); code != 200 || len(bs) == 0 {
		t.Fatalf("the branches: %d %v", code, r)
	}
	code, r = call("GET", "git/log?ref=HEAD", "")
	cs, _ := r["commits"].([]any)
	if code != 200 || len(cs) == 0 {
		t.Fatalf("the log: %d %v", code, r)
	}
	hash, _ := cs[0].(map[string]any)["hash"].(string)
	if code, r = call("GET", "git/commit?hash="+hash, ""); code != 200 || r["hash"] != hash {
		t.Errorf("the commit: %d %v", code, r)
	}
	if code, _ := call("GET", "git/file?hash="+hash+"&path=.git/config", ""); code != 403 {
		t.Errorf("a file of .git: %d", code)
	}
	if code, _ := call("POST", "git/log", ""); code != 405 {
		t.Errorf("a log posted: %d", code)
	}
	if code, _ := call("GET", "git/nothing", ""); code != 404 {
		t.Errorf("an unknown route: %d", code)
	}
}

// The commits as a permission of their own (CommitsPermission): denied, no
// history; a commit of another, refused; one of the user's own — made in
// the repository after the draft was cloned: brought from its origin —,
// seen; the editor's ?commit= given to the IDE (a hash only).
func TestIDECommitsPermission(t *testing.T) {
	var invalid error
	pb := perm.New().AllowAll()
	pb.CreatePolicies(perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(perm.Anything).On("admin:/site-files:" + presets.ActionPerm(ActionViewCommits)))
	h, repo, served, b := appWith(t, &invalid, pb)
	b.ide.Commits = b.commitsAllowed
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	call := func(path string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/ide/api/ide/"+path, nil))
		return w.Code
	}
	// the served repository by its own work tree (its core.worktree another machine's)
	g := func(args ...string) (string, error) {
		return git(context.Background(), served, append([]string{"--work-tree=" + served}, args...)...)
	}
	first, err := g("rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	first = strings.TrimSpace(first)
	if code := call("git/log?ref=HEAD"); code != 403 {
		t.Errorf("the log, denied: %d", code)
	}
	if code := call("git/commit?hash=" + first); code != 403 {
		t.Errorf("another's commit: %d", code)
	}
	if code := call("git/branches"); code != 200 {
		t.Errorf("the branches: %d", code)
	}
	// a commit of Ana (the user), in the repository after the draft
	os.WriteFile(filepath.Join(served, "index.gadx"), []byte("by ana\n"), 0o644)
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=Ana", "-c", "user.email=ANA@x", "commit", "--quiet", "-m", "hers"}} {
		if _, err := g(args...); err != nil {
			t.Fatal(err)
		}
	}
	hers, _ := g("rev-parse", "HEAD")
	hers = strings.TrimSpace(hers)
	if code := call("git/commit?hash=" + hers); code != 200 {
		t.Errorf("her own commit: %d", code)
	}
	if code := call("git/file?hash=" + hers + "&path=index.gadx"); code != 200 {
		t.Errorf("a file of her own commit: %d", code)
	}
	if code := call("git/commit?hash=not-a-hash"); code != 400 {
		t.Errorf("not a hash: %d", code)
	}
	_ = repo

	// the editor on a commit
	for q, want := range map[string]string{"?commit=" + hers[:12]: `commit="` + hers[:12] + `"`, "?commit=x;y": ""} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files/editor"+q, nil))
		body := w.Body.String()
		if want != "" && !strings.Contains(body, "commit=&#39;"+hers[:12]) && !strings.Contains(body, want) {
			t.Errorf("%s: not given to the IDE", q)
		}
		if want == "" && strings.Contains(body, "x;y") {
			t.Errorf("%s: given", q)
		}
	}
}
