package client

import "testing"

// The paths the client writes: not its own folder nor the app.backup.yml,
// whatever their case or the dots and spaces at their end; no ":".
func TestSafePath(t *testing.T) {
	for p, want := range map[string]bool{
		"public/a.txt": true, "app.yml": true, "data/x.dump": true,
		"": false, "/etc/x": false, "../x": false, "a//b": false, "a/./b": false, "a/": false,
		".backup/x": false, ".BACKUP/x": false, ".backup./x": false, ".Backup /x": false,
		"app.backup.yml": false, "APP.BACKUP.YML": false, "app.backup.yml.": false, "app.backup.yml ": false,
		"a:b": false, "app.backup.yml:stream": false, `a\b`: false,
	} {
		if got := safePath(p); got != want {
			t.Errorf("%q: %v", p, got)
		}
	}
}
