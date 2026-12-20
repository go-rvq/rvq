// Package ideview is the gad IDE, read only, over the files of an fs.FS:
// seen — their tree, each file (and its layer, of a layered FS: gad's
// ide.Layered) —, nothing written nor run (gad's ide.NewFS). An admin's
// package serves it at a service of its own, the FS of each key its
// (Handler.FS), and shows it (Tag) where its files are to be seen — the
// templates of a snapshot, a release.
package ideview

import (
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gad-lang/gad/web/ide"
	h "github.com/go-rvq/htmlgo"
	rvqjs "github.com/go-rvq/rvq/js"
	"github.com/go-rvq/rvq/web"
)

// ErrNotFound is FS's answer of a key the request does not see (404).
var ErrNotFound = errors.New("ideview: not found")

// Handler serves the IDE of the FS of each key: under the service's path,
// /<key>/api/ide/… its API, /<key>/gadide.js and /<key>/gadide.css its
// code. Its routes are of the pattern "/{key}/{rest...}" (KeyPattern), of
// GET and POST.
type Handler struct {
	// FS is the FS of key to the request r — its workspace's name too —;
	// ErrNotFound (or fs.ErrNotExist) a 404, another error a 403 (the
	// request not allowed).
	FS func(r *http.Request, key string) (fsys fs.FS, name string, err error)
	// Assets are the IDE's files (gadide.js, gadide.css); rvq's (js
	// GadIDE) when not set.
	Assets fs.FS
}

// KeyPattern is the pattern of the routes of a Handler under its service.
const KeyPattern = "/{key}/{rest...}"

func (hd *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key, rest := r.PathValue("key"), "/"+r.PathValue("rest")
	if strings.HasPrefix(rest, "/api/ide/") {
		fsys, name, err := hd.FS(r, key)
		switch {
		case errors.Is(err, ErrNotFound) || errors.Is(err, fs.ErrNotExist):
			http.Error(w, "not found", http.StatusNotFound)
			return
		case err != nil:
			http.Error(w, "permission denied", http.StatusForbidden)
			return
		}
		r2 := *r
		u := *r.URL
		u.Path, u.RawPath = rest, ""
		r2.URL = &u
		ide.NewFS(fsys, name).Handler().ServeHTTP(w, &r2)
		return
	}
	// the IDE's code, the same for everybody
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	assets := hd.Assets
	if assets == nil {
		assets = rvqjs.GadIDE()
	}
	r2 := *r
	u := *r.URL
	u.Path, u.RawPath = rest, ""
	r2.URL = &u
	w.Header().Set("Cache-Control", "no-cache")
	http.FileServerFS(assets).ServeHTTP(w, &r2)
}

// Tag is the IDE (<vx-gad-ide>) of the files at base — the service's path
// and a key, "/admin/!snapshot-ide/<key>/" —, height tall: its explorer,
// its editor, its structure and docs; its words the page's vue-i18n's
// (gadIde: gitedit's IdeMessages, where it is installed), else the IDE's.
func Tag(base, height string) *h.HTMLTagBuilder {
	base = strings.TrimSuffix(base, "/") + "/"
	return h.Tag("vx-gad-ide").Attr("src", base+"gadide.js?"+web.AssetsVersion).Attr("css", base+"gadide.css?"+web.AssetsVersion).
		Attr("base", base).Attr("height", height).Attr("data-ideview", true)
}
