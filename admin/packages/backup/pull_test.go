package backup

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	xbackup "github.com/go-rvq/rvq/x/packages/backup"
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
	// a folder here out of the state, with folders in it: to the trash
	// whole (once)
	os.MkdirAll(filepath.Join(dest, "public/extra/deep"), 0o755)
	os.WriteFile(filepath.Join(dest, "public/extra/deep/x.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dest, "public/extra/y.txt"), []byte("y"), 0o644)
	if r = pull(ready.ID); r.Trashed != 1 {
		t.Errorf("a folder out of the state: %+v", r)
	}
	if m, _ := filepath.Glob(filepath.Join(dest, client.Dir, "trash", "*", "public/extra/deep/x.txt")); len(m) != 1 {
		t.Errorf("the folder in the trash: %v", m)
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

// The client updates itself first (SelfUpdate) to the binary of the state:
// another program here, made the one of the state (runnable), Pull answers
// Updated (run again); the same, the pull goes on; a binary of another
// platform, or the same one asked again (UpdatedEnv), not updated.
func TestPullSelfUpdate(t *testing.T) {
	b, root := setup(t, nil)
	b.p = nil
	os.MkdirAll(filepath.Join(root, "bin"), 0o755)
	os.WriteFile(filepath.Join(root, "bin/app"), []byte("the new program"), 0o755)
	platform := runtime.GOOS + "/" + runtime.GOARCH
	// signed by who builds: the key the client trusts
	privText, pubText, _ := xbackup.GenerateSigningKey()
	priv, _ := xbackup.ParsePrivateKey(privText)
	trusted, _ := xbackup.ParsePublicKeys(pubText)
	signed := true
	issued := time.Now().Unix()
	b.core.Source("app", func(ctx context.Context, st *xbackup.State) error {
		if err := st.FS.Add("bin/app"); err != nil {
			return err
		}
		if err := st.FS.Meta("binary", "bin/app"); err != nil {
			return err
		}
		if signed {
			fi, _ := os.Stat(filepath.Join(root, "bin/app"))
			sum, _ := xbackup.SumFile(nil, filepath.Join(root, "bin/app"), fi)
			os.WriteFile(filepath.Join(root, "bin/app.sig"), xbackup.AddSignature(nil, priv, sum, platform, issued), 0o644)
			if err := st.FS.Add("bin/app.sig"); err != nil {
				return err
			}
			if err := st.FS.Meta("signature", "bin/app.sig"); err != nil {
				return err
			}
		}
		return st.FS.Meta("platform", platform)
	})
	ready := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), ready.ID); err != nil {
		t.Fatal(err)
	}
	b.clientBase = "/admin/!backup"
	srv := httptest.NewServer(b.ClientHandler(nil))
	defer srv.Close()

	exe := filepath.Join(t.TempDir(), "app")
	os.WriteFile(exe, []byte("the old program"), 0o755)
	opts := func() client.Options {
		return client.Options{Base: srv.URL + b.clientBase, Key: "rk_1", State: ready.ID, Dest: t.TempDir(),
			SelfUpdate: true, Executable: exe, TrustedKeys: trusted, Log: func(f string, a ...any) { t.Logf(f, a...) }}
	}
	// a program that trusts no key, or another one: not updated, an error
	o := opts()
	o.TrustedKeys = []ed25519.PublicKey{}
	if _, err := client.Pull(context.Background(), o); err == nil || !strings.Contains(err.Error(), "trusts no key") {
		t.Errorf("no key trusted: %v", err)
	}
	_, otherPub, _ := xbackup.GenerateSigningKey()
	o.TrustedKeys, _ = xbackup.ParsePublicKeys(otherPub)
	if _, err := client.Pull(context.Background(), o); !errors.Is(err, xbackup.ErrNotSigned) {
		t.Errorf("another key: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "the old program" {
		t.Fatalf("updated by a binary not trusted: %q", got)
	}
	_, err := client.Pull(context.Background(), opts())
	var u *client.Updated
	if !errors.As(err, &u) || u.Path != exe {
		t.Fatalf("updated: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "the new program" {
		t.Errorf("the program: %q", got)
	}
	if fi, _ := os.Stat(exe); fi.Mode().Perm()&0o100 == 0 {
		t.Errorf("not runnable: %v", fi.Mode())
	}
	// its signature beside it: the floor of the next
	if _, err := os.Stat(exe + xbackup.SigSuffix); err != nil {
		t.Errorf("no signature beside the program: %v", err)
	}
	// run again (the same binary now): the pull goes on
	t.Setenv(client.UpdatedEnv, u.Sum)
	if r, err := client.Pull(context.Background(), opts()); err != nil || r.Downloaded == 0 {
		t.Errorf("again: %+v %v", r, err)
	}
	// the same asked again and still another: an error, not a loop
	os.WriteFile(exe, []byte("tampered"), 0o755)
	if _, err := client.Pull(context.Background(), opts()); err == nil || !strings.Contains(err.Error(), "not again") {
		t.Errorf("a loop: %v", err)
	}
	t.Setenv(client.UpdatedEnv, "")
	// an older binary, signed in its day, served again: refused (a
	// rollback); the program as it is
	os.WriteFile(exe, []byte("the new program"), 0o755)
	os.WriteFile(filepath.Join(root, "bin/app"), []byte("an old program"), 0o755)
	issued -= 3600
	older := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), older.ID); err != nil {
		t.Fatal(err)
	}
	o = opts()
	o.State = older.ID
	if _, err := client.Pull(context.Background(), o); err == nil || !strings.Contains(err.Error(), "rollback") {
		t.Errorf("an older binary: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "the new program" {
		t.Errorf("an older binary: updated (%q)", got)
	}
	os.WriteFile(exe, []byte("tampered"), 0o755)
	// a state whose binary is not signed: refused
	signed = false
	os.WriteFile(filepath.Join(root, "bin/app"), []byte("not signed"), 0o755)
	unsigned := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), unsigned.ID); err != nil {
		t.Fatal(err)
	}
	o = opts()
	o.State = unsigned.ID
	if _, err := client.Pull(context.Background(), o); err == nil || !strings.Contains(err.Error(), "not signed") {
		t.Errorf("not signed: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "tampered" {
		t.Errorf("not signed: updated (%q)", got)
	}
	// another platform: not updated, the pull goes on
	platform = "plan9/mips"
	other := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), other.ID); err != nil {
		t.Fatal(err)
	}
	o = opts()
	o.State = other.ID
	if _, err := client.Pull(context.Background(), o); err != nil {
		t.Errorf("another platform: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "tampered" {
		t.Errorf("another platform: updated (%q)", got)
	}
}

