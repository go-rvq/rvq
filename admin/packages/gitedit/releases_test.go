package gitedit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// releasesSite is a bare repository and its releases, and commit, which
// commits files (name: content) and returns the commit's id.
func releasesSite(t *testing.T) (*Releases, func(files map[string]string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	ctx := context.Background()
	root := t.TempDir()
	work := filepath.Join(root, "work")
	bare := filepath.Join(root, "site-files.git")
	run := func(dir string, args ...string) string {
		t.Helper()
		out, err := git(ctx, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	os.MkdirAll(work, 0o755)
	run(root, "init", "--quiet", "--bare", "--initial-branch=main", bare)
	run(root, "init", "--quiet", "--initial-branch=main", work)
	run(work, "remote", "add", "origin", bare)
	commit := func(files map[string]string) string {
		t.Helper()
		for name, content := range files {
			p := filepath.Join(work, name)
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		run(work, "add", "-A")
		run(work, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "--allow-empty", "-m", "c")
		run(work, "push", "--quiet", "origin", "main")
		return trim(run(work, "rev-parse", "HEAD"))
	}
	s := &Releases{GitDir: bare, Dir: filepath.Join(root, "site-releases"), Link: filepath.Join(root, "public")}
	// the releases are read only: given back their write permission, so the
	// test's directory is removed (a cleanup runs before TempDir's)
	t.Cleanup(func() { _ = removeAll(s.Dir) })
	return s, commit
}

func trim(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A commit published: its release made (its files, read only), the link it;
// the history says it; published again, nothing made again.
func TestReleasesPublish(t *testing.T) {
	ctx := context.Background()
	s, commit := releasesSite(t)
	c1 := commit(map[string]string{"index.gadx": "one", "static/app.css": "body{}"})

	id, err := s.Publish(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	if id != c1 {
		t.Errorf("published %s, want %s", id, c1)
	}
	if got := read(t, filepath.Join(s.Link, "index.gadx")); got != "one" {
		t.Errorf("index: %q", got)
	}
	if got := read(t, filepath.Join(s.Link, "static", "app.css")); got != "body{}" {
		t.Errorf("app.css: %q", got)
	}
	if cur, _ := s.Current(); cur != c1 {
		t.Errorf("current: %s", cur)
	}
	if os.Geteuid() != 0 {
		if err := os.WriteFile(filepath.Join(s.Link, "index.gadx"), []byte("x"), 0o644); err == nil {
			t.Error("a release written")
		}
		if err := os.WriteFile(filepath.Join(s.Link, "new.gadx"), []byte("x"), 0o644); err == nil {
			t.Error("a file made in a release")
		}
	}
	if target, _ := os.Readlink(s.Link); filepath.IsAbs(target) {
		t.Errorf("the link absolute: %s", target)
	}
	list, err := s.List()
	if err != nil || len(list) != 1 || !list[0].Current || list[0].At.IsZero() {
		t.Errorf("list: %+v %v", list, err)
	}
	if _, err := s.Publish(ctx, c1); err != nil {
		t.Errorf("published again: %v", err)
	}
	if _, err := s.Publish(ctx, "nope"); err == nil {
		t.Error("a commit of no name published")
	}
}

// Releases beyond Keep pruned — the current and the one before kept —; the
// link back to a release kept at once; to one not kept, refused.
func TestReleasesRollbackPrune(t *testing.T) {
	ctx := context.Background()
	s, commit := releasesSite(t)
	s.Keep = 3
	var ids []string
	for i := 1; i <= 5; i++ {
		commit(map[string]string{"index.gadx": fmt.Sprint(i)})
		id, err := s.Publish(ctx, "main")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	list, _ := s.List()
	if len(list) != 3 || list[0].Commit != ids[4] || list[1].Commit != ids[3] || list[2].Commit != ids[2] {
		t.Fatalf("kept: %+v", list)
	}
	if _, err := os.Stat(s.Path(ids[0])); !os.IsNotExist(err) {
		t.Errorf("the first not pruned: %v", err)
	}

	if err := s.Rollback(ids[3]); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(s.Link, "index.gadx")); got != "4" {
		t.Errorf("rolled back: %q", got)
	}
	if err := s.Rollback(ids[0]); !errors.Is(err, ErrNoRelease) {
		t.Errorf("back to one pruned: %v", err)
	}
	if err := s.Rollback("../x"); !errors.Is(err, ErrNoRelease) {
		t.Errorf("back to a path: %v", err)
	}

	// published after a rollback: the one before is the rolled back
	commit(map[string]string{"index.gadx": "6"})
	id6, err := s.Publish(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	list, _ = s.List()
	if len(list) != 3 || list[0].Commit != id6 || list[1].Commit != ids[3] || !list[0].Current {
		t.Errorf("after: %+v", list)
	}
}

// A reader during the swaps sees one release whole — the link resolved once
// per request —, and a file read through the link is never missing.
func TestReleasesAtomic(t *testing.T) {
	ctx := context.Background()
	s, commit := releasesSite(t)
	a := commit(map[string]string{"a.txt": "A", "b.txt": "A"})
	if _, err := s.Publish(ctx, a); err != nil {
		t.Fatal(err)
	}
	b := commit(map[string]string{"a.txt": "B", "b.txt": "B"})
	if _, err := s.Publish(ctx, b); err != nil {
		t.Fatal(err)
	}

	var (
		stop  atomic.Bool
		wg    sync.WaitGroup
		reads atomic.Int64
		fails = make(chan string, 1)
	)
	fail := func(msg string) {
		select {
		case fails <- msg:
		default:
		}
	}
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				dir, err := filepath.EvalSymlinks(s.Link)
				if err != nil {
					fail("resolving: " + err.Error())
					return
				}
				x, err1 := os.ReadFile(filepath.Join(dir, "a.txt"))
				y, err2 := os.ReadFile(filepath.Join(dir, "b.txt"))
				if err1 != nil || err2 != nil || string(x) != string(y) || len(x) != 1 {
					fail(fmt.Sprintf("a mix: %q %q %v %v", x, y, err1, err2))
					return
				}
				if _, err := os.ReadFile(filepath.Join(s.Link, "a.txt")); err != nil {
					fail("through the link: " + err.Error())
					return
				}
				reads.Add(1)
			}
		}()
	}
	for i := 0; i < 500; i++ {
		to := a
		if i%2 == 1 {
			to = b
		}
		if err := s.Rollback(to); err != nil {
			t.Fatal(err)
		}
	}
	stop.Store(true)
	wg.Wait()
	select {
	case msg := <-fails:
		t.Fatal(msg)
	default:
	}
	if reads.Load() == 0 {
		t.Error("nothing read")
	}
}

// A commit with a link out of its files is refused: no release, the link
// as it was. The worktree where the link goes: refused (ErrLinkNotLink).
func TestReleasesRefused(t *testing.T) {
	ctx := context.Background()
	s, commit := releasesSite(t)
	good := commit(map[string]string{"index.gadx": "ok"})
	if _, err := s.Publish(ctx, good); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(filepath.Dir(s.GitDir), "work")
	if err := os.Symlink("../../etc/passwd", filepath.Join(work, "leak")); err != nil {
		t.Fatal(err)
	}
	bad := commit(nil)
	if _, err := s.Publish(ctx, bad); err == nil {
		t.Fatal("a link out of the release published")
	}
	if cur, _ := s.Current(); cur != good {
		t.Errorf("current: %s", cur)
	}
	if _, err := os.Stat(s.Path(bad)); !os.IsNotExist(err) {
		t.Errorf("the refused release kept: %v", err)
	}
	if _, err := os.Stat(s.Path(bad) + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("its half kept: %v", err)
	}

	// a chain of links, each local on its own, leading out: refused
	os.Remove(filepath.Join(work, "leak"))
	os.MkdirAll(filepath.Join(work, "d"), 0o755)
	os.Symlink("d/..", filepath.Join(work, "x"))
	os.Symlink("../x/..", filepath.Join(work, "d", "y"))
	chain := commit(nil)
	if _, err := s.Publish(ctx, chain); err == nil {
		t.Fatal("a chain of links out of the release published")
	}
	if cur, _ := s.Current(); cur != good {
		t.Errorf("current after the chain: %s", cur)
	}
	os.Remove(filepath.Join(work, "x"))
	os.RemoveAll(filepath.Join(work, "d"))

	// a link to nothing: refused
	os.Symlink("missing.gadx", filepath.Join(work, "dangling"))
	if _, err := s.Publish(ctx, commit(nil)); err == nil {
		t.Fatal("a link to nothing published")
	}
	os.Remove(filepath.Join(work, "dangling"))

	// a link inside: kept
	os.Symlink("index.gadx", filepath.Join(work, "home.gadx"))
	inside := commit(nil)
	if _, err := s.Publish(ctx, inside); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(s.Link, "home.gadx")); got != "ok" {
		t.Errorf("the link inside: %q", got)
	}

	// the worktree of before where the link goes
	other := &Releases{GitDir: s.GitDir, Dir: s.Dir, Link: filepath.Join(t.TempDir(), "public")}
	os.MkdirAll(other.Link, 0o755)
	if _, err := other.Publish(ctx, good); !errors.Is(err, ErrLinkNotLink) {
		t.Errorf("over a directory: %v", err)
	}
}
