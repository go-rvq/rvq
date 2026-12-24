// Package mediastore is the stores of media of the admin, by name — "global"
// (the media library: admin/media), "local" (an application's: the media of
// a record, say) —: what a store has (List), what it keeps (Put: checked by
// x/mediaguard first, always), what it has already by the hash of a file
// (Has: not sent again), a file of it (Open). Served by the service
// !mediastore:
//
//	GET  /!mediastore/<store>/<params>/list?q=&offset=&limit=   {items, total}
//	POST /!mediastore/<store>/<params>/put   (files: "file")    {items, refused}
//	POST /!mediastore/<store>/<params>/has   {hashes: [...]}    {have: {hash: item}}
//	GET  /!mediastore/<store>/<params>/file/<path>
//
// <params> is what the store is of (a record), a query (pub=<id>) base64url
// — "-" none —: given to the store with each request (Params).
//
// A text refers to a file of a store by its Src: "store:<store>/<path>" — of
// no address of the admin: a route changed, a text not broken; the global
// store's, the file's own address (/system/…), as before. The editor shows
// it by its URL (Display) and keeps it as its Src (the editor's mediaStores).
package mediastore

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/mediaguard"
)

// ServiceName is the service of the stores: /!mediastore/….
const ServiceName = "mediastore"

// SrcPrefix is the start of a text's reference to a file of a store:
// "store:<store>/<path>".
const SrcPrefix = "store:"

// Item is a file of a store.
type Item struct {
	// Path is its path in the store
	Path string `json:"path"`
	// Name is its name, Alt its alternative text
	Name string `json:"name"`
	Alt  string `json:"alt,omitempty"`
	// Src is what a text refers to it by; URL, where it is shown (Thumb, its
	// thumbnail: URL when none)
	Src   string `json:"src"`
	URL   string `json:"url"`
	Thumb string `json:"thumb,omitempty"`
	Type  string `json:"type,omitempty"`
	Size  int64  `json:"size,omitempty"`
	// Width and Height of an image
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
	// SHA256 of its bytes
	SHA256 string `json:"sha256,omitempty"`
	// Existed: put, it was there already (the same bytes)
	Existed bool `json:"existed,omitempty"`
}

// Store is a store of media.
type Store interface {
	// Name is its name: "global", "local"…
	Name() string
	// Title is its name to people, in the language of ctx.
	Title(ctx context.Context) string
	// List is what it has (q: searched by; offset, limit), and how many.
	List(r *http.Request, p url.Values, q string, offset, limit int) ([]Item, int, error)
	// Put keeps the file name of data (checked: r its report, an SVG's
	// Clean its bytes to keep).
	Put(r *http.Request, p url.Values, name string, data []byte, report *mediaguard.Report) (Item, error)
	// Open is the file at path: its bytes and its type.
	Open(ctx context.Context, p url.Values, path string) ([]byte, string, error)
	// Allowed says the request may read (write false) or write to the store
	// of p.
	Allowed(r *http.Request, p url.Values, write bool) bool
}

// Hasher is a store that says which of the hashes (SHA-256, hex) of files it
// has already: by hash, the item.
type Hasher interface {
	Has(r *http.Request, p url.Values, hashes []string) (map[string]Item, error)
}

// ErrNotFound is a file a store has not.
var ErrNotFound = errors.New("mediastore: not found")

// Registry is the stores of an admin, by name.
type Registry struct {
	pb     *presets.Builder
	mu     sync.RWMutex
	stores map[string]Store
	limits mediaguard.Limits
	// verdicts of the files put: the same bytes not checked again
	verdicts *mediaguard.Verdicts
}

var registries sync.Map

// Of is the registry of the stores of pb (made, and its service, once).
func Of(pb *presets.Builder) *Registry {
	if v, ok := registries.Load(pb); ok {
		return v.(*Registry)
	}
	r := &Registry{pb: pb, stores: map[string]Store{}, limits: mediaguard.DefaultLimits(), verdicts: mediaguard.NewVerdicts(0)}
	if v, loaded := registries.LoadOrStore(pb, r); loaded {
		return v.(*Registry)
	}
	r.serve()
	return r
}

