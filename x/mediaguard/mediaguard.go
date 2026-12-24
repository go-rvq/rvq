package mediaguard

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path"
	"strings"
)

// Limits are what a file may be.
type Limits struct {
	// MaxFile is the biggest file alone (an image, an SVG, a file in an
	// archive), bytes.
	MaxFile int64 `json:"maxFile"`
	// MaxArchive is the biggest archive, bytes.
	MaxArchive int64 `json:"maxArchive"`
	// MaxTotal is the most bytes the files of an archive make, unpacked.
	MaxTotal int64 `json:"maxTotal"`
	// MaxFiles is the most files an archive has.
	MaxFiles int `json:"maxFiles"`
	// SVGMaxElements and SVGMaxDepth: how many elements an SVG has, how deep
	// they nest, at most.
	SVGMaxElements int `json:"svgMaxElements"`
	SVGMaxDepth    int `json:"svgMaxDepth"`
	// MaxPixels is the biggest image (an SVG as drawn), width × height.
	MaxPixels int64 `json:"maxPixels"`
}

// DefaultLimits are the limits of an image of a text: 20 MB, an archive of
// 64 MB, 128 MB unpacked, 2000 files, an SVG of 50 000 elements 200 deep,
// 16384 × 16384 pixels.
func DefaultLimits() Limits {
	return Limits{MaxFile: 20 << 20, MaxArchive: 64 << 20, MaxTotal: 128 << 20, MaxFiles: 2000,
		SVGMaxElements: 50000, SVGMaxDepth: 200, MaxPixels: 16384 * 16384}
}

// The kinds of a file.
const (
	KindImage   = "image"
	KindSVG     = "svg"
	KindArchive = "archive"
	KindOther   = "other"
)

// The codes of the problems: stable, the words of each the client's and the
// server's (by the code).
const (
	ProblemTooBig          = "too-big"
	ProblemSVGInvalid      = "svg-invalid"
	ProblemSVGDoctype      = "svg-doctype"
	ProblemSVGScript       = "svg-script"
	ProblemSVGEvent        = "svg-event"
	ProblemSVGForeign      = "svg-foreign"
	ProblemSVGExternal     = "svg-external"
	ProblemSVGElements     = "svg-elements"
	ProblemSVGDepth        = "svg-depth"
	ProblemPixels          = "pixels"
	ProblemImageInvalid    = "image-invalid"
	ProblemArchiveInvalid  = "archive-invalid"
	ProblemArchiveTooMany  = "archive-too-many"
	ProblemArchiveTooBig   = "archive-too-big"
	ProblemArchivePath     = "archive-path"
	ProblemArchiveSizeLies = "archive-size-lies"
)

