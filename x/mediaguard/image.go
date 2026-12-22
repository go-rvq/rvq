package mediaguard

import (
	"bytes"
	"image"
	_ "image/gif"  // the GIF decoder
	_ "image/jpeg" // the JPEG decoder
	_ "image/png"  // the PNG decoder
	"net/http"
	"strconv"

	_ "golang.org/x/image/webp" // the WebP decoder
)

// checkImage checks the image data (at, its path in an archive): its type
// and size by its header (DecodeConfig: never decoded whole), MaxPixels at
// most.
func checkImage(r *Report, at string, data []byte, l Limits) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		r.add(ProblemImageInvalid, at, err.Error())
		return
	}
	if l.MaxPixels > 0 && int64(cfg.Width)*int64(cfg.Height) > l.MaxPixels {
		r.add(ProblemPixels, at, strconv.Itoa(cfg.Width)+"×"+strconv.Itoa(cfg.Height))
		return
	}
	if at == "" {
		r.Width, r.Height = cfg.Width, cfg.Height
		if r.Type == "" {
			r.Type = "image/" + format
		}
	}
}

// isImage says data is an image (PNG, JPEG, GIF, WebP) by its content.
func isImage(data []byte) bool {
	switch http.DetectContentType(data) {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	}
	return false
}
