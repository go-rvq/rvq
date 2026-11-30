package backup

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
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

	// the base is the client's: no address of the server in the scripts
	// but as an example (a comment)
	for _, text := range []string{bashScript("http://example.test/x", "id"), pythonScript("http://example.test/x", "id")} {
		for _, line := range strings.Split(text, "\n") {
			if strings.Contains(line, "example.test") && !strings.HasPrefix(strings.TrimSpace(line), "#") {
				t.Errorf("the server's address out of a comment: %q", line)
			}
		}
	}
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
				cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1", "BACKUP_URL="+srv.URL+base)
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
	cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1", "BACKUP_URL="+srv.URL+base)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "changed since the state, left out: public/b.txt") ||
		!strings.Contains(string(out), "downloaded 2,") {
		t.Errorf("a file changed since the state: %v\n%s", err, out)
	}
}

// The scripts against what they should not trust: a manifest with a
// command in a number (refused whole, nothing run), a file of the copy that
// is a link out of it (left out, what it points to untouched), an address
// not https (refused).
func TestScriptsRefuse(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "pwned")
	evil := "a[$(touch " + marker + ")]"
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	fmt.Fprintf(zw, "#backup-manifest\t1\tx\t2026-01-01T00:00:00Z\tsite\t0\n")
	fmt.Fprintf(zw, "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU\t644\t%s\t0\tf\tpublic/a.txt\n", evil)
	zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/session"):
			w.Write([]byte(`{"token":"tok"}`))
		case strings.HasSuffix(r.URL.Path, "/manifest"):
			w.Write(gz.Bytes())
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	run := func(prog, text, dest, url string) (string, error) {
		script := filepath.Join(t.TempDir(), "backup")
		os.WriteFile(script, []byte(text), 0o700)
		cmd := exec.Command(prog, script, dest)
		cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1", "BACKUP_URL="+url)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, sc := range []struct{ prog, text string }{
		{"bash", bashScript(srv.URL+"/b", "x")}, {"python3", pythonScript(srv.URL+"/b", "x")},
	} {
		out, err := run(sc.prog, sc.text, t.TempDir(), srv.URL+"/b")
		if err == nil || !strings.Contains(out, "not valid") && !strings.Contains(out, "invalid literal") {
			t.Errorf("%s: a manifest with a command: %v\n%s", sc.prog, err, out)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("%s: the command of the manifest ran", sc.prog)
		}
		if out, err := run(sc.prog, sc.text, t.TempDir(), "http://example.test/b"); err == nil ||
			!strings.Contains(out, "not https") {
			t.Errorf("%s: not https: %v\n%s", sc.prog, err, out)
		}
	}

	// a file of the copy a link out of it: left out, the outside untouched
	b, _ := setup(t, nil)
	b.p = nil
	ready := queue(t, b, &BackupState{})
	if err := b.Build(context.Background(), ready.ID); err != nil {
		t.Fatal(err)
	}
	b.clientBase = "/admin/!backup"
	srv2 := httptest.NewServer(b.ClientHandler(nil))
	defer srv2.Close()
	for _, sc := range []struct{ prog, text string }{
		{"bash", bashScript(srv2.URL+b.clientBase, ready.ID)}, {"python3", pythonScript(srv2.URL+b.clientBase, ready.ID)},
	} {
		dest := t.TempDir()
		outside := filepath.Join(t.TempDir(), "outside.txt")
		os.WriteFile(outside, []byte("mine"), 0o644)
		os.MkdirAll(filepath.Join(dest, "public"), 0o755)
		os.Symlink(outside, filepath.Join(dest, "public/b.txt"))
		out, _ := run(sc.prog, sc.text, dest, srv2.URL+b.clientBase)
		if got, _ := os.ReadFile(outside); string(got) != "mine" {
			t.Errorf("%s: written through a link: %q\n%s", sc.prog, got, out)
		}
	}
}

// A manifest with a link out of the copy and others under it (evil/x,
// evil/, evil//x): those left out — nothing made out of the copy.
func TestScriptsLinkUnderLink(t *testing.T) {
	outside := t.TempDir()
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	fmt.Fprintf(zw, "#backup-manifest\t1\tx\t2026-01-01T00:00:00Z\tsite\t0\n")
	fmt.Fprintf(zw, "-\t777\t0\t0\tl\tevil\t%s\n", outside)
	fmt.Fprintf(zw, "-\t777\t0\t0\tl\tevil/planted\t/etc/passwd\n")
	fmt.Fprintf(zw, "-\t777\t0\t0\tl\tevil/\t/etc/passwd\n")
	fmt.Fprintf(zw, "-\t777\t0\t0\tl\tevil//planted2\t/etc/passwd\n")
	zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/session"):
			w.Write([]byte(`{"token":"tok"}`))
		case strings.HasSuffix(r.URL.Path, "/manifest"):
			w.Write(gz.Bytes())
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	for _, sc := range []struct{ prog, text string }{
		{"bash", bashScript(srv.URL+"/b", "x")}, {"python3", pythonScript(srv.URL+"/b", "x")},
	} {
		script := filepath.Join(t.TempDir(), "backup")
		os.WriteFile(script, []byte(sc.text), 0o700)
		cmd := exec.Command(sc.prog, script, t.TempDir())
		cmd.Env = append(os.Environ(), "BACKUP_KEY=rk_1", "BACKUP_URL="+srv.URL+"/b")
		out, _ := cmd.CombinedOutput()
		if ents, _ := os.ReadDir(outside); len(ents) > 0 {
			t.Errorf("%s: made out of the copy: %v\n%s", sc.prog, ents, out)
			for _, e := range ents {
				os.Remove(filepath.Join(outside, e.Name()))
			}
		}
	}
}
