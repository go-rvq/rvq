package memlimit

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

// The limit of a container: v2's, "max" none, v1's huge none; the soft
// limit of GOMEMLIMIT (as Go writes it), "off" none.
func TestMemlimit(t *testing.T) {
	dir := t.TempDir()
	file := func(name, s string) string {
		p := filepath.Join(dir, name)
		_ = os.WriteFile(p, []byte(s+"\n"), 0o600)
		return p
	}
	if n := containerOf([]string{file("a", "536870912")}); n != 512<<20 {
		t.Errorf("v2: %d", n)
	}
	if n := containerOf([]string{file("b", "max"), file("c", "1")}); n != 0 {
		t.Errorf("max: %d", n)
	}
	if n := containerOf([]string{filepath.Join(dir, "none"), file("d", "9223372036854771712")}); n != 0 {
		t.Errorf("v1 of no limit: %d", n)
	}
	old := debug.SetMemoryLimit(-1)
	t.Cleanup(func() { debug.SetMemoryLimit(old) })
	t.Setenv("GOMEMLIMIT", "300MiB")
	if n, from, err := Apply(); err != nil || n != 300<<20 || from != "GOMEMLIMIT" || debug.SetMemoryLimit(-1) != 300<<20 {
		t.Errorf("GOMEMLIMIT: %d %s %v", n, from, err)
	}
	t.Setenv("GOMEMLIMIT", "off")
	if n, _, err := Apply(); err != nil || n != 0 {
		t.Errorf("off: %d %v", n, err)
	}
	t.Setenv("GOMEMLIMIT", "muito")
	if _, _, err := Apply(); err == nil {
		t.Error("not a size")
	}
	for in, want := range map[string]int64{"1GiB": 1 << 30, "512 MiB": 512 << 20, "1000": 1000, "2KiB": 2048} {
		if n, err := ParseGo(in); err != nil || n != want {
			t.Errorf("%q: %d %v", in, n, err)
		}
	}
}
