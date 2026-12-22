package mediaguard

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/mediaguard/internal/sources"
)

// The wasm embedded is of the sources of now: changed and not built again
// (go generate), it fails.
func TestDistCurrent(t *testing.T) {
	want, err := os.ReadFile("dist/sources.sha256")
	if err != nil {
		t.Fatal(err)
	}
	got, err := sources.Hash("..")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(want)) != got {
		t.Fatal("x/mediaguard changed: build its wasm again (go generate ./admin/mediaguard)")
	}
}

// Its files: of the version of this build, the wasm gzip to who takes it,
// kept; of another version, none.
func TestHandler(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("GET /m/{version}/{file}", Handler())
	get := func(p, enc string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", p, nil)
		if enc != "" {
			r.Header.Set("Accept-Encoding", enc)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	v := Version()
	if w := get("/m/"+v+"/mediaguard.wasm", "gzip"); w.Code != 200 || w.Header().Get("Content-Encoding") != "gzip" ||
		w.Header().Get("Content-Type") != "application/wasm" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("wasm gz: %d %v", w.Code, w.Header())
	}
	if w := get("/m/"+v+"/mediaguard.wasm", ""); w.Code != 200 || !strings.HasPrefix(w.Body.String(), "\x00asm") {
		t.Errorf("wasm: %d %.8q", w.Code, w.Body.String())
	}
	for _, f := range []string{"worker.js", "wasm_exec.js"} {
		if w := get("/m/"+v+"/"+f, ""); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
			t.Errorf("%s: %d", f, w.Code)
		}
	}
	if w := get("/m/000000000000/mediaguard.wasm", ""); w.Code != 404 {
		t.Errorf("another version: %d", w.Code)
	}
	if w := get("/m/"+v+"/other.js", ""); w.Code != 404 {
		t.Errorf("another file: %d", w.Code)
	}
}

// The wasm run (by Node, when there is one): an SVG with a script refused,
// one of shapes accepted — the same rules as the server's.
func TestWasmRuns(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	load()
	if err := os.WriteFile(filepath.Join(dir, "m.wasm"), wasm, 0o644); err != nil {
		t.Fatal(err)
	}
	execJS, _ := files.ReadFile("dist/wasm_exec.js")
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.js"), execJS, 0o644); err != nil {
		t.Fatal(err)
	}
	script := `
require('./wasm_exec.js')
const fs = require('fs')
const go = new Go()
WebAssembly.instantiate(fs.readFileSync('./m.wasm'), go.importObject).then(r => {
  go.run(r.instance)
  const enc = s => new TextEncoder().encode(s)
  const bad = JSON.parse(globalThis.rvqMediaGuardCheck('a.svg', enc('<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>'), ''))
  const good = JSON.parse(globalThis.rvqMediaGuardCheck('b.svg', enc('<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5"><rect/></svg>'), ''))
  console.log(JSON.stringify({bad: bad.problems.map(p => p.code), good: good.problems || [], w: good.width, h: good.height}))
  process.exit(0)
})`
	if err := os.WriteFile(filepath.Join(dir, "run.js"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "run.js")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != `{"bad":["svg-script"],"good":[],"w":10,"h":5}` {
		t.Errorf("wasm: %s", got)
	}
}

// The script of the page: its base and its limits put in its code (none of
// the marks left), its function defined when run.
func TestScript(t *testing.T) {
	js := pageScript("/admin/!mediaguard/v/", []byte(`{"maxFile":1}`))
	if strings.Contains(js, "__BASE__") || strings.Contains(js, "__LIMITS__") ||
		!strings.Contains(js, `const base = "/admin/!mediaguard/v/"`) || !strings.Contains(js, `const limits = {"maxFile":1}`) {
		t.Errorf("the script:\n%s", js)
	}
}
