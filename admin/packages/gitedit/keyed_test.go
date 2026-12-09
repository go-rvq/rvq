package gitedit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	fs_tools "github.com/go-rvq/rvq/admin/packages/fs-tools"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// keyedApp is the admin with an editor by key (Path /pubs): the repositories
// "a" and "b" (each a site of its own), what u1 may do on each by actions,
// "slug-a" another name of "a" by git; and its server of git.
type keyedApp struct {
	h       http.Handler
	b       *Builder
	repos   map[string]*Repo
	served  map[string]string
	actions map[string][]string
	git     string
	fsb     *fs_tools.Builder
}

func newKeyedApp(t *testing.T) *keyedApp {
	t.Helper()
	a := &keyedApp{repos: map[string]*Repo{}, served: map[string]string{}, actions: map[string][]string{}}
	for _, k := range []string{"a", "b"} {
		a.repos[k], a.served[k] = site(t)
	}
	all := []string{ActionRead, ActionCreate, ActionEdit, ActionRename, ActionMove, ActionDelete, ActionImport,
		ActionGit, ActionCommit, ActionUpdate, ActionPublish, ActionDiscard, ActionReset, ActionPreview, ActionShare}
	a.actions["a"] = all
	a.actions["b"] = []string{ActionRead}
	p := presets.New(i18n.New()).URIPrefix("/admin")
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	p.DataOperator(gorm2op.DataOperator(db))
	// the page's own permissions allow all: the actions of each key decide
	p.Permission(perm.New().AllowAll().SubjectsFunc(func(*http.Request) []string { return []string{"editor"} }))
	a.b = &Builder{Name: "pubs", Path: "/pubs", PreviewPath: "/pubs-preview",
		Identity: func(*http.Request) (string, Author) { return "u1", Author{"Ana", "ana@x"} },
		RepoOf: func(_ *http.Request, key string) (*Repo, error) {
			if r := a.repos[key]; r != nil {
				return r, nil
			}
			return nil, ErrNoRepo
		},
		ActionsOf: func(_ *http.Request, key string) []string { return a.actions[key] },
		KeyOf: func(_ *http.Request, k string) (string, bool) {
			k = strings.TrimPrefix(k, "slug-")
			return k, a.repos[k] != nil
		},
		Preview: func(w http.ResponseWriter, r *http.Request, d *Draft, prefix string) {
			b, _ := os.ReadFile(filepath.Join(d.Dir, "index.gadx"))
			w.Write([]byte(prefix + " " + d.RepoKey + RepoKeyOf(r.Context()) + " " + r.URL.Path + " " + string(b)))
		},
		DB: db,
	}
	if err := a.b.Install(p); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	p.Build(mux)
	a.h = mux
	a.fsb, err = fs_tools.New(p, p.I18n(), nil)
	if err != nil {
		t.Fatal(err)
	}
	a.fsb.AddGitRepo(a.b.GitRepo("pubs")).AddGitRepo(a.b.DraftsGitRepo("pubs-drafts"))
	srv := httptest.NewServer(a.fsb.GitHandler())
	t.Cleanup(srv.Close)
	a.git = srv.URL
	return a
}

