package datachart

import (
	"hash/fnv"
	stdhtml "html"
	"math"
	"strconv"
	"strings"
)

// Palette are the colors of the series: Okabe-Ito's, told apart by who does
// not see every color (deuteranopia, protanopia, tritanopia).
var Palette = []string{"#0072B2", "#E69F00", "#009E73", "#CC79A7", "#56B4E9", "#D55E00", "#F0E442", "#999999"}

func color(i int) string { return Palette[i%len(Palette)] }

// Render is the SVG of the chart of t as s says: its text and lines in
// currentColor (the page's theme), its <title> (Title, else Alt) and
// <desc> (Alt). Deterministic.
func Render(s *Spec, t Table) (string, error) {
	if err := s.Check(); err != nil {
		return "", err
	}
	p, err := prepare(s, t)
	if err != nil {
		return "", err
	}
	c := newCanvas(s, p)
	switch s.Type {
	case Bar:
		if s.Horizontal {
			c.barsH()
		} else {
			c.barsV()
		}
	case Line, Area:
		c.lines(s.Type == Area)
	case Pie, Donut:
		c.pie(s.Type == Donut)
	case Scatter:
		c.scatter()
	}
	return c.svg(), nil
}

// canvas is a chart being drawn: its spec, its data, its plot's box, the
// SVG of its parts.
type canvas struct {
	s    *Spec
	p    *prepared
	w, h float64
	// the plot's box
	l, t, r, b float64
	nf         numFormat
	out        strings.Builder
	legend     []string
}

func newCanvas(s *Spec, p *prepared) *canvas {
	w, h := s.size()
	c := &canvas{s: s, p: p, w: w, h: h, nf: formatOf(s.Locale)}
	c.l, c.t, c.r, c.b = 56, 16, w-16, h-40
	if s.Title != "" {
		c.t += 24
	}
	// the room of the titles of the axes: the categories' (X) under the
	// plot, the values' (Y) at its side — lying bars, the other way round
	bottom, side := s.Axes.X, s.Axes.Y
	if s.Type == Bar && s.Horizontal {
		bottom, side = side, bottom
	}
	if bottom != "" {
		c.b -= 18
	}
	if side != "" {
		c.l += 18
	}
	if c.showLegend() {
		c.b -= 22
	}
	// a box of the plot always (a size too small for its parts: theirs
	// drawn over)
	c.r = math.Max(c.r, c.l+40)
	c.b = math.Max(c.b, c.t+40)
	return c
}

// showLegend says the legend is drawn: two series or more, a pie.
func (c *canvas) showLegend() bool {
	if c.s.NoLegend {
		return false
	}
	return len(c.s.Y) > 1 || c.s.Type == Pie || c.s.Type == Donut
}

// f is a number of the SVG: two decimals at most, no trailing zeros.
func f(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	if s == "-0" {
		return "0"
	}
	return s
}

// esc is s as text of the SVG: escaped, and its {{ and }} broken (a zero
// width space between the braces) — a page that compiles its HTML, Vue's,
// never reads a title or a category as its own.
func esc(s string) string {
	if strings.Contains(s, "{{") || strings.Contains(s, "}}") {
		// every brace followed by its like: a zero width space between them
		var b strings.Builder
		rs := []rune(s)
		for i, r := range rs {
			b.WriteRune(r)
			if (r == '{' || r == '}') && i+1 < len(rs) && rs[i+1] == r {
				b.WriteRune('\u200b')
			}
		}
		s = b.String()
	}
	return stdhtml.EscapeString(s)
}

// The looks of the parts, as attributes — no <style> (a page that compiles
// its HTML, Vue's, takes it out) —: the texts and lines in currentColor.
var textStyles = map[string]string{
	"dc-txt":  `fill="currentColor"`,
	"dc-mute": `fill="currentColor" fill-opacity=".7"`,
	"dc-ttl":  `fill="currentColor" font-size="14" font-weight="600"`,
	"dc-lbl":  `fill="currentColor" font-size="10"`,
	// on a slice
	"dc-white": `fill="#fff" font-size="10"`,
}