// restore-db: the dump of the copy (its <source>.dump) into the database
// of its app.backup.yml by pg_restore — none, or the one of its app.yml
// (production's), refused.
func TestRestoreDB(t *testing.T) {
	b, root := setup(t, nil)
	b.p = nil
	os.MkdirAll(filepath.Join(root, "data"), 0o755)
	os.WriteFile(filepath.Join(root, "data/db.dump"), []byte("PGDMP fake"), 0o600)
	b.core.Source("db", func(ctx context.Context, st *xbackup.State) error {
		if err := st.FS.Add("data/db.dump"); err != nil {
			return err
		}
		st.FS.Meta("format", "pg_dump-custom")
		return st.FS.Meta("dump", "data/db.dump")
	})
	ready := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), ready.ID); err != nil {
		t.Fatal(err)
	}
	b.clientBase = "/admin/!backup"
	srv := httptest.NewServer(b.ClientHandler(nil))
	defer srv.Close()
	dest := t.TempDir()
	if _, err := client.Pull(context.Background(), client.Options{Base: srv.URL + b.clientBase, Key: "rk_1", State: ready.ID, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	// again: the dump (its folder with no entry in the state) kept, nothing
	// to the trash
	if r, err := client.Pull(context.Background(), client.Options{Base: srv.URL + b.clientBase, Key: "rk_1", State: ready.ID, Dest: dest}); err != nil ||
		r.Trashed != 0 || r.Kept == 0 {
		t.Fatalf("again: %+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "data/db.dump")); err != nil {
		t.Fatalf("the dump trashed: %v", err)
	}
	argsFile := filepath.Join(t.TempDir(), "args")
	fake := filepath.Join(t.TempDir(), "pg_restore")
	os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > "+argsFile+"\n"), 0o755)
	restore := func() error {
		return client.RestoreDB(context.Background(), client.RestoreOptions{Dest: dest, PgRestore: fake})
	}
	prod := "env:\n  DB_PARAMS: \"user=app password=x dbname=prod host=127.0.0.1 port=5432\"\n"
	os.WriteFile(filepath.Join(dest, client.AppYML), []byte(prod), 0o600)
	if err := restore(); err == nil || !strings.Contains(err.Error(), client.AppBackupYML) {
		t.Errorf("no app.backup.yml: %v", err)
	}
	os.WriteFile(filepath.Join(dest, client.AppBackupYML), []byte("env:\n  DB_PARAMS: \"dbname=prod host=localhost\"\n"), 0o600)
	if err := restore(); err == nil || !strings.Contains(err.Error(), "production") {
		t.Errorf("the database of production: %v", err)
	}
	os.WriteFile(filepath.Join(dest, client.AppBackupYML), []byte("env:\n  DB_PARAMS: \"user=copy dbname=copy host=localhost port=5433\"\n"), 0o600)
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	// a variable in it: as written, nothing of the environment of the client
	t.Setenv("SECRET_OF_THE_CLIENT", "s3cret")
	os.WriteFile(filepath.Join(dest, client.AppBackupYML), []byte("env:\n  DB_PARAMS: \"user=copy dbname=copy host=localhost port=5433 password=${SECRET_OF_THE_CLIENT}\"\n"), 0o600)
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(argsFile); strings.Contains(string(got), "s3cret") {
		t.Errorf("the environment of the client in DB_PARAMS: %q", got)
	}
	// an app.backup.yml as a link: refused
	os.Remove(filepath.Join(dest, client.AppBackupYML))
	other := filepath.Join(t.TempDir(), "x.yml")
	os.WriteFile(other, []byte("env:\n  DB_PARAMS: \"dbname=copy\"\n"), 0o600)
	os.Symlink(other, filepath.Join(dest, client.AppBackupYML))
	if err := restore(); err == nil {
		t.Error("an app.backup.yml link: taken")
	}
	os.Remove(filepath.Join(dest, client.AppBackupYML))
	os.WriteFile(filepath.Join(dest, client.AppBackupYML), []byte("env:\n  DB_PARAMS: \"user=copy dbname=copy host=localhost port=5433\"\n"), 0o600)
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(argsFile)
	for _, want := range []string{"--clean", "--if-exists", "--no-owner", "user=copy dbname=copy host=localhost port=5433", filepath.Join(dest, "data/db.dump")} {
		if !strings.Contains(string(got), want+"\n") {
			t.Errorf("pg_restore %q: no %q", got, want)
		}
	}
}

// Files of one content (the same sum) at several paths: downloaded once,
// the others copied from it — not one .part fought over by the workers.
func TestPullSameContent(t *testing.T) {
	b, root := setup(t, nil)
	b.p = nil
	os.MkdirAll(filepath.Join(root, "public/same"), 0o755)
	for i := 0; i < 10; i++ {
		os.WriteFile(filepath.Join(root, "public/same", string(rune('a'+i))+".txt"), []byte("one content"), 0o644)
	}
	ready := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), ready.ID); err != nil {
		t.Fatal(err)
	}
	b.clientBase = "/admin/!backup"
	srv := httptest.NewServer(b.ClientHandler(nil))
	defer srv.Close()
	dest := t.TempDir()
	r, err := client.Pull(context.Background(), client.Options{Base: srv.URL + b.clientBase, Key: "rk_1", State: ready.ID, Dest: dest, Workers: 8})
	if err != nil {
		t.Fatal(err)
	}
	if r.Downloaded != 3 || r.Copied != 9 {
		t.Errorf("once: %+v", r)
	}
	for i := 0; i < 10; i++ {
		if got, _ := os.ReadFile(filepath.Join(dest, "public/same", string(rune('a'+i))+".txt")); string(got) != "one content" {
			t.Errorf("%c: %q", 'a'+i, got)
		}
	}
}
