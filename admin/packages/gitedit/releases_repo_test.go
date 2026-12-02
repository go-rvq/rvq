package gitedit

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	fs_tools "github.com/go-rvq/rvq/admin/packages/fs-tools"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/packages/backup"
	"github.com/go-rvq/rvq/x/perm"
)

// releasesRepo is a repository served by releases, opened: a bare
// repository of one commit (index.gadx "old"), the link public in root.
func releasesRepo(t *testing.T) (repo *Repo, root string) {
	t.Helper()
	s, commit := releasesSite(t)
	commit(map[string]string{"index.gadx": "old\n"})
	root = filepath.Dir(s.GitDir)
	repo, err := OpenReleases(context.Background(), s.GitDir, s.Link, s.Dir, filepath.Join(root, "drafts"), 3)
	if err != nil {
		t.Fatal(err)
	}
	return repo, root
}

// Opened, the release of the branch linked; a draft published: the release
// of its commit made, the link swapped to it, the branch moved; the site
// always clean.
func TestReleasesRepoPublish(t *testing.T) {
	ctx := context.Background()
	repo, _ := releasesRepo(t)
	if got := read(t, filepath.Join(repo.WorkTree, "index.gadx")); got != "old\n" {
		t.Fatalf("the first release: %q", got)
	}
	if repo.Branch != "main" {
		t.Errorf("branch %q", repo.Branch)
	}
	d, err := repo.Draft(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d.Dir, "index.gadx"), []byte("new\n"), 0o644)
	if _, err := d.Commit(ctx, "edit", Author{Name: "u", Email: "u@x"}); err != nil {
		t.Fatal(err)
	}
	if err := d.Publish(ctx); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(repo.WorkTree, "index.gadx")); got != "new\n" {
		t.Errorf("published: %q", got)
	}
	head, _ := repo.Head(ctx)
	if cur, _ := repo.Releases.Current(); cur != head {
		t.Errorf("the link %s, the branch %s", cur, head)
	}
	if list, _ := repo.Releases.List(); len(list) != 2 {
		t.Errorf("releases: %+v", list)
	}
	if err := repo.SiteClean(ctx); err != nil {
		t.Errorf("clean: %v", err)
	}
	if log, err := repo.Log(ctx, 5); err != nil || len(log) != 2 {
		t.Errorf("log: %v %v", log, err)
	}

	// opened again: the link kept
	again, err := OpenReleases(ctx, repo.GitDir, repo.WorkTree, repo.Releases.Dir, repo.DraftsDir, 3)
	if err != nil {
		t.Fatal(err)
	}
	if cur, _ := again.Releases.Current(); cur != head {
		t.Errorf("reopened: %s", cur)
	}
}

// The backup of a repository by releases: the bare repository at
// public/.git, the index of the branch made (the client checks the files
// out of it), no file warned of (nothing out of git), not the releases.
func TestReleasesRepoBackup(t *testing.T) {
	repo, root := releasesRepo(t)
	b, err := backup.New(backup.Options{Root: root, Dir: filepath.Join(t.TempDir(), "states")})
	if err != nil {
		t.Fatal(err)
	}
	b.Source("site-files", repo.BackupSource())
	st := &backup.State{ID: "s"}
	if err := b.BuildState(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	m, err := b.Manifest("s")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"public/.git/HEAD", "public/.git/config", "public/.git/index"} {
		if _, ok := m.Find(p); !ok {
			t.Errorf("%s not in the state", p)
		}
	}
	for _, e := range m.Entries {
		if strings.Contains(e.Path, "site-releases") || e.Path == "public/index.gadx" {
			t.Errorf("%s in the state", e.Path)
		}
	}
	if got := m.Header.Meta; got["site-files.git"] != "public/.git" || got["site-files.worktree"] != "public" || got["site-files.branch"] != "main" {
		t.Errorf("meta %v", got)
	}
	if w := st.Result.Sources[0].Warnings; len(w) != 0 {
		t.Errorf("warnings %v", w)
	}
}

