package media

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"

	"github.com/go-rvq/rvq/admin/media/base"
	"github.com/go-rvq/rvq/x/mediaguard"
)

// guardLimits are the limits of the files of the media library checked
// (x/mediaguard): its images and its SVGs.
var guardLimits = mediaguard.DefaultLimits()

// guardVerdicts keep what was checked by the hash of its bytes: the same
// file sent again, not checked again.
var guardVerdicts = mediaguard.NewVerdicts(0)

// GuardLimits are the limits the media library checks its images and SVGs
// by (the browser's check is told them: admin/mediaguard.Install).
func GuardLimits() mediaguard.Limits { return guardLimits }

// guardFile checks the file name opened by open before it is kept: an image
// or an SVG (by its extension or its first bytes) read and checked — refused,
// its problems the error (mediaguard.RefusedError); an SVG accepted, its
// rewriting in its place (never its bytes as sent) —; another file (a video,
// a PDF…) as it is, not read. ok false: the file is not one checked (keep
// the header the caller has).
func guardFile(name string, open func() (io.ReadCloser, error)) (fh base.File, svg bool, err error) {
	f, err := open()
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	head := make([]byte, 4096)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	kind, _ := mediaguard.KindOf(name, head)
	if kind != mediaguard.KindSVG && kind != mediaguard.KindImage {
		return nil, false, nil
	}
	rest, err := io.ReadAll(io.LimitReader(f, guardLimits.MaxFile+1-int64(n)))
	if err != nil {
		return nil, false, err
	}
	data := append(head, rest...)
	r := guardVerdicts.Check(name, data, guardLimits)
	if err := r.Error(); err != nil {
		return nil, false, err
	}
	if r.Kind == mediaguard.KindSVG {
		data = r.Clean
	}
	// kept by the extension of what it was checked as (a PNG named x.html,
	// x.png): served by it, never as another thing
	name = r.SafeName(name)
	return base.NewFileHeader(name, func() (base.Reader, error) { return bytes.NewReader(data), nil }), r.Kind == mediaguard.KindSVG, nil
}

// guardHeader is guardFile of a file posted: the header to keep (the one
// posted, when not checked), whether it is an SVG.
func guardHeader(fh *multipart.FileHeader) (any, bool, error) {
	g, svg, err := guardFile(fh.Filename, func() (io.ReadCloser, error) { return fh.Open() })
	if err != nil || g == nil {
		return fh, false, err
	}
	return g, svg, nil
}

// GuardBytes checks the file name of data as an upload to the media library
// is checked (guardFile): refused, the error; else what is kept — an SVG
// rewritten, another file as it is.
func GuardBytes(name string, data []byte) ([]byte, error) {
	r := guardVerdicts.Check(name, data, guardLimits)
	switch r.Kind {
	case mediaguard.KindSVG:
		if err := r.Error(); err != nil {
			return nil, err
		}
		return r.Clean, nil
	case mediaguard.KindImage:
		return data, r.Error()
	}
	return data, nil
}

// GuardImage checks the image name of data as an upload to the media
// library is checked, an image or an SVG only (another file, refused): the
// name to keep it by (of the extension of what it is: Report.SafeName), its
// bytes (an SVG rewritten).
func GuardImage(name string, data []byte) (string, []byte, error) {
	r := guardVerdicts.Check(name, data, guardLimits)
	if r.Kind != mediaguard.KindImage && r.Kind != mediaguard.KindSVG {
		return "", nil, fmt.Errorf("media: %s: not an image (%s)", name, r.Type)
	}
	if err := r.Error(); err != nil {
		return "", nil, err
	}
	if r.Kind == mediaguard.KindSVG {
		data = r.Clean
	}
	return r.SafeName(name), data, nil
}
