package ideview

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	h "github.com/go-rvq/htmlgo"
)

// The IDE of the FS of a key: its files read, nothing written; a key not
// seen a 404, one not allowed a 403; its code served.
func TestHandler(t *testing.T) {
	files := fstest.MapFS{"main.gad": {Data: []byte("x := 1\n")}}
	hd := &Handler{
		FS: func(r *http.Request, key string) (fs.FS, string, error) {
			switch key {
			case "ok":
				return files, "snap", nil
			case "denied":
				return nil, "", errors.New("no")
			}
			return nil, "", ErrNotFound
		},
		Assets: fstest.MapFS{"gadide.js": {Data: []byte("js")}},
	}
	mux := http.NewServeMux()
	mux.Handle("GET "+KeyPattern, hd)
	mux.Handle("POST "+KeyPattern, hd)
	mux.Handle("PUT "+KeyPattern, hd)
	do := func(method, url, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		return w
	}
	if w := do("GET", "/ok/api/ide/file?path=main.gad", ""); !strings.Contains(w.Body.String(), `"content":"x := 1\n"`) {
		t.Errorf("file: %d %s", w.Code, w.Body.String())
	}
	if w := do("PUT", "/ok/api/ide/file", `{"path":"main.gad","content":"y"}`); w.Code != http.StatusForbidden {
		t.Errorf("written: %d", w.Code)
	}
	if w := do("GET", "/gone/api/ide/tree", ""); w.Code != http.StatusNotFound {
		t.Errorf("not seen: %d", w.Code)
	}
	if w := do("GET", "/denied/api/ide/tree", ""); w.Code != http.StatusForbidden {
		t.Errorf("not allowed: %d", w.Code)
	}
	if w := do("GET", "/ok/gadide.js", ""); w.Body.String() != "js" {
		t.Errorf("its code: %d %q", w.Code, w.Body.String())
	}
	if !strings.Contains(h2s(Tag("/admin/!x/ok", "80vh")), `base='/admin/!x/ok/'`) {
		t.Errorf("tag: %s", h2s(Tag("/admin/!x/ok", "80vh")))
	}
}

func h2s(c h.HTMLComponent) string { return h.MustString(c, context.Background()) }
