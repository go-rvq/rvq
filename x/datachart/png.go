package datachart

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// PNG is the SVG of a chart (Render's) as a PNG of width px (its height in
// proportion), on a white ground — a thumbnail: its shapes only, its texts
// not drawn (the rasterizer draws no text).
func PNG(svg string, width int) ([]byte, error) {
	if width < 16 || width > 2000 {
		return nil, fmt.Errorf("chart png: width %d (16 to 2000)", width)
	}
	// currentColor (the page's theme) as a grey
	svg = strings.ReplaceAll(svg, "currentColor", "#555")
	icon, err := oksvg.ReadIconStream(strings.NewReader(svg), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("chart png: %w", err)
	}
	vw, vh := icon.ViewBox.W, icon.ViewBox.H
	if vw <= 0 || vh <= 0 {
		return nil, fmt.Errorf("chart png: no view box")
	}
	height := int(float64(width) * vh / vw)
	if height < 1 {
		height = 1
	}
	icon.SetTarget(0, 0, float64(width), float64(height))
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	scanner := rasterx.NewScannerGV(width, height, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(width, height, scanner), 1)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("chart png: %w", err)
	}
	return buf.Bytes(), nil
}
