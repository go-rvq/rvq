package mediaguard

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
)

// checkArchive checks the archive name of data: a zip (a .docx, an .odt
// too) by its index first, a tar (gzipped or not) as it is read; each of
// its files of a path inside it, MaxFiles of them, MaxTotal bytes together,
// MaxFile each; its SVGs and images checked.
func checkArchive(r *Report, name string, data []byte, l Limits) {
	if bytes.HasPrefix(data, []byte("PK")) {
		checkZip(r, data, l)
		return
	}
	var in io.Reader = bytes.NewReader(data)
	if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		gz, err := gzip.NewReader(in)
		if err != nil {
			r.add(ProblemArchiveInvalid, "", err.Error())
			return
		}
		defer gz.Close()
		// what it inflates to: MaxTotal and the headers of MaxFiles at
		// most (a stream past that, refused — whatever its headers say)
		in = &capReader{r: gz, left: l.MaxTotal + int64(l.MaxFiles+2)*1024 + 1<<20}
	}
	checkTar(r, in, l)
}

// errInflated is a stream that inflates past its ceiling.
var errInflated = errors.New("mediaguard: an archive that inflates past its limits")

// capReader reads left bytes of r at most; past them, errInflated.
type capReader struct {
	r    io.Reader
	left int64
}

func (c *capReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, errInflated
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}

// safePath says the path p of a file of an archive stays inside it.
func safePath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	c := path.Clean(p)
	return c != ".." && !strings.HasPrefix(c, "../")
}

// checkZip checks a zip: its index (how many, how big they say they are)
// before any is read; then its SVGs and images, each read with a ceiling of
// what it says (one that holds more, refused).
func checkZip(r *Report, data []byte, l Limits) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		r.add(ProblemArchiveInvalid, "", err.Error())
		return
	}
	var total uint64
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		r.Entries++
		if !safePath(f.Name) {
			r.add(ProblemArchivePath, f.Name, "")
		}
		// summed checked before it is added: never a total overflowed
		if f.UncompressedSize64 > uint64(l.MaxTotal)-total {
			r.add(ProblemArchiveTooBig, f.Name, strconv.FormatUint(f.UncompressedSize64, 10))
			return
		}
		total += f.UncompressedSize64
	}
	if r.Entries > l.MaxFiles {
		r.add(ProblemArchiveTooMany, "", strconv.Itoa(r.Entries))
		return
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !inner(f.Name) {
			continue
		}
		if f.UncompressedSize64 > uint64(l.MaxFile) {
			r.add(ProblemTooBig, f.Name, "")
			continue
		}
		rc, err := f.Open()
		if err != nil {
			r.add(ProblemArchiveInvalid, f.Name, err.Error())
			continue
		}
		body, err := readAtMost(rc, int64(f.UncompressedSize64))
		_ = rc.Close()
		if err != nil {
			r.add(ProblemArchiveSizeLies, f.Name, "")
			continue
		}
		checkInner(r, f.Name, body, l)
	}
}

// checkTar checks a tar as it is read: each file counted and summed as it
// comes (the stream stopped past MaxFiles, MaxTotal), its SVGs and images
// checked.
func checkTar(r *Report, in io.Reader, l Limits) {
	t := tar.NewReader(in)
	var total int64
	headers := 0
	for {
		hd, err := t.Next()
		if err == io.EOF {
			return
		}
		if errors.Is(err, errInflated) {
			r.add(ProblemArchiveTooBig, "", "")
			return
		}
		if err != nil {
			r.add(ProblemArchiveInvalid, "", err.Error())
			return
		}
		// every header counted (a stream of links, of folders, too)
		if headers++; headers > l.MaxFiles*2 {
			r.add(ProblemArchiveTooMany, "", strconv.Itoa(headers))
			return
		}
		if hd.Size < 0 || hd.Size > l.MaxTotal-total {
			r.add(ProblemArchiveTooBig, hd.Name, strconv.FormatInt(hd.Size, 10))
			return
		}
		if hd.Typeflag != tar.TypeReg {
			total += hd.Size
			continue
		}
		r.Entries++
		if r.Entries > l.MaxFiles {
			r.add(ProblemArchiveTooMany, "", strconv.Itoa(r.Entries))
			return
		}
		if !safePath(hd.Name) {
			r.add(ProblemArchivePath, hd.Name, "")
		}
		total += hd.Size
		if !inner(hd.Name) {
			continue
		}
		if hd.Size > l.MaxFile {
			r.add(ProblemTooBig, hd.Name, "")
			continue
		}
		body, err := readAtMost(t, hd.Size)
		if err != nil {
			r.add(ProblemArchiveSizeLies, hd.Name, "")
			return
		}
		checkInner(r, hd.Name, body, l)
	}
}

// inner says the file name of an archive is checked by its content: an
// SVG, an image.
func inner(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	}
	return false
}

// checkInner checks a file of an archive: an SVG as an SVG (by its
// extension or its content), an image as an image.
func checkInner(r *Report, name string, body []byte, l Limits) {
	if strings.EqualFold(path.Ext(name), ".svg") || (!isImage(body) && looksSVG(body)) {
		checkSVG(r, name, body, l)
		return
	}
	checkImage(r, name, body, l)
}

// errMore is a file of an archive that holds more than it says.
var errMore = errors.New("mediaguard: more than said")

// readAtMost reads n bytes of in, never more: one more, errMore.
func readAtMost(in io.Reader, n int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(in, n+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > n {
		return nil, errMore
	}
	return data, nil
}
