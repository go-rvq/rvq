package media

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/media/media_library"
	"github.com/go-rvq/rvq/admin/media/oss"
	"github.com/go-rvq/rvq/admin/media/storage"
	"github.com/go-rvq/rvq/admin/mediastore"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/mediaguard"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// The files of the media library checked as they are sent: an SVG of a
// script refused (said, nothing kept); one of shapes kept rewritten, an
// image of the library; any size of it the file itself; a PDF as it is.
func TestGuardUpload(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	pb := presets.New(i18n.New()).URIPrefix("/admin")
	pb.DataOperator(gorm2op.DataOperator(db))
	b := New(db)
	if err := b.Install(pb); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&media_library.MediaLibrary{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	old := oss.Storage
	oss.Storage = storage.NewFileSystem(dir)
	t.Cleanup(func() { oss.Storage = old })

	upload := func(name string, data []byte) (web.EventResponse, []media_library.MediaBox) {
		t.Helper()
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		fw, _ := w.CreateFormFile("NewFiles", name)
		fw.Write(data)
		w.Close()
		r := httptest.NewRequest("POST", "/admin/x?__execute_event__="+UploadMediaBoxesEvent, &body)
		r.Header.Set("Content-Type", w.FormDataContentType())
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		// as the admin runs it: a refusal said (EventHandlerWrapper)
		ctx := &web.EventContext{R: r, W: web.WrapResponseWriter(httptest.NewRecorder())}
		resp, err := presets.WrapEventHandler(uploadMediaBoxes(b)).Handle(ctx)
		if err != nil {
			t.Fatal(err)
		}
		boxes, _ := resp.Data.([]media_library.MediaBox)
		return resp, boxes
	}

	resp, boxes := upload("x.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`))
	if len(boxes) != 0 || !strings.Contains(shown(t, resp), "SVG with an event") {
		t.Errorf("a script's SVG: %+v %s", boxes, shown(t, resp))
	}
	var n int64
	db.Model(&media_library.MediaLibrary{}).Count(&n)
	if n != 0 {
		t.Errorf("kept: %d", n)
	}

	_, boxes = upload("logo.svg", []byte(`<?xml version="1.0"?><!-- x --><svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20" fill="#f00"/></svg>`))
	if len(boxes) != 1 {
		t.Fatalf("a clean SVG: %+v", boxes)
	}
	var m media_library.MediaLibrary
	db.First(&m)
	if m.SelectedType != media_library.ALLOW_TYPE_IMAGE {
		t.Errorf("an SVG an image: %q", m.SelectedType)
	}
	if m.File.URL("@qor_preview") != m.File.URL() {
		t.Errorf("a size of an SVG: %s", m.File.URL("@qor_preview"))
	}
	f, err := oss.Storage.GetStream(m.File.URL())
	if err != nil {
		t.Fatal(err)
	}
	kept, _ := io.ReadAll(f)
	if strings.Contains(string(kept), "<!--") || strings.Contains(string(kept), "<?xml") || !strings.Contains(string(kept), `<rect width="40"`) {
		t.Errorf("kept as sent, not rewritten: %s", kept)
	}

	// a file not an image: as it is (not read whole, not refused)
	if _, boxes := upload("doc.pdf", []byte("%PDF-1.4 ...")); len(boxes) != 1 {
		t.Errorf("a PDF: %+v", boxes)
	}

}

// shown is what the response draws in its portals.
func shown(t *testing.T, r web.EventResponse) string {
	t.Helper()
	var out strings.Builder
	for _, u := range r.UpdatePortals {
		out.WriteString(h.MustString(u.Body, context.Background()))
	}
	return out.String()
}

// GuardBytes: an SVG rewritten, one refused, another file as it is.
func TestGuardBytes(t *testing.T) {
	clean, err := GuardBytes("a.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><!-- c --><rect/></svg>`))
	if err != nil || strings.Contains(string(clean), "<!--") {
		t.Errorf("clean: %v %s", err, clean)
	}
	if _, err := GuardBytes("b.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`)); err == nil {
		t.Error("a script's SVG kept")
	}
	if data, err := GuardBytes("c.txt", []byte("x")); err != nil || string(data) != "x" {
		t.Errorf("a text: %v %s", err, data)
	}
}

// The media library a store of media ("global", registered with it): an
// image put kept as one of it, listed, opened; its Src its own address.
func TestGlobalStore(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	pb := presets.New(i18n.New()).URIPrefix("/admin")
	pb.DataOperator(gorm2op.DataOperator(db))
	b := New(db)
	if err := b.Install(pb); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&media_library.MediaLibrary{}); err != nil {
		t.Fatal(err)
	}
	old := oss.Storage
	oss.Storage = storage.NewFileSystem(t.TempDir())
	t.Cleanup(func() { oss.Storage = old })

	st := mediastore.Of(pb).Store(GlobalStoreName)
	if st == nil {
		t.Fatal("not registered")
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2"/>`)
	rep := mediaguard.Check("marca.svg", svg, mediaguard.DefaultLimits())
	r := httptest.NewRequest("POST", "/", nil)
	it, err := st.Put(r, nil, "marca.svg", rep.Clean, rep)
	if err != nil || !strings.HasPrefix(it.Src, "/system/media_libraries/") || it.Src != it.URL || it.Thumb != it.URL {
		t.Fatalf("put: %+v %v", it, err)
	}
	items, total, err := st.List(r, nil, "marca", 0, 10)
	if err != nil || total != 1 || items[0].Name != "marca.svg" {
		t.Errorf("list: %+v %d %v", items, total, err)
	}
	data, ct, err := st.Open(context.Background(), nil, it.Path)
	if err != nil || ct != "image/svg+xml" || !strings.Contains(string(data), `width="4"`) {
		t.Errorf("open: %s %s %v", data, ct, err)
	}
}

// GuardImage: an image named by what it is (a PNG named .html, .png); not an
// image, refused.
func TestGuardImage(t *testing.T) {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	if name, _, err := GuardImage("x.html", b.Bytes()); err != nil || name != "x.png" {
		t.Errorf("a PNG named .html: %q %v", name, err)
	}
	if _, _, err := GuardImage("x.html", []byte("<script>x()</script>")); err == nil {
		t.Error("an HTML taken as an image")
	}
}