// Problem is what is wrong with a file: its code, where (a path in an
// archive; "" the file itself) and what (an element, an attribute, a size).
type Problem struct {
	Code   string `json:"code"`
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Report is what a file is.
type Report struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Type is its media type (image/png, image/svg+xml…)
	Type   string `json:"type,omitempty"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	// Width and Height of an image, of an SVG as drawn (px)
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
	// Entries is how many files an archive has
	Entries  int       `json:"entries,omitempty"`
	Problems []Problem `json:"problems,omitempty"`
	// Clean is an SVG accepted, rewritten: what is kept
	Clean []byte `json:"-"`
}

// Error is the problems of r as an error (nil, none): its name, each
// problem's words (in English: Problem.String).
func (r *Report) Error() error {
	if r.OK() {
		return nil
	}
	parts := make([]string, len(r.Problems))
	for i, p := range r.Problems {
		parts[i] = p.String()
	}
	return &RefusedError{Name: r.Name, Problems: r.Problems, text: r.Name + ": " + strings.Join(parts, "; ")}
}

// RefusedError is a file refused: its name, its problems.
type RefusedError struct {
	Name     string
	Problems []Problem
	text     string
}

func (e *RefusedError) Error() string { return "mediaguard: " + e.text }

// problemWords are the words of each problem, in English.
var problemWords = map[string]string{
	ProblemTooBig: "file too big", ProblemSVGInvalid: "invalid SVG", ProblemSVGDoctype: "SVG with a DOCTYPE or entities",
	ProblemSVGScript: "SVG with a script", ProblemSVGEvent: "SVG with an event", ProblemSVGForeign: "SVG with embedded HTML",
	ProblemSVGExternal: "SVG with an external reference", ProblemSVGElements: "SVG with too many elements",
	ProblemSVGDepth: "SVG nested too deep", ProblemPixels: "image too big to draw", ProblemImageInvalid: "invalid image",
	ProblemArchiveInvalid: "invalid archive", ProblemArchiveTooMany: "too many files in the archive",
	ProblemArchiveTooBig: "archive too big unpacked", ProblemArchivePath: "a path out of the archive",
	ProblemArchiveSizeLies: "a false declared size",
}

// String is the problem in English: where, what, its detail.
func (p Problem) String() string {
	s := problemWords[p.Code]
	if s == "" {
		s = p.Code
	}
	if p.Detail != "" {
		s += " (" + p.Detail + ")"
	}
	if p.Path != "" {
		s = p.Path + ": " + s
	}
	return s
}

// OK says the file has no problem.
func (r *Report) OK() bool { return len(r.Problems) == 0 }

func (r *Report) add(code, at, detail string) {
	r.Problems = append(r.Problems, Problem{Code: code, Path: at, Detail: detail})
}

// Check is what the file name of data is, by l: its kind by its content and
// its extension, checked as its kind is.
func Check(name string, data []byte, l Limits) *Report {
	sum := sha256.Sum256(data)
	r := &Report{Name: name, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	r.Kind, r.Type = kindOf(name, data)
	switch r.Kind {
	case KindArchive:
		if r.Size > l.MaxArchive {
			r.add(ProblemTooBig, "", "")
			return r
		}
		checkArchive(r, name, data, l)
	case KindSVG:
		if r.Size > l.MaxFile {
			r.add(ProblemTooBig, "", "")
			return r
		}
		checkSVG(r, "", data, l)
	case KindImage:
		if r.Size > l.MaxFile {
			r.add(ProblemTooBig, "", "")
			return r
		}
		checkImage(r, "", data, l)
	default:
		if r.Size > l.MaxFile {
			r.add(ProblemTooBig, "", "")
		}
	}
	return r
}

// KindOf is the kind of the file name by its extension and the start of its
// content (head: its first bytes, 512 enough), and its media type: what
// Check reads it as.
func KindOf(name string, head []byte) (kind, mediaType string) { return kindOf(name, head) }

// kindOf is the kind of the file name of data, and its media type.
func kindOf(name string, data []byte) (string, string) {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".zip", ".docx", ".odt", ".tar", ".tgz", ".gz":
		return KindArchive, archiveType(ext)
	case ".svg":
		return KindSVG, "image/svg+xml"
	}
	if bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return KindArchive, "application/zip"
	}
	ct := http.DetectContentType(data)
	switch ct {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return KindImage, ct
	case "application/x-gzip":
		return KindArchive, ct
	}
	if looksSVG(data) {
		return KindSVG, "image/svg+xml"
	}
	return KindOther, ct
}

func archiveType(ext string) string {
	switch ext {
	case ".zip":
		return "application/zip"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".odt":
		return "application/vnd.oasis.opendocument.text"
	case ".tar":
		return "application/x-tar"
	}
	return "application/gzip"
}

// looksSVG says data begins as an SVG does: an <svg (after a declaration,
// comments, a doctype).
func looksSVG(data []byte) bool {
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	return bytes.Contains(bytes.ToLower(head), []byte("<svg"))
}

// typeExts are the extensions of the media types of the images and SVGs
// checked, the first the one given.
var typeExts = map[string][]string{
	"image/png":     {".png"},
	"image/jpeg":    {".jpg", ".jpeg"},
	"image/gif":     {".gif"},
	"image/webp":    {".webp"},
	"image/svg+xml": {".svg"},
}

// SafeName is name with the extension of what r checked it is (an image, an
// SVG): its own when it is one of them, else that one in its place
// (`x.html` of a PNG, `x.png`) — a file kept is served by its extension,
// never as another thing than it was checked as. Of another kind, name as
// it is.
func (r *Report) SafeName(name string) string {
	exts, ok := typeExts[r.Type]
	if !ok || (r.Kind != KindImage && r.Kind != KindSVG) {
		return name
	}
	ext := path.Ext(name)
	for _, e := range exts {
		if strings.EqualFold(ext, e) {
			return name
		}
	}
	base := strings.TrimSuffix(name, ext)
	if base == "" {
		base = "image"
	}
	return base + exts[0]
}

// ImageType says t is a media type of an image or an SVG checked (one that
// is served inline).
func ImageType(t string) bool {
	_, ok := typeExts[t]
	return ok
}