// Limits sets the limits the files put are checked by.
func (reg *Registry) Limits(l mediaguard.Limits) *Registry {
	reg.limits = l
	return reg
}

// Register adds the store s (by its name; another of it, replaced).
func (reg *Registry) Register(s Store) *Registry {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.stores[s.Name()] = s
	return reg
}

// Store is the store name; nil, none.
func (reg *Registry) Store(name string) Store {
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	return reg.stores[name]
}

// EncodeParams are the params of a store as they go in its paths (base64url
// of the query; "-" none).
func EncodeParams(p url.Values) string {
	if len(p) == 0 {
		return "-"
	}
	return base64.RawURLEncoding.EncodeToString([]byte(p.Encode()))
}

// DecodeParams are the params of a path's.
func DecodeParams(s string) (url.Values, error) {
	if s == "" || s == "-" {
		return url.Values{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	return url.ParseQuery(string(b))
}

// Base is the address of the store name of p: its routes under it.
func (reg *Registry) Base(name string, p url.Values) string {
	return reg.pb.ServicePath(ServiceName) + "/" + name + "/" + EncodeParams(p) + "/"
}

// Display is where a file at path of the store name of p is shown.
func (reg *Registry) Display(name string, p url.Values, path string) string {
	return reg.Base(name, p) + "file/" + escapePath(path)
}

// LocalSrc is the reference of a text to the file at path of the store name:
// "store:<name>/<path>".
func LocalSrc(name, path string) string { return SrcPrefix + name + "/" + path }

// ParseSrc is the store and the path of a reference "store:<name>/<path>";
// ok false, not one.
func ParseSrc(src string) (name, path string, ok bool) {
	rest, ok := strings.CutPrefix(src, SrcPrefix)
	if !ok {
		return "", "", false
	}
	name, path, ok = strings.Cut(rest, "/")
	return name, path, ok && name != "" && path != ""
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}

// EditorStore is what an editor is told of a store: its name, its title,
// where it lists, puts, asks for hashes, and the base of the addresses its
// files are shown at (a Src "store:<name>/<path>" shown at display+path).
type EditorStore struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	List    string `json:"list"`
	Put     string `json:"put"`
	Has     string `json:"has,omitempty"`
	Display string `json:"display"`
}

// Editor is what an editor is told of the stores names of p (the ones
// registered, in order): its tabs, where it sends its images.
func (reg *Registry) Editor(ctx context.Context, p url.Values, names ...string) []EditorStore {
	var out []EditorStore
	for _, n := range names {
		s := reg.Store(n)
		if s == nil {
			continue
		}
		base := reg.Base(n, p)
		e := EditorStore{Name: n, Title: s.Title(ctx), List: base + "list", Put: base + "put", Display: base + "file/"}
		if _, ok := s.(Hasher); ok {
			e.Has = base + "has"
		}
		out = append(out, e)
	}
	return out
}

// serve registers the service of the stores.
func (reg *Registry) serve() {
	s := reg.pb.Service(ServiceName).
		Title(func(context.Context) string { return "Media stores" }).
		Description(func(context.Context) string {
			return "The stores of media by name (global, local…): listed, a file put (checked), the hashes it has, a file."
		}).
		Route("GET", "/{store}/{params}/list", "", nil).
		Route("POST", "/{store}/{params}/put", "", nil).
		Route("POST", "/{store}/{params}/has", "", nil).
		Route("GET", "/{store}/{params}/file/{path...}", "", nil)
	s.Handle("GET /{store}/{params}/list", http.HandlerFunc(reg.list))
	s.Handle("POST /{store}/{params}/put", http.HandlerFunc(reg.put))
	s.Handle("POST /{store}/{params}/has", http.HandlerFunc(reg.has))
	s.Handle("GET /{store}/{params}/file/{path...}", http.HandlerFunc(reg.file))
}

// of is the store and the params of a request; false, answered (not found,
// refused).
func (reg *Registry) of(w http.ResponseWriter, r *http.Request, write bool) (Store, url.Values, bool) {
	st := reg.Store(r.PathValue("store"))
	p, err := DecodeParams(r.PathValue("params"))
	if st == nil || err != nil {
		http.NotFound(w, r)
		return nil, nil, false
	}
	if !st.Allowed(r, p, write) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return nil, nil, false
	}
	return st, p, true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func (reg *Registry) list(w http.ResponseWriter, r *http.Request) {
	st, p, ok := reg.of(w, r, false)
	if !ok {
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 48
	}
	items, total, err := st.List(r, p, strings.TrimSpace(r.URL.Query().Get("q")), max(offset, 0), limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []Item{}
	}
	writeJSON(w, map[string]any{"items": items, "total": total})
}

// Refused is a file put refused: its name, why.
type Refused struct {
	Name     string               `json:"name"`
	Problems []mediaguard.Problem `json:"problems"`
	Error    string               `json:"error,omitempty"`
}

// put keeps the files posted ("file"), each checked first (x/mediaguard,
// its verdict by its hash): refused, said; an SVG, its rewriting kept.
func (reg *Registry) put(w http.ResponseWriter, r *http.Request) {
	st, p, ok := reg.of(w, r, true)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(reg.limits.MaxFile + 1<<20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	items, refused := []Item{}, []Refused{}
	for _, fh := range r.MultipartForm.File["file"] {
		name := path.Base(fh.Filename)
		if fh.Size > reg.limits.MaxFile {
			refused = append(refused, Refused{Name: name, Problems: []mediaguard.Problem{{Code: mediaguard.ProblemTooBig}}})
			continue
		}
		f, err := fh.Open()
		if err != nil {
			refused = append(refused, Refused{Name: name, Error: err.Error()})
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, reg.limits.MaxFile+1))
		_ = f.Close()
		if err != nil {
			refused = append(refused, Refused{Name: name, Error: err.Error()})
			continue
		}
		rep := reg.verdicts.Check(name, data, reg.limits)
		if rep.Kind != mediaguard.KindImage && rep.Kind != mediaguard.KindSVG {
			rep.Problems = append(rep.Problems, mediaguard.Problem{Code: mediaguard.ProblemImageInvalid, Detail: rep.Type})
		}
		if !rep.OK() {
			refused = append(refused, Refused{Name: name, Problems: rep.Problems})
			continue
		}
		if rep.Kind == mediaguard.KindSVG {
			data = rep.Clean
		}
		// kept by the extension of what it was checked as (a PNG named
		// x.html, x.png): served by it, never as another thing
		name = rep.SafeName(name)
		it, err := st.Put(r, p, name, data, rep)
		if err != nil {
			refused = append(refused, Refused{Name: name, Error: err.Error()})
			continue
		}
		items = append(items, it)
	}
	writeJSON(w, map[string]any{"items": items, "refused": refused})
}

// has answers which of the hashes asked the store has (a store that cannot
// say, none).
func (reg *Registry) has(w http.ResponseWriter, r *http.Request) {
	st, p, ok := reg.of(w, r, true)
	if !ok {
		return
	}
	var in struct {
		Hashes []string `json:"hashes"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	have := map[string]Item{}
	if h, ok := st.(Hasher); ok && len(in.Hashes) > 0 {
		var err error
		if have, err = h.Has(r, p, in.Hashes); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, map[string]any{"have": have})
}

// svgPolicy is the policy an SVG is served with: nothing runs, nothing is
// reached out of it.
const svgPolicy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; sandbox"

func (reg *Registry) file(w http.ResponseWriter, r *http.Request) {
	st, p, ok := reg.of(w, r, false)
	if !ok {
		return
	}
	data, ct, err := st.Open(r.Context(), p, r.PathValue("path"))
	if errors.Is(err, ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	// of no script whatever it is; an image or an SVG inline, anything
	// else (a store's file of another kind) a download, never a page
	w.Header().Set("Content-Security-Policy", svgPolicy)
	if !mediaguard.ImageType(ct) {
		ct = "application/octet-stream"
		w.Header().Set("Content-Disposition", "attachment")
	}
	w.Header().Set("Content-Type", ct)
	_, _ = w.Write(data)
}
