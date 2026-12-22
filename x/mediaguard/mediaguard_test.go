package mediaguard

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"image"
	"image/png"
	"strings"
	"testing"
)

func codes(r *Report) string {
	var out []string
	for _, p := range r.Problems {
		out = append(out, p.Code)
	}
	return strings.Join(out, ",")
}

// An SVG that runs, that reaches out, that is a bomb: refused, by its
// reason; one of shapes, text, gradients, anchors and a data: image:
// accepted, rewritten — its namespaces of others, its comments out.
func TestSVG(t *testing.T) {
	l := DefaultLimits()
	for name, c := range map[string]struct{ svg, want string }{
		"script":       {`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, ProblemSVGScript},
		"event":        {`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`, ProblemSVGEvent},
		"event deep":   {`<svg xmlns="http://www.w3.org/2000/svg"><g><rect onclick="x()"/></g></svg>`, ProblemSVGEvent},
		"foreign":      {`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div/></foreignObject></svg>`, ProblemSVGForeign},
		"js href":      {`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><a xlink:href="javascript:alert(1)"><text>x</text></a></svg>`, ProblemSVGExternal},
		"http image":   {`<svg xmlns="http://www.w3.org/2000/svg"><image href="http://evil/x.png"/></svg>`, ProblemSVGExternal},
		"svg data":     {`<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/svg+xml;base64,PHN2Zz4="/></svg>`, ProblemSVGExternal},
		"use extern":   {`<svg xmlns="http://www.w3.org/2000/svg"><use href="other.svg#a"/></svg>`, ProblemSVGExternal},
		"css import":   {`<svg xmlns="http://www.w3.org/2000/svg"><style>@import url(http://evil/a.css);</style></svg>`, ProblemSVGExternal},
		"css url":      {`<svg xmlns="http://www.w3.org/2000/svg"><rect style="fill:url(http://evil/p)"/></svg>`, ProblemSVGExternal},
		"paint url":    {`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(http://evil/p)"/></svg>`, ProblemSVGExternal},
		"doctype":      {`<!DOCTYPE svg [<!ENTITY a "aaaa">]><svg xmlns="http://www.w3.org/2000/svg">&a;</svg>`, ProblemSVGDoctype},
		"animate":      {`<svg xmlns="http://www.w3.org/2000/svg"><a><animate attributeName="href" to="javascript:alert(1)"/></a></svg>`, ProblemSVGScript},
		"not svg":      {`<html><svg/></html>`, ProblemSVGInvalid},
		"broken":       {`<svg xmlns="http://www.w3.org/2000/svg"><g></svg>`, ProblemSVGInvalid},
		"huge":         {`<svg xmlns="http://www.w3.org/2000/svg" width="50000" height="50000"/>`, ProblemPixels},
		"huge in cm":   {`<svg xmlns="http://www.w3.org/2000/svg" width="2000cm" height="2000cm"/>`, ProblemPixels},
		"huge viewbox": {`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 60000 60000"/>`, ProblemPixels},
	} {
		r := Check(name+".svg", []byte(c.svg), l)
		if r.Kind != KindSVG || !strings.Contains(codes(r), c.want) || r.Clean != nil {
			t.Errorf("%s: %s %q, want %s", name, r.Kind, codes(r), c.want)
		}
	}

	// too many elements, too deep
	many := `<svg xmlns="http://www.w3.org/2000/svg">` + strings.Repeat(`<rect/>`, 60) + `</svg>`
	deep := `<svg xmlns="http://www.w3.org/2000/svg">` + strings.Repeat(`<g>`, 30) + strings.Repeat(`</g>`, 30) + `</svg>`
	small := Limits{MaxFile: 1 << 20, SVGMaxElements: 50, SVGMaxDepth: 20, MaxPixels: 1 << 30}
	if r := Check("m.svg", []byte(many), small); codes(r) != ProblemSVGElements {
		t.Errorf("many: %s", codes(r))
	}
	if r := Check("d.svg", []byte(deep), small); codes(r) != ProblemSVGDepth {
		t.Errorf("deep: %s", codes(r))
	}

	// a good one: kept rewritten
	good := `<?xml version="1.0"?>
<!-- made by an editor -->
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape"
     width="120mm" height="80mm" viewBox="0 0 120 80" inkscape:version="1.2">
  <defs><linearGradient id="g"><stop offset="0" stop-color="#fff"/></linearGradient></defs>
  <style>.a { fill: url(#g); }</style>
  <rect class="a" width="120" height="80" fill="url(#g)"/>
  <inkscape:layer><rect/></inkscape:layer>
  <a xlink:href="#top"><text x="10" y="20" xml:space="preserve">Olá &amp; até</text></a>
  <image href="data:image/png;base64,iVBORw0KGgo=" width="1" height="1"/>
</svg>`
	r := Check("good.svg", []byte(good), l)
	if !r.OK() {
		t.Fatalf("good: %v", r.Problems)
	}
	clean := string(r.Clean)
	for _, want := range []string{`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`,
		`fill="url(#g)"`, `xlink:href="#top"`, `xml:space="preserve"`, `Olá &amp; até`, `.a { fill: url(#g); }`, `href="data:image/png;base64,`} {
		if !strings.Contains(clean, want) {
			t.Errorf("clean: no %s in\n%s", want, clean)
		}
	}
	for _, not := range []string{"inkscape", "<!--", "<?xml"} {
		if strings.Contains(clean, not) {
			t.Errorf("clean: %s kept\n%s", not, clean)
		}
	}
	if r.Width != 454 || r.Height != 302 {
		t.Errorf("size: %d×%d", r.Width, r.Height)
	}
	// the rewriting, checked again: the same
	if r2 := Check("again.svg", r.Clean, l); !r2.OK() || string(r2.Clean) != clean {
		t.Errorf("again: %v\n%s", r2.Problems, r2.Clean)
	}
}

func pngOf(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

// An image: its type and size by its header; too big, refused; not one,
// refused; an SVG named as a PNG checked as an SVG.
func TestImage(t *testing.T) {
	l := DefaultLimits()
	r := Check("a.png", pngOf(30, 20), l)
	if !r.OK() || r.Kind != KindImage || r.Type != "image/png" || r.Width != 30 || r.Height != 20 || len(r.SHA256) != 64 {
		t.Errorf("png: %+v", r)
	}
	l.MaxPixels = 100
	if r := Check("b.png", pngOf(30, 20), l); codes(r) != ProblemPixels {
		t.Errorf("pixels: %s", codes(r))
	}
	if r := Check("c.png", []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="x()"/>`), DefaultLimits()); r.Kind != KindSVG || codes(r) != ProblemSVGEvent {
		t.Errorf("an SVG named png: %s %s", r.Kind, codes(r))
	}
	l = DefaultLimits()
	l.MaxFile = 10
	if r := Check("d.png", pngOf(30, 20), l); codes(r) != ProblemTooBig {
		t.Errorf("too big: %s", codes(r))
	}
}

func zipOf(t *testing.T, files map[string]string) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(body))
	}
	_ = w.Close()
	return b.Bytes()
}

// An archive: its index first, its SVGs and images checked inside it; a
// path out of it, a file of a size it lies about, too many files, too big
// unpacked — refused; a tar.gz read as it comes.
func TestArchive(t *testing.T) {
	l := DefaultLimits()
	ok := zipOf(t, map[string]string{"README.md": "# T", "img/a.svg": `<svg xmlns="http://www.w3.org/2000/svg"/>`, "img/b.png": string(pngOf(2, 2))})
	if r := Check("src.zip", ok, l); !r.OK() || r.Entries != 3 || r.Kind != KindArchive {
		t.Errorf("ok: %+v", r)
	}
	bad := zipOf(t, map[string]string{"img/x.svg": `<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`, "../out.md": "x"})
	r := Check("bad.zip", bad, l)
	if !strings.Contains(codes(r), ProblemSVGScript) || !strings.Contains(codes(r), ProblemArchivePath) {
		t.Errorf("bad: %v", r.Problems)
	}
	for _, p := range r.Problems {
		if p.Code == ProblemSVGScript && p.Path != "img/x.svg" {
			t.Errorf("where: %+v", p)
		}
	}
	// a docx is a zip: its media checked
	docx := zipOf(t, map[string]string{"word/document.xml": "<w:document/>", "word/media/image1.svg": `<svg xmlns="http://www.w3.org/2000/svg" onload="x()"/>`})
	if r := Check("t.docx", docx, l); r.Kind != KindArchive || codes(r) != ProblemSVGEvent {
		t.Errorf("docx: %s %s", r.Kind, codes(r))
	}
	small := l
	small.MaxFiles = 2
	if r := Check("ok.zip", ok, small); codes(r) != ProblemArchiveTooMany {
		t.Errorf("too many: %s", codes(r))
	}
	small = l
	small.MaxTotal = 10
	if r := Check("ok.zip", ok, small); codes(r) != ProblemArchiveTooBig {
		t.Errorf("too big unpacked: %s", codes(r))
	}
	// a file that holds more than its index says
	lie := zipOf(t, map[string]string{"a.svg": `<svg xmlns="http://www.w3.org/2000/svg"><rect/><rect/></svg>`})
	zr, _ := zip.NewReader(bytes.NewReader(lie), int64(len(lie)))
	h := zr.File[0].FileHeader
	lieSize := bytes.Replace(lie, le32(uint32(h.UncompressedSize64)), le32(5), -1)
	if r := Check("lie.zip", lieSize, l); !strings.Contains(codes(r), ProblemArchiveSizeLies) && !strings.Contains(codes(r), ProblemArchiveInvalid) {
		t.Errorf("a size that lies: %v", r.Problems)
	}

	// a tar.gz: read as it comes
	var tb bytes.Buffer
	gz := gzip.NewWriter(&tb)
	tw := tar.NewWriter(gz)
	add := func(name, body string) {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	add("src/a.md", "# A")
	add("src/i.svg", `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`)
	add("src/big.md", strings.Repeat("x", 200))
	_ = tw.Close()
	_ = gz.Close()
	if r := Check("src.tar.gz", tb.Bytes(), l); codes(r) != ProblemSVGForeign || r.Entries != 3 {
		t.Errorf("tar.gz: %s %d", codes(r), r.Entries)
	}
	small = l
	small.MaxTotal = 100
	if r := Check("src.tar.gz", tb.Bytes(), small); !strings.Contains(codes(r), ProblemArchiveTooBig) {
		t.Errorf("tar.gz too big: %s", codes(r))
	}
}

func le32(v uint32) []byte {
	return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}
}

// The verdicts: the same bytes and extension checked once — its report
// again, of the name asked; another extension, checked again.
func TestVerdicts(t *testing.T) {
	v := NewVerdicts(2)
	bad := []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="x()"/>`)
	a := v.Check("a.svg", bad, DefaultLimits())
	b := v.Check("b.svg", bad, DefaultLimits())
	if a.OK() || b.OK() || b.Name != "b.svg" || codes(a) != codes(b) || v.order.Len() != 1 {
		t.Errorf("cached: %+v %+v %d", a, b, v.order.Len())
	}
	v.Check("c.png", pngOf(1, 1), DefaultLimits())
	v.Check("d.png", pngOf(2, 1), DefaultLimits())
	if v.order.Len() != 2 {
		t.Errorf("its size: %d", v.order.Len())
	}
}