const (
	gridAttrs = `stroke="currentColor" stroke-opacity=".15"`
	axisAttrs = `stroke="currentColor" stroke-opacity=".5"`
)

// text writes a text at x, y (anchor: start, middle, end).
func (c *canvas) text(x, y float64, anchor, cls, s string, extra ...string) {
	c.out.WriteString(`<text x="` + f(x) + `" y="` + f(y) + `" text-anchor="` + anchor + `" ` + textStyles[cls])
	for _, e := range extra {
		c.out.WriteString(" " + e)
	}
	c.out.WriteString(">" + esc(s) + "</text>")
}

// svg is the whole SVG: its frame, its title and description, its parts,
// its legend.
func (c *canvas) svg() string {
	var b strings.Builder
	title := c.s.Title
	if title == "" {
		title = c.s.Alt
	}
	// the ids of its title and description: of its content (two charts of
	// a page never the same; the same chart, the same SVG)
	body := c.out.String()
	h := fnv.New32a()
	h.Write([]byte(title + "\x00" + c.s.Alt + "\x00" + body))
	id := "dc" + strconv.FormatUint(uint64(h.Sum32()), 36)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + f(c.w) + ` ` + f(c.h) + `" width="` + f(c.w) + `" height="` + f(c.h) +
		`" role="img" aria-labelledby="` + id + `-t ` + id + `-d" class="datachart datachart-` + c.s.Type + `" font-family="inherit" font-size="12" v-pre="">`)
	b.WriteString(`<title id="` + id + `-t">` + esc(title) + `</title><desc id="` + id + `-d">` + esc(c.s.Alt) + `</desc>`)
	if c.s.Title != "" {
		b.WriteString(`<text x="` + f(c.w/2) + `" y="20" text-anchor="middle" ` + textStyles["dc-ttl"] + `>` + esc(c.s.Title) + `</text>`)
	}
	b.WriteString(body)
	if c.showLegend() && len(c.legend) > 0 {
		b.WriteString(c.legendSVG())
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// legendSVG is the legend: a swatch and the name of each entry, in a row
// (cut where they do not fit).
func (c *canvas) legendSVG() string {
	var b strings.Builder
	y := c.h - 12
	if c.s.Axes.X != "" && c.s.Type != Pie && c.s.Type != Donut {
		y = c.h - 8
	}
	widths := make([]float64, len(c.legend))
	total := 0.0
	for i, n := range c.legend {
		widths[i] = 18 + textWidth(n, 11) + 14
		total += widths[i]
	}
	x := math.Max(8, (c.w-total)/2)
	b.WriteString(`<g class="dc-legend" font-size="11">`)
	for i, n := range c.legend {
		if x+widths[i] > c.w {
			break
		}
		b.WriteString(`<rect x="` + f(x) + `" y="` + f(y-9) + `" width="10" height="10" rx="2" fill="` + color(i) + `"/>`)
		b.WriteString(`<text x="` + f(x+14) + `" y="` + f(y) + `" ` + textStyles["dc-txt"] + `>` + esc(n) + `</text>`)
		x += widths[i]
	}
	b.WriteString(`</g>`)
	return b.String()
}

// textWidth is about how wide s is at size px (no fonts measured: the same
// everywhere, deterministic).
func textWidth(s string, size float64) float64 {
	return float64(len([]rune(s))) * size * 0.55
}

// clip is s cut to about width px.
func clip(s string, width, size float64) string {
	rs := []rune(s)
	max := int(width / (size * 0.55))
	if max < 1 {
		return ""
	}
	if len(rs) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return string(rs[:max-1]) + "…"
}

// axisTitles writes the titles of the axes.
func (c *canvas) axisTitles(xTitle, yTitle string) {
	if xTitle != "" {
		y := c.b + 34
		c.text((c.l+c.r)/2, y, "middle", "dc-mute", xTitle)
	}
	if yTitle != "" {
		x, y := 14.0, (c.t+c.b)/2
		c.text(x, y, "middle", "dc-mute", yTitle, `transform="rotate(-90 `+f(x)+` `+f(y)+`)"`)
	}
}

// valueRange is the range of the values the series draw: stacked, their
// sums; to 100%, 0…100.
func (c *canvas) valueRange() (lo, hi float64) {
	if c.s.Stack == StackPercent {
		return 0, 100
	}
	for i := range c.p.Categories {
		if c.s.Stack == StackStack {
			pos, neg := 0.0, 0.0
			for _, sr := range c.p.Series {
				if v := sr.Values[i]; v >= 0 {
					pos += v
				} else {
					neg += v
				}
			}
			hi, lo = math.Max(hi, pos), math.Min(lo, neg)
			continue
		}
		for _, sr := range c.p.Series {
			hi, lo = math.Max(hi, sr.Values[i]), math.Min(lo, sr.Values[i])
		}
	}
	return lo, hi
}

// stacked are the values of the series drawn stacked: each series' base
// and top by category (to 100%: shares).
func (c *canvas) stacked() (base, top [][]float64) {
	n := len(c.p.Categories)
	base = make([][]float64, len(c.p.Series))
	top = make([][]float64, len(c.p.Series))
	for k := range c.p.Series {
		base[k], top[k] = make([]float64, n), make([]float64, n)
	}
	for i := 0; i < n; i++ {
		sum := 0.0
		for _, sr := range c.p.Series {
			sum += math.Abs(sr.Values[i])
		}
		pos, neg := 0.0, 0.0
		for k, sr := range c.p.Series {
			v := sr.Values[i]
			if c.s.Stack == StackPercent {
				if sum == 0 {
					v = 0
				} else {
					v = math.Abs(v) / sum * 100
				}
			}
			if v >= 0 {
				base[k][i], top[k][i] = pos, pos+v
				pos += v
			} else {
				base[k][i], top[k][i] = neg, neg+v
				neg += v
			}
		}
	}
	return
}

func (c *canvas) seriesNames() {
	for _, sr := range c.p.Series {
		c.legend = append(c.legend, sr.Name)
	}
}

// valueText is a value as a label says it (to 100%: its share).
func (c *canvas) valueText(v float64) string {
	if c.s.Stack == StackPercent {
		return c.nf.format(v, 0) + "%"
	}
	return c.nf.format(v, decimalsOf(v))
}

// barsV draws vertical bars: the categories across, grouped or stacked.
func (c *canvas) barsV() {
	c.seriesNames()
	lo, hi := c.valueRange()
	sc := niceScale(lo, hi, 5)
	y := func(v float64) float64 { return c.b - (v-sc.lo)/(sc.hi-sc.lo)*(c.b-c.t) }
	c.gridY(sc, y)
	n := len(c.p.Categories)
	if n == 0 {
		return
	}
	band := (c.r - c.l) / float64(n)
	c.categoriesX(func(i int) float64 { return c.l + band*(float64(i)+.5) }, band)
	stack := c.s.Stack != StackNone
	base, top := c.stacked()
	ns := len(c.p.Series)
	inner := band * .8
	bw := inner
	if !stack {
		bw = inner / float64(ns)
	}
	for k, sr := range c.p.Series {
		c.out.WriteString(`<g fill="` + color(k) + `">`)
		for i := range c.p.Categories {
			x := c.l + band*float64(i) + band*.1
			v0, v1 := 0.0, sr.Values[i]
			if stack {
				v0, v1 = base[k][i], top[k][i]
			} else {
				x += bw * float64(k)
			}
			ya, yb := y(math.Max(v0, v1)), y(math.Min(v0, v1))
			c.out.WriteString(`<rect x="` + f(x) + `" y="` + f(ya) + `" width="` + f(math.Max(bw-1, 1)) + `" height="` + f(math.Max(yb-ya, 0)) + `"/>`)
			if c.s.Labels && yb-ya >= 12 {
				shown := sr.Values[i]
				if c.s.Stack == StackPercent {
					shown = v1 - v0
				}
				ly := ya - 3
				if stack {
					ly = (ya+yb)/2 + 4
				}
				c.text(x+bw/2, ly, "middle", "dc-lbl", c.valueText(shown))
			}
		}
		c.out.WriteString(`</g>`)
	}
	c.out.WriteString(`<line x1="` + f(c.l) + `" y1="` + f(y(0)) + `" x2="` + f(c.r) + `" y2="` + f(y(0)) + `" ` + axisAttrs + `/>`)
	c.axisTitles(c.s.Axes.X, c.s.Axes.Y)
}

// barsH draws lying bars: the categories down the side.
func (c *canvas) barsH() {
	c.seriesNames()
	// room for the names of the categories
	longest := 0.0
	for _, cat := range c.p.Categories {
		longest = math.Max(longest, textWidth(cat, 11))
	}
	c.l = math.Min(c.w*.35, math.Max(c.l, longest+12))
	lo, hi := c.valueRange()
	sc := niceScale(lo, hi, 5)
	x := func(v float64) float64 { return c.l + (v-sc.lo)/(sc.hi-sc.lo)*(c.r-c.l) }
	for _, tv := range sc.ticks {
		xv := x(tv)
		c.out.WriteString(`<line x1="` + f(xv) + `" y1="` + f(c.t) + `" x2="` + f(xv) + `" y2="` + f(c.b) + `" ` + gridAttrs + `/>`)
		label := c.nf.format(tv, sc.decimals)
		if c.s.Stack == StackPercent {
			label += "%"
		}
		c.text(xv, c.b+14, "middle", "dc-mute", label)
	}
	n := len(c.p.Categories)
	if n == 0 {
		return
	}
	band := (c.b - c.t) / float64(n)
	for i, cat := range c.p.Categories {
		c.text(c.l-6, c.t+band*(float64(i)+.5)+4, "end", "dc-mute", clip(cat, c.l-10, 11), `font-size="11"`)
	}
	stack := c.s.Stack != StackNone
	base, top := c.stacked()
	ns := len(c.p.Series)
	inner := band * .8
	bh := inner
	if !stack {
		bh = inner / float64(ns)
	}
	for k, sr := range c.p.Series {
		c.out.WriteString(`<g fill="` + color(k) + `">`)
		for i := range c.p.Categories {
			yy := c.t + band*float64(i) + band*.1
			v0, v1 := 0.0, sr.Values[i]
			if stack {
				v0, v1 = base[k][i], top[k][i]
			} else {
				yy += bh * float64(k)
			}
			xa, xb := x(math.Min(v0, v1)), x(math.Max(v0, v1))
			c.out.WriteString(`<rect x="` + f(xa) + `" y="` + f(yy) + `" width="` + f(math.Max(xb-xa, 0)) + `" height="` + f(math.Max(bh-1, 1)) + `"/>`)
			if c.s.Labels && bh >= 10 {
				shown := sr.Values[i]
				if c.s.Stack == StackPercent {
					shown = v1 - v0
				}
				lbl := c.valueText(shown)
				if stack {
					if xb-xa >= textWidth(lbl, 10)+4 {
						c.text((xa+xb)/2, yy+bh/2+3, "middle", "dc-lbl", lbl)
					}
				} else {
					c.text(xb+3, yy+bh/2+3, "start", "dc-lbl", lbl)
				}
			}
		}
		c.out.WriteString(`</g>`)
	}
	c.out.WriteString(`<line x1="` + f(x(0)) + `" y1="` + f(c.t) + `" x2="` + f(x(0)) + `" y2="` + f(c.b) + `" ` + axisAttrs + `/>`)
	c.axisTitles(c.s.Axes.Y, c.s.Axes.X)
}

// gridY draws the lines and the numbers of the vertical scale.
func (c *canvas) gridY(sc scale, y func(float64) float64) {
	for _, tv := range sc.ticks {
		yv := y(tv)
		c.out.WriteString(`<line x1="` + f(c.l) + `" y1="` + f(yv) + `" x2="` + f(c.r) + `" y2="` + f(yv) + `" ` + gridAttrs + `/>`)
		label := c.nf.format(tv, sc.decimals)
		if c.s.Stack == StackPercent {
			label += "%"
		}
		c.text(c.l-6, yv+4, "end", "dc-mute", label)
	}
}

// categoriesX writes the names of the categories under the plot — the ones
// that fit (every k-th), each cut to its band.
func (c *canvas) categoriesX(at func(i int) float64, band float64) {
	n := len(c.p.Categories)
	if n == 0 || band <= 0 || math.IsNaN(band) {
		return
	}
	step := 1
	longest := 0.0
	for _, cat := range c.p.Categories {
		longest = math.Max(longest, textWidth(cat, 11))
	}
	room := math.Min(longest, 90) + 6
	if band < room {
		step = min(max(int(math.Ceil(room/band)), 1), n)
	}
	for i := 0; i < n; i += step {
		c.text(at(i), c.b+16, "middle", "dc-mute", clip(c.p.Categories[i], band*float64(step)-4, 11), `font-size="11"`)
	}
}

// lines draws the series as lines (area: filled to the base, stacked or
// not), the categories across.
func (c *canvas) lines(area bool) {
	c.seriesNames()
	stack := area && c.s.Stack != StackNone
	lo, hi := c.valueRange()
	if !stack && c.s.Stack != StackNone {
		lo, hi = c.plainRange()
	}
	sc := niceScale(lo, hi, 5)
	y := func(v float64) float64 { return c.b - (v-sc.lo)/(sc.hi-sc.lo)*(c.b-c.t) }
	c.gridY(sc, y)
	n := len(c.p.Categories)
	if n == 0 {
		return
	}
	step := 0.0
	if n > 1 {
		step = (c.r - c.l) / float64(n-1)
	}
	xAt := func(i int) float64 {
		if n == 1 {
			return (c.l + c.r) / 2
		}
		return c.l + step*float64(i)
	}
	band := c.r - c.l
	if n > 1 {
		band = step
	}
	c.categoriesX(xAt, band)
	base, top := c.stacked()
	// the stacked areas from the last (atop) to the first: the first in front
	order := make([]int, len(c.p.Series))
	for k := range order {
		order[k] = k
	}
	for _, k := range order {
		sr := c.p.Series[k]
		pts := make([][2]float64, n)
		bases := make([][2]float64, n)
		for i := 0; i < n; i++ {
			v, b0 := sr.Values[i], 0.0
			if stack {
				v, b0 = top[k][i], base[k][i]
			}
			pts[i] = [2]float64{xAt(i), y(v)}
			bases[i] = [2]float64{xAt(i), y(b0)}
		}
		line := pathOf(pts, c.s.Smooth)
		if area {
			// down its base, back
			rev := make([][2]float64, n)
			for i := range bases {
				rev[i] = bases[n-1-i]
			}
			d := line + " L" + f(rev[0][0]) + " " + f(rev[0][1]) + strings.TrimPrefix(pathOf(rev, c.s.Smooth), "M"+f(rev[0][0])+" "+f(rev[0][1])) + " Z"
			c.out.WriteString(`<path d="` + d + `" fill="` + color(k) + `" fill-opacity="` + map[bool]string{true: ".75", false: ".25"}[stack] + `" stroke="none"/>`)
		}
		c.out.WriteString(`<path d="` + line + `" fill="none" stroke="` + color(k) + `" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`)
		if c.s.Markers || n == 1 {
			c.out.WriteString(`<g fill="` + color(k) + `">`)
			for _, pt := range pts {
				c.out.WriteString(`<circle cx="` + f(pt[0]) + `" cy="` + f(pt[1]) + `" r="3.5"/>`)
			}
			c.out.WriteString(`</g>`)
		}
		if c.s.Labels {
			for i, pt := range pts {
				shown := sr.Values[i]
				if c.s.Stack == StackPercent && stack {
					shown = top[k][i] - base[k][i]
				}
				c.text(pt[0], pt[1]-7, "middle", "dc-lbl", c.valueText(shown))
			}
		}
	}
	if sc.lo <= 0 && sc.hi >= 0 {
		c.out.WriteString(`<line x1="` + f(c.l) + `" y1="` + f(y(0)) + `" x2="` + f(c.r) + `" y2="` + f(y(0)) + `" ` + axisAttrs + `/>`)
	}
	c.axisTitles(c.s.Axes.X, c.s.Axes.Y)
}

// plainRange is the range of the values, not stacked.
func (c *canvas) plainRange() (lo, hi float64) {
	for _, sr := range c.p.Series {
		for _, v := range sr.Values {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	return
}

// pathOf is the path through pts: straight, or smooth (Catmull-Rom made
// Bézier).
func pathOf(pts [][2]float64, smooth bool) string {
	if len(pts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("M" + f(pts[0][0]) + " " + f(pts[0][1]))
	for i := 1; i < len(pts); i++ {
		if !smooth || len(pts) < 3 {
			b.WriteString(" L" + f(pts[i][0]) + " " + f(pts[i][1]))
			continue
		}
		p0 := pts[max(i-2, 0)]
		p1, p2 := pts[i-1], pts[i]
		p3 := pts[min(i+1, len(pts)-1)]
		c1 := [2]float64{p1[0] + (p2[0]-p0[0])/6, p1[1] + (p2[1]-p0[1])/6}
		c2 := [2]float64{p2[0] - (p3[0]-p1[0])/6, p2[1] - (p3[1]-p1[1])/6}
		b.WriteString(" C" + f(c1[0]) + " " + f(c1[1]) + " " + f(c2[0]) + " " + f(c2[1]) + " " + f(p2[0]) + " " + f(p2[1]))
	}
	return b.String()
}

// pie draws the first series as slices (donut: a hole, its total in the
// middle); the categories the legend.
func (c *canvas) pie(donut bool) {
	if len(c.p.Series) == 0 {
		return
	}
	vals := c.p.Series[0].Values
	total := 0.0
	for _, v := range vals {
		total += math.Max(v, 0)
	}
	c.legend = append(c.legend, c.p.Categories...)
	cx, cy := (c.l+c.r)/2, (c.t+c.b)/2
	rad := math.Min(c.r-c.l, c.b-c.t)/2 - 4
	if rad <= 0 {
		return
	}
	inner := 0.0
	if donut {
		inner = rad * .58
	}
	angle := -math.Pi / 2
	for i, v := range vals {
		if v <= 0 || total == 0 {
			continue
		}
		share := v / total
		a1 := angle + share*2*math.Pi
		if share >= .9999 {
			// whole: two halves (an arc cannot close on itself)
			c.out.WriteString(`<circle cx="` + f(cx) + `" cy="` + f(cy) + `" r="` + f(rad) + `" fill="` + color(i) + `"/>`)
		} else {
			c.out.WriteString(`<path d="` + slice(cx, cy, rad, inner, angle, a1) + `" fill="` + color(i) + `" stroke="#fff" stroke-width="1"/>`)
		}
		if c.s.Labels && share >= .04 {
			mid := (angle + a1) / 2
			lr := rad * .7
			if donut {
				lr = (rad + inner) / 2
			}
			c.text(cx+lr*math.Cos(mid), cy+lr*math.Sin(mid)+4, "middle", "dc-white", c.nf.format(share*100, 0)+"%")
		}
		angle = a1
	}
	if donut {
		if inner > 0 {
			c.out.WriteString(`<circle cx="` + f(cx) + `" cy="` + f(cy) + `" r="` + f(inner) + `" fill="none"/>`)
		}
		c.text(cx, cy+6, "middle", "dc-ttl", c.nf.format(total, decimalsOf(total)))
	}
}

// slice is the path of a slice from a0 to a1 (radians) of radius r, a hole
// of radius inner.
func slice(cx, cy, r, inner, a0, a1 float64) string {
	large := "0"
	if a1-a0 > math.Pi {
		large = "1"
	}
	x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
	x1, y1 := cx+r*math.Cos(a1), cy+r*math.Sin(a1)
	if inner <= 0 {
		return "M" + f(cx) + " " + f(cy) + " L" + f(x0) + " " + f(y0) + " A" + f(r) + " " + f(r) + " 0 " + large + " 1 " + f(x1) + " " + f(y1) + " Z"
	}
	ix0, iy0 := cx+inner*math.Cos(a0), cy+inner*math.Sin(a0)
	ix1, iy1 := cx+inner*math.Cos(a1), cy+inner*math.Sin(a1)
	return "M" + f(x0) + " " + f(y0) + " A" + f(r) + " " + f(r) + " 0 " + large + " 1 " + f(x1) + " " + f(y1) +
		" L" + f(ix1) + " " + f(iy1) + " A" + f(inner) + " " + f(inner) + " 0 " + large + " 0 " + f(ix0) + " " + f(iy0) + " Z"
}

// scatter draws the points: x and y numbers, sized by a column (bubbles).
func (c *canvas) scatter() {
	c.seriesNames()
	xlo, xhi, ylo, yhi := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	smax := 0.0
	for _, pts := range c.p.Points {
		for _, pt := range pts {
			xlo, xhi = math.Min(xlo, pt.X), math.Max(xhi, pt.X)
			ylo, yhi = math.Min(ylo, pt.Y), math.Max(yhi, pt.Y)
			smax = math.Max(smax, pt.Size)
		}
	}
	if math.IsInf(xlo, 0) {
		xlo, xhi, ylo, yhi = 0, 1, 0, 1
	}
	sx, sy := niceScale(xlo, xhi, 6), niceScale(ylo, yhi, 5)
	bubbles := c.s.Size != ""
	// the points inside the box (a bubble's radius, at most 20)
	pad := 6.0
	if bubbles {
		pad = 20
	}
	l, r, t, b := c.l, c.r, c.t, c.b
	c.l, c.r, c.t, c.b = l+pad, r-pad, t+pad, b-pad
	x := func(v float64) float64 { return c.l + (v-sx.lo)/(sx.hi-sx.lo)*(c.r-c.l) }
	y := func(v float64) float64 { return c.b - (v-sy.lo)/(sy.hi-sy.lo)*(c.b-c.t) }
	for _, tv := range sy.ticks {
		yv := y(tv)
		c.out.WriteString(`<line x1="` + f(l) + `" y1="` + f(yv) + `" x2="` + f(r) + `" y2="` + f(yv) + `" ` + gridAttrs + `/>`)
		c.text(l-6, yv+4, "end", "dc-mute", c.nf.format(tv, sy.decimals))
	}
	for _, tv := range sx.ticks {
		xv := x(tv)
		c.out.WriteString(`<line x1="` + f(xv) + `" y1="` + f(t) + `" x2="` + f(xv) + `" y2="` + f(b) + `" ` + gridAttrs + `/>`)
		c.text(xv, b+16, "middle", "dc-mute", c.nf.format(tv, sx.decimals))
	}
	for k, pts := range c.p.Points {
		c.out.WriteString(`<g fill="` + color(k) + `" fill-opacity="` + map[bool]string{true: ".6", false: ".85"}[bubbles] + `">`)
		for _, pt := range pts {
			r := 4.0
			if bubbles {
				if pt.Size <= 0 || smax == 0 {
					continue
				}
				// the area by the size
				r = 3 + 17*math.Sqrt(pt.Size/smax)
			}
			c.out.WriteString(`<circle cx="` + f(x(pt.X)) + `" cy="` + f(y(pt.Y)) + `" r="` + f(r) + `"/>`)
		}
		c.out.WriteString(`</g>`)
	}
	c.l, c.r, c.t, c.b = l, r, t, b
	c.axisTitles(c.s.Axes.X, c.s.Axes.Y)
}
