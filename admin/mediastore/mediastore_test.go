package mediastore

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/mediaguard"
)

// memStore is a store in memory, of the params' "of" (a record): who
// writes, the param "w".
type memStore struct {
	files map[string][]byte
}

func (s *memStore) Name() string                     { return "local" }
func (s *memStore) Title(ctx context.Context) string { return "Local" }
func (s *memStore) Allowed(r *http.Request, p url.Values, write bool) bool {
	return p.Get("of") == "a" && (!write || p.Get("w") == "1")
}
func (s *memStore) List(r *http.Request, p url.Values, q string, offset, limit int) ([]Item, int, error) {
	var out []Item
	for n := range s.files {
		if strings.Contains(n, q) {
			out = append(out, Item{Path: n, Name: n, Src: LocalSrc("local", n)})
		}
	}
	return out, len(out), nil
}
func (s *memStore) Put(r *http.Request, p url.Values, name string, data []byte, rep *mediaguard.Report) (Item, error) {
	s.files[name] = data
	return Item{Path: name, Name: name, Src: LocalSrc("local", name), SHA256: rep.SHA256}, nil
}
func (s *memStore) Open(ctx context.Context, p url.Values, path string) ([]byte, string, error) {
	d, ok := s.files[path]
	if !ok {
		return nil, "", ErrNotFound
	}
	ct := "image/png"
	switch {
	case strings.HasSuffix(path, ".svg"):
		ct = "image/svg+xml"
	case strings.HasSuffix(path, ".html"):
		ct = "text/html"
	}
	return d, ct, nil
}
func (s *memStore) Has(r *http.Request, p url.Values, hashes []string) (map[string]Item, error) {
	return map[string]Item{hashes[0]: {Path: "x.svg"}}, nil
}

func serve(reg *Registry, method, pattern, target string, body *bytes.Buffer, ct string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{store}/{params}/list", reg.list)
	mux.HandleFunc("POST /{store}/{params}/put", reg.put)
	mux.HandleFunc("POST /{store}/{params}/has", reg.has)
	mux.HandleFunc("GET /{store}/{params}/file/{path...}", reg.file)
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, target, body)
		r.Header.Set("Content-Type", ct)
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

