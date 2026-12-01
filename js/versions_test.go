package js

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lockedDeps are the packages of one version in all of rvq/js: the
// workspace's (package.json, overrides), the source of it.
var lockedDeps = []string{"vue", "vuetify", "vue-i18n"}

type packageJSON struct {
	Dependencies     map[string]string `json:"dependencies"`
	DevDependencies  map[string]string `json:"devDependencies"`
	PeerDependencies map[string]string `json:"peerDependencies"`
	Overrides        map[string]string `json:"overrides"`
	Version          string            `json:"version"`
}

func readPackage(t *testing.T, p string) *packageJSON {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var pkg packageJSON
	if err := json.Unmarshal(b, &pkg); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return &pkg
}

// locked are the versions of the workspace: exact ones.
func locked(t *testing.T) map[string]string {
	t.Helper()
	ws := readPackage(t, "package.json")
	out := map[string]string{}
	for _, d := range lockedDeps {
		v := ws.Overrides[d]
		if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v) {
			t.Fatalf("package.json: overrides.%s %q: an exact version (the one of all rvq/js)", d, v)
		}
		out[d] = v
	}
	return out
}

// packages are the package.json of rvq/js (node_modules aside).
func packages(t *testing.T) (out []string) {
	t.Helper()
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "dist" || strings.HasPrefix(d.Name(), ".")) && p != "." {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "package.json" && p != "package.json" {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return
}

// One Vue, one vue-i18n and one Vuetify in all rvq/js: every package
// declares the workspace's version (exact), and installs it.
func TestVersionsLocked(t *testing.T) {
	want := locked(t)
	for _, p := range packages(t) {
		pkg := readPackage(t, p)
		for _, d := range lockedDeps {
			for kind, deps := range map[string]map[string]string{
				"dependencies": pkg.Dependencies, "devDependencies": pkg.DevDependencies, "peerDependencies": pkg.PeerDependencies,
			} {
				if v, ok := deps[d]; ok && v != want[d] {
					t.Errorf("%s: %s.%s %q, not the workspace's %q (js/package.json, overrides)", p, kind, d, v, want[d])
				}
			}
			// installed: the same (when it is)
			inst := filepath.Join(filepath.Dir(p), "node_modules", d, "package.json")
			if _, err := os.Stat(inst); err == nil {
				if v := readPackage(t, inst).Version; v != want[d] {
					t.Errorf("%s: %s installed %s, not %s (bun install)", filepath.Dir(p), d, v, want[d])
				}
			}
		}
	}
}

// The page's Vue, vue-i18n and Vuetify are of those versions: corejs's
// window.Vue and window.VueI18n (from their packages), js/vuetify's runtime
// (its first line).
func TestRuntimesLocked(t *testing.T) {
	want := locked(t)
	for f, mark := range map[string]string{
		"corejs/dist/vue.global.prod.js": "vue v" + want["vue"] + "\n",
		"corejs/dist/vue.global.dev.js":  "vue v" + want["vue"] + "\n",
		"corejs/dist/vue-i18n.js":        "vue-i18n v" + want["vue-i18n"] + "\n",
		"corejs/dist/vue-i18n.dev.js":    "vue-i18n v" + want["vue-i18n"] + "\n",
	} {
		if head := firstBytes(t, f, 200); !strings.Contains(head, mark) {
			t.Errorf("%s: not %q: %.80q (make -C corejs vue)", f, strings.TrimSpace(mark), head)
		}
	}
	if head := firstBytes(t, "vuetify/dist/vuetify/vuetify.js", 200); !strings.HasPrefix(head, "/*! rvq: the page's Vuetify "+want["vuetify"]+" */") {
		t.Errorf("vuetify/dist/vuetify/vuetify.js: not Vuetify %s: %.80q (build js/vuetify)", want["vuetify"], head)
	}
}

// No bundle of rvq/js carries a Vuetify or a vue-i18n of its own: they take
// the page's (vuetify-global.mjs; window.VueI18n, external) — a copy would
// be another theme, another stack of overlays, another version.
func TestNoBundledVuetify(t *testing.T) {
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) && p != "." {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".js") || !strings.Contains(filepath.ToSlash(p), "/dist/") ||
			strings.HasPrefix(filepath.ToSlash(p), "vuetify/dist/") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		// VOverlay's own: in a bundle, Vuetify's code is in it
		if strings.Contains(string(b), "v-overlay-container") {
			t.Errorf("%s carries a Vuetify of its own: take the page's (js/vuetify/vuetify-global.mjs in its build)", p)
		}
		// vue-i18n's own error, but in the page's (corejs/dist)
		if !strings.HasPrefix(filepath.ToSlash(p), "corejs/dist/") && strings.Contains(string(b), "Not compatible legacy VueI18n") {
			t.Errorf("%s carries a vue-i18n of its own: take the page's (external vue-i18n, global VueI18n)", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The modules the bundles take of the runtime (runtime-modules.json, read
// by vuetify-global.mjs) are the ones the runtime has (src/runtime.js).
func TestRuntimeModules(t *testing.T) {
	var mods []string
	b, err := os.ReadFile("vuetify/runtime-modules.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &mods); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("vuetify/src/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mods {
		if !strings.Contains(string(src), "'"+m+"': ") {
			t.Errorf("vuetify/src/runtime.js has no %s (runtime-modules.json)", m)
		}
	}
}

func firstBytes(t *testing.T, p string, n int) string {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b := make([]byte, n)
	k, _ := f.Read(b)
	return string(b[:k])
}
