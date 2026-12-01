package backup

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/packages/gitedit"
	"github.com/go-rvq/rvq/x/packages/backup/client"
)

// A repository in the state (gitedit's source): the client checks its
// worktree out of the index — the files not committed as they came —,
// trashes nothing of it again, and, the server's repository moved on,
// writes what changed and trashes what went; never by the server's config
// (a filter, a hook of it never run here). verify: the copy as its state,
// a file of the worktree changed or one more said.
func TestPullWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	b, root := setup(t, nil)
	b.p = nil
	site := filepath.Join(root, "site")
	gitDir := filepath.Join(root, ".site.git")
	marks := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = dir
		// none of the git running this (a hook's GIT_DIR, GIT_INDEX_FILE)
		cmd.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "GIT_") {
				cmd.Env = append(cmd.Env, e)
			}
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	write := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(site, p)), 0o755)
		os.WriteFile(filepath.Join(site, p), []byte(s), 0o644)
	}
	os.MkdirAll(site, 0o755)
	run(root, "init", "--quiet", "--initial-branch=main", "--separate-git-dir="+gitDir, site)
	write("a.txt", "A")
	write("dir/b.txt", "B")
	write(".gitattributes", "*.txt filter=evil\n")
	run(site, "add", ".")
	run(site, "commit", "--quiet", "-m", "first")
	// as on the server: core.worktree of another machine; and what would run
	// here if the client used the server's repository as it came
	run(site, "config", "filter.evil.smudge", "touch "+filepath.Join(marks, "smudge")+"; cat")
	run(site, "config", "core.worktree", "/nonexistent/host/app/site")
	os.MkdirAll(filepath.Join(gitDir, "hooks"), 0o755)
	os.WriteFile(filepath.Join(gitDir, "hooks/post-checkout"), []byte("#!/bin/sh\ntouch "+filepath.Join(marks, "hook")+"\n"), 0o755)
	os.WriteFile(filepath.Join(site, ".git"), []byte("gitdir: ../.site.git\n"), 0o644)
	// not committed: one changed, one new
	write("a.txt", "A changed")
	write("new.txt", "N")
	repo := &gitedit.Repo{GitDir: gitDir, WorkTree: site, Branch: "main", DraftsDir: filepath.Join(root, "drafts")}
	b.core.Source("site-files", repo.BackupSource())

	b.clientBase = "/admin/!backup"
	srv := httptest.NewServer(b.ClientHandler(nil))
	defer srv.Close()
	dest := t.TempDir()
	pull := func() *client.Report {
		t.Helper()
		s := queue(t, b, &BackupState{})
		if err := b.Build(context.Background(), s.ID); err != nil {
			t.Fatal(err)
		}
		r, err := client.Pull(context.Background(), client.Options{Base: srv.URL + b.clientBase, Key: "rk_1", State: s.ID, Dest: dest,
			Log: func(f string, a ...any) { t.Logf(f, a...) }})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(dest, "site", p))
		if err != nil {
			return "<none>"
		}
		return string(b)
	}
	verify := func() []string {
		t.Helper()
		v, err := client.Verify(context.Background(), client.VerifyOptions{Dest: dest})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range v.Problems {
			out = append(out, p.What+": "+p.Path)
		}
		return out
	}

	r := pull()
	if read("a.txt") != "A changed" || read("new.txt") != "N" || read("dir/b.txt") != "B" || read(".gitattributes") == "<none>" {
		t.Errorf("first: a %q, new %q, b %q", read("a.txt"), read("new.txt"), read("dir/b.txt"))
	}
	if r.CheckedOut != 2 || r.Trashed != 0 {
		t.Errorf("first: %+v", r)
	}
	if p := verify(); len(p) != 0 {
		t.Errorf("first, verify: %v", p)
	}
	// again: what was checked out stays, nothing trashed
	if r := pull(); r.Trashed != 0 || read("dir/b.txt") != "B" {
		t.Errorf("again: %+v", r)
	}

	// the server's repository moves on: a.txt committed, dir/b.txt gone,
	// c.txt new; new.txt deleted
	write("c.txt", "C")
	os.Remove(filepath.Join(site, "new.txt"))
	at := []string{"--git-dir=" + gitDir, "--work-tree=" + site}
	run(site, append(at, "rm", "--quiet", "dir/b.txt")...)
	run(site, append(at, "add", "a.txt", "c.txt")...)
	run(site, append(at, "commit", "--quiet", "-m", "second")...)
	r = pull()
	if read("a.txt") != "A changed" || read("c.txt") != "C" || read("dir/b.txt") != "<none>" || read("new.txt") != "<none>" {
		t.Errorf("moved on: a %q, c %q, b %q, new %q", read("a.txt"), read("c.txt"), read("dir/b.txt"), read("new.txt"))
	}
	if r.Trashed < 2 {
		t.Errorf("moved on: %+v", r)
	}
	if p := verify(); len(p) != 0 {
		t.Errorf("moved on, verify: %v", p)
	}

	// nothing of the server's config ran here
	for _, m := range []string{"smudge", "hook"} {
		if _, err := os.Stat(filepath.Join(marks, m)); err == nil {
			t.Errorf("the server's %s ran", m)
		}
	}

	// verify: a file of the worktree changed, one more, one of the state gone
	os.WriteFile(filepath.Join(dest, "site/c.txt"), []byte("tampered"), 0o644)
	os.WriteFile(filepath.Join(dest, "site/x.txt"), []byte("x"), 0o644)
	os.Remove(filepath.Join(dest, "public/b.txt"))
	got := strings.Join(verify(), "|")
	for _, want := range []string{"worktree: site/c.txt", "out of the state: site/x.txt", "missing: public/b.txt"} {
		if !strings.Contains(got, want) {
			t.Errorf("verify: no %q in %s", want, got)
		}
	}
}