// A push by the admin's git to a repository by releases: its commit's
// release made and linked; files that do not work refused — the link and
// the branch as they were.
func TestReleasesRepoPush(t *testing.T) {
	ctx := context.Background()
	repo, _ := releasesRepo(t)
	var invalid error
	_, b := appOn(t, repo, &invalid, allowAll(), nil)
	p := presets.New(i18n.New()).URIPrefix("/admin")
	fsb, err := fs_tools.New(p, p.I18n(), nil)
	if err != nil {
		t.Fatal(err)
	}
	fsb.AddGitRepo(b.GitRepo("site-files"))
	srv := httptest.NewServer(fsb.GitHandler())
	t.Cleanup(srv.Close)
	w := httptest.NewRecorder()
	b.serveHook(w, httptest.NewRequest("GET", srv.URL+"/admin/site-files/commit-msg", nil))
	testHook = w.Body.String()
	t.Cleanup(func() { testHook = "" })

	root := t.TempDir()
	clone := filepath.Join(root, "clone")
	mustGit(t, root, "clone", "-q", srv.URL+fsb.GitPath("site-files"), clone)
	commitFile(t, clone, "index.gadx", "pushed\n")
	if out, err := gitClient(clone, "push", "origin", "main"); err != nil {
		t.Fatalf("the push: %v\n%s", err, out)
	}
	if got := read(t, filepath.Join(repo.WorkTree, "index.gadx")); got != "pushed\n" {
		t.Errorf("the site after the push: %q", got)
	}
	head, _ := repo.Head(ctx)
	if cur, _ := repo.Releases.Current(); cur != head || strings.TrimSpace(mustGit(t, clone, "rev-parse", "HEAD")) != head {
		t.Errorf("the link %s, the branch %s", cur, head)
	}

	invalid = errors.New("index.gadx:1: broken template")
	commitFile(t, clone, "index.gadx", "broken\n")
	if out, err := gitClient(clone, "push", "origin", "main"); err == nil || !strings.Contains(out, "broken template") {
		t.Errorf("a push of files that do not work: %v\n%s", err, out)
	}
	if cur, _ := repo.Releases.Current(); cur != head {
		t.Errorf("a push refused swapped the link: %s", cur)
	}
	if h, _ := repo.Head(ctx); h != head {
		t.Error("a push refused moved the branch")
	}
}

// The page of a repository by releases: the tab of the releases, the
// current marked; going back to the one before — the link swapped, the
// branch as it was, said —; refused with no !rollback.
func TestReleasesPage(t *testing.T) {
	ctx := context.Background()
	repo, _ := releasesRepo(t)
	first, _ := repo.Head(ctx)
	var invalid error
	h, _ := appOn(t, repo, &invalid, allowAll(), nil)
	doAction(h, ActionCommit, nil, nil) // the draft made
	draft := filepath.Join(repo.DraftsDir, "u1")
	os.WriteFile(filepath.Join(draft, "index.gadx"), []byte("second\n"), 0o644)
	doAction(h, ActionCommit, nil, [][2]string{{"Message", "second"}})
	doAction(h, ActionPublish, nil, nil)
	second, _ := repo.Head(ctx)
	if second == first {
		t.Fatal("not published")
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin/site-files", nil))
	body := w.Body.String()
	for _, want := range []string{"data-releases-tab", "data-release-current", "data-rollback=&#39;" + first} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in the page", want)
		}
	}

	w = doAction(h, ActionRollback, [][2]string{{"commit", first}}, nil)
	if cur, _ := repo.Releases.Current(); cur != first {
		t.Fatalf("not rolled back: %s %.300s", cur, w.Body.String())
	}
	if h, _ := repo.Head(ctx); h != second {
		t.Error("the branch moved")
	}
	if got := read(t, filepath.Join(repo.WorkTree, "index.gadx")); got != "old\n" {
		t.Errorf("the site after going back: %q", got)
	}
	if !strings.Contains(w.Body.String(), "data-release-behind") {
		t.Error("the branch ahead not said")
	}

	// no !rollback: refused
	h2, _ := appOn(t, repo, &invalid, allowAll(policyOn(perm.Denied, "admin:/site-files:!rollback")), nil)
	doAction(h2, ActionRollback, [][2]string{{"commit", second}}, nil)
	if cur, _ := repo.Releases.Current(); cur != first {
		t.Errorf("rolled back with no !rollback: %s", cur)
	}
}
