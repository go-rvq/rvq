package backup

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The scripts of a state, run against a state served (the client's
// routes): every file of it in the directory given — its content, its mode,
// its time —, its folders and its links; run again, nothing downloaded; a
// file there with another content, downloaded again.
func TestScripts(t *testing.T) {
	b, root := setup(t, nil)
	b.p = nil
	os.MkdirAll(filepath.Join(root, "public/sub dir"), 0o755)
	os.WriteFile(filepath.Join(root, "public/sub dir/c d.txt"), []byte("see dee"), 0o600)
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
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

	for _, sc := range []struct {
		name, prog, text string
	}{
		{"bash", "bash", bashScript(srv.URL+base, ready.ID)},
		{"python", "python3", pythonScript(srv.URL+base, ready.ID)},
	} {
		t.Run(sc.name, func(t *testing.T) {
			if _, err := exec.LookPath(sc.prog); err != nil {
				t.Skip(sc.prog + " not here")
			}
			script := filepath.Join(t.TempDir(), "backup")
			os.WriteFile(script, []byte(sc.text), 0o700)
			dest := t.TempDir()
			run := func() string {
				t.Helper()
				cmd := exec.Command(sc.prog, script, dest)
				cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				return string(out)
			}
			out := run()
			for p, want := range map[string]string{"public/a.txt": "hello world", "public/b.txt": "bee", "public/sub dir/c d.txt": "see dee"} {
				got, err := os.ReadFile(filepath.Join(dest, p))
				if err != nil || string(got) != want {
					t.Errorf("%s: %q %v", p, got, err)
				}
			}
			fi, err := os.Stat(filepath.Join(dest, "public/sub dir/c d.txt"))
			if err != nil || fi.Mode().Perm() != 0o600 || !fi.ModTime().Equal(when) {
				t.Errorf("mode and time: %v %v %v", fi.Mode(), fi.ModTime(), err)
			}
			if target, err := os.Readlink(filepath.Join(dest, "public/link")); err != nil || target != "a.txt" {
				t.Errorf("the link: %q %v", target, err)
			}
			if !strings.Contains(out, "downloaded 3,") {
				t.Errorf("first run: %s", out)
			}
			// again: nothing; a file changed here, downloaded again
			if out = run(); !strings.Contains(out, "downloaded 0, already here 3") {
				t.Errorf("second run: %s", out)
			}
			os.WriteFile(filepath.Join(dest, "public/b.txt"), []byte("other"), 0o644)
			if out = run(); !strings.Contains(out, "downloaded 1, already here 2") {
				t.Errorf("a file changed here: %s", out)
			}
			if got, _ := os.ReadFile(filepath.Join(dest, "public/b.txt")); string(got) != "bee" {
				t.Errorf("downloaded again: %q", got)
			}
			// a download begun (its .part): resumed, whole
			os.Remove(filepath.Join(dest, "public/a.txt"))
			os.WriteFile(filepath.Join(dest, "public/a.txt.part"), []byte("hello"), 0o600)
			if out = run(); !strings.Contains(out, "downloaded 1,") {
				t.Errorf("resumed: %s", out)
			}
			if got, _ := os.ReadFile(filepath.Join(dest, "public/a.txt")); string(got) != "hello world" {
				t.Errorf("resumed: %q", got)
			}
		})
	}

	// a file changed since the state (on the server): left out (412), the
	// rest done
	os.WriteFile(filepath.Join(root, "public/b.txt"), []byte("changed"), 0o644)
	script := filepath.Join(t.TempDir(), "backup.sh")
	os.WriteFile(script, []byte(bashScript(srv.URL+base, ready.ID)), 0o700)
	cmd := exec.Command("bash", script, t.TempDir())
	cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "changed since the state, left out: public/b.txt") ||
		!strings.Contains(string(out), "downloaded 2,") {
		t.Errorf("a file changed since the state: %v\n%s", err, out)
	}
}
