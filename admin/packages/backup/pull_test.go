package backup

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/x/packages/backup/client"
)

// The client of the application against a state served: the copy whole —
// content, mode, time, links —; again, nothing; a mode changed here, only
// it; a file moved here, copied locally (not downloaded); one here out of
// the state, to the trash; one changed here, downloaded; a download begun,
// resumed; the newest state when none is asked; an http address of another
// machine refused; a link on the way of a path, not followed.
func TestPull(t *testing.T) {
	b, root := setup(t, nil)
	b.p = nil
	os.MkdirAll(filepath.Join(root, "public/sub dir"), 0o755)
	os.WriteFile(filepath.Join(root, "public/sub dir/c d.txt"), []byte("see dee"), 0o600)
	when := time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC)
	os.Chtimes(filepath.Join(root, "public/sub dir/c d.txt"), when, when)
	os.Symlink("a.txt", filepath.Join(root, "public/link"))
	ready := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), ready.ID); err != nil {
		t.Fatal(err)
	}
	base := "/admin/!backup"
	b.clientBase = base
	srv := httptest.NewServer(b.ClientHandler(nil))
	defer srv.Close()

	dest := t.TempDir()
	pull := func(state string) *client.Report {
		t.Helper()
		r, err := client.Pull(context.Background(), client.Options{Base: srv.URL + base, Key: "rk_1", State: state, Dest: dest})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	read := func(p string) string { b, _ := os.ReadFile(filepath.Join(dest, p)); return string(b) }

	r := pull("")
	if r.State != ready.ID || r.Downloaded != 3 || r.Copied+r.Fixed+r.Kept != 0 {
		t.Fatalf("first: %+v", r)
	}
	if read("public/a.txt") != "hello world" || read("public/b.txt") != "bee" || read("public/sub dir/c d.txt") != "see dee" {
		t.Error("first: the contents")
	}
	fi, _ := os.Stat(filepath.Join(dest, "public/sub dir/c d.txt"))
	if fi.Mode().Perm() != 0o600 || !fi.ModTime().Equal(when) {
		t.Errorf("first: mode and time %v %v", fi.Mode(), fi.ModTime())
	}
	if target, err := os.Readlink(filepath.Join(dest, "public/link")); err != nil || target != "a.txt" {
		t.Errorf("first: the link %q %v", target, err)
	}

	if r = pull(ready.ID); r.Downloaded != 0 || r.Kept != 3 {
		t.Errorf("again: %+v", r)
	}

	// a mode changed here: only it
	os.Chmod(filepath.Join(dest, "public/a.txt"), 0o600)
	if r = pull(ready.ID); r.Fixed != 1 || r.Downloaded != 0 {
		t.Errorf("a mode: %+v", r)
	}

	// a file moved here (its old place empty): copied from where it is now;
	// the moved one, out of the state, to the trash
	os.Rename(filepath.Join(dest, "public/b.txt"), filepath.Join(dest, "public/moved.txt"))
	if r = pull(ready.ID); r.Copied != 1 || r.Downloaded != 0 || r.Trashed != 1 || read("public/b.txt") != "bee" {
		t.Errorf("a file moved: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(dest, "public/moved.txt")); err == nil {
		t.Error("the one out of the state not trashed")
	}
	if m, _ := filepath.Glob(filepath.Join(dest, client.Dir, "trash", "*", "public/moved.txt")); len(m) != 1 {
		t.Errorf("the trash: %v", m)
	}
	// what is out of the folders of the state: untouched
	os.WriteFile(filepath.Join(dest, "mine.txt"), []byte("mine"), 0o644)

	// one changed here: downloaded again
	os.WriteFile(filepath.Join(dest, "public/a.txt"), []byte("other"), 0o644)
	if r = pull(ready.ID); r.Downloaded != 1 || read("public/a.txt") != "hello world" || read("mine.txt") != "mine" {
		t.Errorf("one changed here: %+v", r)
	}

	// a download begun: resumed (its .part in the client's folder)
	os.Remove(filepath.Join(dest, "public/a.txt"))
	m, err := b.manifest(ready.ID)
	if err != nil {
		t.Fatal(err)
	}
	e, _ := m.Find("public/a.txt")
	os.WriteFile(filepath.Join(dest, client.Dir, "tmp", e.Sum.String()+".part"), []byte("hello"), 0o600)
	if r = pull(ready.ID); r.Downloaded != 1 || r.Bytes != int64(len(" world")) || read("public/a.txt") != "hello world" {
		t.Errorf("resumed: %+v %q", r, read("public/a.txt"))
	}

	// an http address of another machine: refused
	if _, err := client.Pull(context.Background(), client.Options{Base: "http://example.test/b", Key: "rk_1", Dest: t.TempDir()}); err == nil ||
		!strings.Contains(err.Error(), "https") {
		t.Errorf("not https: %v", err)
	}

	// a link on the way (public is a link out of the copy): nothing written
	// through it
	dest2 := t.TempDir()
	outside := t.TempDir()
	os.Symlink(outside, filepath.Join(dest2, "public"))
	r, err = client.Pull(context.Background(), client.Options{Base: srv.URL + base, Key: "rk_1", State: ready.ID, Dest: dest2})
	if err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(outside); len(ents) != 0 || r.Downloaded != 0 {
		t.Errorf("through a link: %v %+v", ents, r)
	}
}
