package client

import (
	"os"
	"path/filepath"
	"testing"
)

// The paths the client writes: not its own folder nor the app.backup.yml,
// whatever their case or the dots and spaces at their end; no ":".
func TestSafePath(t *testing.T) {
	for p, want := range map[string]bool{
		"public/a.txt": true, "app.yml": true, "data/x.dump": true,
		"": false, "/etc/x": false, "../x": false, "a//b": false, "a/./b": false, "a/": false,
		".backup/x": false, ".BACKUP/x": false, ".backup./x": false, ".Backup /x": false,
		"app.backup.yml": false, "APP.BACKUP.YML": false, "app.backup.yml.": false, "app.backup.yml ": false,
		"a:b": false, "app.backup.yml:stream": false, `a\b`: false,
		"APP~1.YML": false, "x/PROGRA~1/y": false, "a~b": true, "~x": true,
	} {
		if got := safePath(p); got != want {
			t.Errorf("%q: %v", p, got)
		}
	}
}

// protected: the app.backup.yml and the client's folder by any name of the
// same file (a hard link here stands for a name the file system gives).
func TestProtected(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, AppBackupYML), []byte("x"), 0o600)
	os.Mkdir(filepath.Join(root, Dir), 0o700)
	if err := os.Link(filepath.Join(root, AppBackupYML), filepath.Join(root, "alias.yml")); err != nil {
		t.Skip("no hard links here")
	}
	os.WriteFile(filepath.Join(root, "other.yml"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(root, Dir, "sums.gz"), []byte("x"), 0o600)
	for p, want := range map[string]bool{"alias.yml": true, "other.yml": false, Dir + "/sums.gz": true, "nope": false} {
		if got := protected(root, filepath.Join(root, p)); got != want {
			t.Errorf("%s: %v", p, got)
		}
	}
}

// The DB_PARAMS for pg_restore: the keys of libpq only (TimeZone, the
// driver's, out), a quoted value whole; a URL as it is.
func TestLibpqParams(t *testing.T) {
	for in, want := range map[string]string{
		"user=a password=b dbname=c host=h port=1 sslmode=disable TimeZone=America/Sao_Paulo": "user=a password=b dbname=c host=h port=1 sslmode=disable",
		"dbname=c password='a b' TimeZone=UTC application_name=x":                             "dbname=c password='a b' application_name=x",
		"postgres://u:p@h:5/db?sslmode=disable":                                               "postgres://u:p@h:5/db?sslmode=disable",
	} {
		if got := libpqParams(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