// The routes of a store: its params in its path; what it may not, refused;
// a file put checked first — a script's SVG refused, a clean one kept
// rewritten, a text not an image —; the hashes it has; a file served an
// image only.
func TestService(t *testing.T) {
	pb := presets.New(i18n.New()).URIPrefix("/admin")
	reg := Of(pb)
	if Of(pb) != reg {
		t.Fatal("not once")
	}
	st := &memStore{files: map[string][]byte{"capa.png": []byte("png")}}
	reg.Register(st)
	read := EncodeParams(url.Values{"of": {"a"}})
	write := EncodeParams(url.Values{"of": {"a"}, "w": {"1"}})

	if w := serve(reg, "GET", "", "/local/"+read+"/list?q=capa", nil, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"src":"store:local/capa.png"`) {
		t.Errorf("list: %d %s", w.Code, w.Body)
	}
	if w := serve(reg, "GET", "", "/local/"+EncodeParams(url.Values{"of": {"b"}})+"/list", nil, ""); w.Code != 403 {
		t.Errorf("another's: %d", w.Code)
	}
	if w := serve(reg, "GET", "", "/other/-/list", nil, ""); w.Code != 404 {
		t.Errorf("no store: %d", w.Code)
	}

	put := func(params string, files map[string]string) *httptest.ResponseRecorder {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		for n, d := range files {
			fw, _ := mw.CreateFormFile("file", n)
			fw.Write([]byte(d))
		}
		mw.Close()
		return serve(reg, "POST", "", "/local/"+params+"/put", &b, mw.FormDataContentType())
	}
	if w := put(read, map[string]string{"a.svg": "<svg/>"}); w.Code != 403 {
		t.Errorf("put by who reads: %d", w.Code)
	}
	w := put(write, map[string]string{
		"bad.svg":  `<svg xmlns="http://www.w3.org/2000/svg" onload="x()"/>`,
		"good.svg": `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><!-- c --><rect/></svg>`,
		"nota.txt": "texto",
	})
	var out struct {
		Items   []Item    `json:"items"`
		Refused []Refused `json:"refused"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || len(out.Items) != 1 || out.Items[0].Name != "good.svg" || len(out.Refused) != 2 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if kept := string(st.files["good.svg"]); strings.Contains(kept, "<!--") || strings.Contains(kept, "<?xml") {
		t.Errorf("kept as sent: %s", kept)
	}
	if _, ok := st.files["bad.svg"]; ok {
		t.Error("a script's SVG kept")
	}

	var hb bytes.Buffer
	hb.WriteString(`{"hashes":["abc"]}`)
	if w := serve(reg, "POST", "", "/local/"+write+"/has", &hb, "application/json"); w.Code != 200 || !strings.Contains(w.Body.String(), `"abc":{"path":"x.svg"`) {
		t.Errorf("has: %d %s", w.Code, w.Body)
	}

	w = serve(reg, "GET", "", "/local/"+read+"/file/good.svg", nil, "")
	if w.Code != 200 || w.Header().Get("Content-Security-Policy") != svgPolicy || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("file: %d %v", w.Code, w.Header())
	}
	if w := serve(reg, "GET", "", "/local/"+read+"/file/none.png", nil, ""); w.Code != 404 {
		t.Errorf("none: %d", w.Code)
	}

	// a PNG named x.html: kept as x.png (by what it was checked as)
	var pb2 bytes.Buffer
	_ = png.Encode(&pb2, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	w = put(write, map[string]string{"x.html": pb2.String()})
	if _, ok := st.files["x.png"]; !ok || st.files["x.html"] != nil || !strings.Contains(w.Body.String(), `"name":"x.png"`) {
		t.Errorf("a PNG named .html: %s %v", w.Body, len(st.files))
	}
	// a file of a store not an image: a download, never a page
	st.files["old.html"] = []byte("<script>x()</script>")
	w = serve(reg, "GET", "", "/local/"+read+"/file/old.html", nil, "")
	if ct := w.Header().Get("Content-Type"); ct != "application/octet-stream" || w.Header().Get("Content-Disposition") != "attachment" ||
		w.Header().Get("Content-Security-Policy") != svgPolicy {
		t.Errorf("not an image served: %v", w.Header())
	}
}

// The params of a path, the references of a text, what an editor is told.
func TestParamsSrcEditor(t *testing.T) {
	p := url.Values{"pub": {"1"}}
	if got, err := DecodeParams(EncodeParams(p)); err != nil || got.Get("pub") != "1" {
		t.Errorf("params: %v %v", got, err)
	}
	if got, _ := DecodeParams("-"); len(got) != 0 || EncodeParams(nil) != "-" {
		t.Error("no params")
	}
	if n, pth, ok := ParseSrc("store:local/img/capa.png"); !ok || n != "local" || pth != "img/capa.png" {
		t.Errorf("src: %s %s %v", n, pth, ok)
	}
	if _, _, ok := ParseSrc("/system/x.png"); ok {
		t.Error("not a store's")
	}
	pb := presets.New(i18n.New()).URIPrefix("/admin")
	reg := Of(pb).Register(&memStore{files: map[string][]byte{}})
	es := reg.Editor(context.Background(), p, "local", "none")
	base := "/admin/!mediastore/local/" + EncodeParams(p) + "/"
	if len(es) != 1 || es[0].List != base+"list" || es[0].Put != base+"put" || es[0].Has != base+"has" || es[0].Display != base+"file/" {
		t.Errorf("editor: %+v", es)
	}
	if d := reg.Display("local", p, "a b/c.png"); d != base+"file/a%20b/c.png" {
		t.Errorf("display: %s", d)
	}
}