func (a *keyedApp) do(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

// action does the action of the page of the repository key.
func (a *keyedApp) action(key, action string, form ...[2]string) *httptest.ResponseRecorder {
	mb := multipartestutils.NewMultipartBuilder().PageURL("/admin/pubs/"+key).EventFunc(actions.DoAction).
		Query(presets.ParamAction, action)
	for _, f := range form {
		mb = mb.AddField(f[0], f[1])
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, mb.BuildEventFuncRequest())
	return w
}

// An editor by key: a page of each repository (none in the menu), its
// links under its key; the IDE writes the draft of the user in the
// repository of the key only; committed and published there, the other
// untouched; its preview under its key, the key told; a repository the user
// may only read: its page, no writing, no publishing; one of no key, or of
// no actions, nothing.
func TestKeyedEditor(t *testing.T) {
	a := newKeyedApp(t)
	if got := a.b.PageURL("a"); got != "/admin/pubs/a" {
		t.Errorf("PageURL: %q", got)
	}
	w := a.do("GET", "/admin/pubs/a", "")
	if body := w.Body.String(); w.Code != 200 || !strings.Contains(body, "/admin/pubs/a/editor") {
		t.Fatalf("the page of a: %d %.300s", w.Code, body)
	}
	if w := a.do("GET", "/admin/pubs/a/editor", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "base=&#39;/admin/pubs/a/ide/&#39;") {
		t.Errorf("the editor of a: %d", w.Code)
	}
	// the IDE of a: its draft
	if w := a.do("PUT", "/admin/pubs/a/ide/api/ide/file", `{"path":"index.gadx","content":"of a\n"}`); w.Code != 200 {
		t.Fatalf("the IDE of a writing: %d %s", w.Code, w.Body.String())
	}
	if got, _ := os.ReadFile(filepath.Join(a.repos["a"].DraftsDir, "u1", "index.gadx")); string(got) != "of a\n" {
		t.Errorf("the draft of a: %q", got)
	}
	if _, err := os.Stat(filepath.Join(a.repos["b"].DraftsDir, "u1")); err == nil {
		t.Error("a draft of b made by the IDE of a")
	}
	// the preview of the draft of a, under its key
	if w := a.do("GET", "/admin/pubs-preview/a/x", ""); w.Body.String() != "/admin/pubs-preview/a aa /x of a\n" {
		t.Errorf("the preview of a: %d %q", w.Code, w.Body.String())
	}
	// committed and published in a; b as it was
	a.action("a", ActionCommit, [2]string{"Message", "a change"})
	d, _ := a.repos["a"].Draft(context.Background(), "u1")
	if log, _ := d.Log(context.Background(), 1); len(log) == 0 || log[0].Subject != "a change" {
		t.Fatalf("not committed in a: %+v", log)
	}
	a.action("a", ActionPublish)
	if got, _ := os.ReadFile(filepath.Join(a.served["a"], "index.gadx")); string(got) != "of a\n" {
		t.Errorf("a published: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(a.served["b"], "index.gadx")); string(got) != "old\n" {
		t.Errorf("b changed: %q", got)
	}

	// b: read only — its page, not the writing of its IDE, not publishing
	if w := a.do("GET", "/admin/pubs/b", ""); w.Code != 200 {
		t.Errorf("the page of b: %d", w.Code)
	}
	if w := a.do("PUT", "/admin/pubs/b/ide/api/ide/file", `{"path":"index.gadx","content":"of b\n"}`); w.Code != http.StatusForbidden {
		t.Errorf("the IDE of b writing: %d", w.Code)
	}
	a.action("b", ActionPublish)
	if got, _ := os.ReadFile(filepath.Join(a.served["b"], "index.gadx")); string(got) != "old\n" {
		t.Errorf("b published by who may only read: %q", got)
	}
	// no actions, or no repository: nothing
	a.actions["b"] = nil
	if w := a.do("GET", "/admin/pubs/b", ""); w.Code == 200 && strings.Contains(w.Body.String(), "/admin/pubs/b/editor") {
		t.Error("the page of b with no actions")
	}
	if w := a.do("GET", "/admin/pubs/b/ide/api/ide/tree", ""); w.Code == 200 {
		t.Errorf("the IDE of b with no actions: %d", w.Code)
	}
	if w := a.do("GET", "/admin/pubs/zz/ide/api/ide/tree", ""); w.Code == 200 {
		t.Errorf("the IDE of no repository: %d", w.Code)
	}
}

// Git of an editor by key: <base>/<key>.git the repository of the key (by
// another name of it too: KeyOf), <base>-drafts/<key>/<user>.git the draft
// of the user in it; a key of nothing, not found.
func TestKeyedGit(t *testing.T) {
	a := newKeyedApp(t)
	if got := a.fsb.GitKeyPath("pubs/"+fs_tools.GitKeyPathPattern, "slug-a"); got != "/admin/pubs/slug-a.git" {
		t.Errorf("GitKeyPath: %q", got)
	}
	root := t.TempDir()
	for _, c := range [][2]string{
		{"main", a.git + "/admin/pubs/slug-a.git"}, {"byid", a.git + "/admin/pubs/a.git"},
		{"draft", a.git + "/admin/pubs-drafts/a/u1.git"},
	} {
		name, url := c[0], c[1]
		if out, err := gitClient(root, "clone", "-q", url, filepath.Join(root, name)); err != nil {
			t.Fatalf("clone %s: %v %s", name, err, out)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(root, "main", "index.gadx")); string(got) != "old\n" {
		t.Errorf("the clone of a: %q", got)
	}
	if _, err := os.Stat(filepath.Join(a.repos["a"].DraftsDir, "u1", ".git")); err != nil {
		t.Errorf("the draft of a not made by its clone: %v", err)
	}
	if _, err := os.Stat(filepath.Join(a.repos["b"].DraftsDir, "u1")); err == nil {
		t.Error("a draft of b made by the clone of a's")
	}
	if out, err := gitClient(root, "ls-remote", a.git+"/admin/pubs/zz.git"); err == nil {
		t.Errorf("a key of nothing: %s", out)
	}
	// b: read only — cloned, not pushed (no !git)
	if out, err := gitClient(root, "clone", "-q", a.git+"/admin/pubs/b.git", filepath.Join(root, "b")); err == nil {
		t.Errorf("b cloned with no !git: %s", out)
	}
}

// The sharings of a draft of an editor by key: of the repository of its
// key — shared in a, not in b.
func TestKeyedShares(t *testing.T) {
	a := newKeyedApp(t)
	ra := withRepoKey(httptest.NewRequest("GET", "/", nil), "a")
	rb := withRepoKey(httptest.NewRequest("GET", "/", nil), "b")
	if _, err := a.b.Share(a.b.repoCtx(ra), "u1", "u2", "u1", nil); err != nil {
		t.Fatal(err)
	}
	if !a.b.sharedWithIn(context.Background(), a.b.repoName(ra), "u1", "u2") {
		t.Error("not shared in a")
	}
	if a.b.sharedWithIn(context.Background(), a.b.repoName(rb), "u1", "u2") {
		t.Error("shared in b")
	}
	if shares, _ := a.b.SharesOf(a.b.repoCtx(rb), "u1"); len(shares) != 0 {
		t.Errorf("the sharings of b: %d", len(shares))
	}
	if shares, _ := a.b.SharesOf(a.b.repoCtx(ra), "u1"); len(shares) != 1 || shares[0].Repo != "pubs/a" {
		t.Errorf("the sharings of a: %+v", shares)
	}
}
