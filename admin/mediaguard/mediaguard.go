// Package mediaguard is the check of files in the browser of the admin
// (x/mediaguard built for WebAssembly): served by the service !mediaguard
// — mediaguard.wasm, wasm_exec.js, worker.js, of a path of their version —,
// and window.rvqMediaGuard on every page (mediaguard.js, an extra asset):
// check(files), the reports of files before they are sent, in a worker of
// its own ended after; message(problem), its words; hashes(files), their
// SHA-256 to ask the server what it has.
//
// The server checks what it receives all the same (x/mediaguard.Check):
// the browser's check is a convenience, never the protection.
//
// The wasm is built into dist/ (go generate: gen), embedded; its sources'
// hash beside it (dist/sources.sha256) — TestDistCurrent fails when they
// changed and it was not built again.
package mediaguard

//go:generate go run ./gen

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/mediaguard"
)

// ServiceName is the service of its files: /!mediaguard/<version>/….
const ServiceName = "mediaguard"

//go:embed dist/mediaguard.wasm.gz dist/wasm_exec.js worker.js mediaguard.js
var files embed.FS

var (
	once    sync.Once
	version string
	wasmGz  []byte
	wasm    []byte
)

func load() {
	once.Do(func() {
		wasmGz, _ = files.ReadFile("dist/mediaguard.wasm.gz")
		sum := sha256.Sum256(wasmGz)
		version = hex.EncodeToString(sum[:6])
		if zr, err := gzip.NewReader(bytes.NewReader(wasmGz)); err == nil {
			wasm, _ = io.ReadAll(zr)
		}
	})
}

// Version is the build's: the start of the hash of the wasm.
func Version() string {
	load()
	return version
}

// Install serves the check on the admin pb, of limits l: the service, and
// window.rvqMediaGuard on its pages.
func Install(pb *presets.Builder, l mediaguard.Limits) {
	load()
	s := pb.Service(ServiceName).
		Title(func(ctx context.Context) string { return "Media guard" }).
		Description(func(ctx context.Context) string {
			return "The check of the files in the browser before they are sent (WebAssembly)."
		}).
		Route("GET", "/{version}/{file}", "", nil)
	s.Handle("GET /{version}/{file}", Handler())
	base := s.Path() + "/" + version + "/"
	limits, _ := json.Marshal(l)
	pb.ExtraAsset("/mediaguard.js", "text/javascript", web.ComponentsPack(pageScript(base, limits)))
}

// pageScript is mediaguard.js of its base and its limits (JSON).
func pageScript(base string, limits []byte) string {
	src, _ := files.ReadFile("mediaguard.js")
	js := strings.ReplaceAll(string(src), "__BASE__", string(mustJSON(base)))
	return strings.ReplaceAll(js, "__LIMITS__", string(limits))
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// Handler serves the files of the check: of the version of this build only
// (another, not found), kept by the browser.
func Handler() http.Handler {
	load()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("version") != version {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch r.PathValue("file") {
		case "mediaguard.wasm":
			w.Header().Set("Content-Type", "application/wasm")
			if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Vary", "Accept-Encoding")
				_, _ = w.Write(wasmGz)
				return
			}
			_, _ = w.Write(wasm)
		case "wasm_exec.js":
			serve(w, "dist/wasm_exec.js")
		case "worker.js":
			serve(w, "worker.js")
		default:
			http.NotFound(w, r)
		}
	})
}

func serve(w http.ResponseWriter, name string) {
	data, err := files.ReadFile(name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(data)
}
