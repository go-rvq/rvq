package dashboard

import (
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
)

// The charts are SVG in the theme's colors: a series' color is a CSS color
// (the Vuetify theme's, by its name: "primary", "success", "warning", "error",
// "info", "secondary"), so they follow the light and the dark theme.

// palette is the order of the series' colors.
var palette = []string{"primary", "info", "warning", "success", "secondary", "error"}

// cssColor is the CSS color of a theme color's name (or a CSS color as it is).
func cssColor(c string) string {
	switch c {
	case "primary", "secondary", "success", "warning", "error", "info", "on-surface", "surface":
		return "rgb(var(--v-theme-" + c + "))"
	}
	return c
}

func seriesColor(s Series, i int) string {
	if s.Color != "" {
		return cssColor(s.Color)
	}
	return cssColor(palette[i%len(palette)])
}

const (
	muted = "rgba(var(--v-theme-on-surface), 0.55)"
	grid  = "rgba(var(--v-theme-on-surface), 0.10)"
)

type svgBuf struct{ strings.Builder }

func (b *svgBuf) f(format string, args ...any) { fmt.Fprintf(&b.Builder, format, args...) }

func svgOpen(w, h int, label string) *svgBuf {
	b := &svgBuf{}
	b.f(`<svg viewBox="0 0 %d %d" width="100%%" preserveAspectRatio="none" role="img" aria-label="%s" style="display:block;overflow:visible">`, w, h, html.EscapeString(label))
	return b
}

func (b *svgBuf) text(x, y float64, s string, size int, anchor string) {
	b.f(`<text x="%.1f" y="%.1f" font-size="%d" text-anchor="%s" style="fill:%s">%s</text>`, x, y, size, anchor, muted, html.EscapeString(s))
}

func maxOf(series []Series, stacked bool) float64 {
	m := 0.0
	if stacked && len(series) > 0 {
		for i := range series[0].Values {
			t := 0.0
			for _, s := range series {
				if i < len(s.Values) && s.Values[i] > 0 {
					t += s.Values[i]
				}
			}
			m = math.Max(m, t)
		}
		return m
	}
	for _, s := range series {
		for _, v := range s.Values {
			m = math.Max(m, v)
		}
	}
	return m
}

// minOf is the lowest of series below zero (stacked: of those below it, one
// under the other), 0 none.
func minOf(series []Series, stacked bool) float64 {
	m := 0.0
	n := 0
	for _, s := range series {
		n = max(n, len(s.Values))
	}
	for i := range n {
		t := 0.0
		for _, s := range series {
			if i >= len(s.Values) || s.Values[i] >= 0 {
				continue
			}
			if !stacked {
				t = 0
			}
			t += s.Values[i]
			m = math.Min(m, t)
		}
	}
	return m
}

// totals are the sums of the series at each step.
func (c *Chart) totals() []float64 {
	n := len(c.Labels)
	for _, s := range c.Series {
		n = max(n, len(s.Values))
	}
	out := make([]float64, n)
	for _, s := range c.Series {
		for i, v := range s.Values {
			out[i] += v
		}
	}
	return out
}

// withTotal are the series, and the total when it is drawn: what the scale is
// of.
func (c *Chart) withTotal() []Series {
	if c.Total == "" {
		return c.Series
	}
	return append(slices.Clone(c.Series), Series{Name: c.Total, Color: "on-surface", Values: c.totals()})
}

// lineSVG draws series as lines (the first filled), labels under the axis.
func lineSVG(c *Chart) string {
	const w, h, pad = 600, 180, 18.0
	b := svgOpen(w, h+18+c.totalsHeight(), c.Title)
	for i := 1; i <= 3; i++ {
		y := h - float64(i)*h/4
		b.f(`<line x1="0" y1="%.1f" x2="%d" y2="%.1f" style="stroke:%s"/>`, y, w, y, grid)
	}
	b.f(`<line x1="0" y1="%d" x2="%d" y2="%d" style="stroke:%s"/>`, h, w, h, grid)
	series := c.withTotal()
	mx, mn := maxOf(series, false), minOf(series, false)
	if mx-mn == 0 {
		mx = 1
	}
	// where zero is, and the height of a unit
	unit := (h - pad) / (mx - mn)
	zero := h + mn*unit
	if mn < 0 {
		b.f(`<line x1="0" y1="%.1f" x2="%d" y2="%.1f" style="stroke:%s"/>`, zero, w, zero, muted)
	}
	for k, s := range series {
		n := len(s.Values)
		if n == 0 {
			continue
		}
		pts := make([]string, n)
		for i, v := range s.Values {
			x := 0.0
			if n > 1 {
				x = float64(i) * w / float64(n-1)
			}
			pts[i] = fmt.Sprintf("%.1f,%.1f", x, zero-v*unit)
		}
		col := seriesColor(s, k)
		if k == 0 && mn == 0 {
			b.f(`<polygon points="0,%d %s %d,%d" style="fill:%s;opacity:.15"/>`, h, strings.Join(pts, " "), w, h, col)
		}
		b.f(`<polyline points="%s" style="fill:none;stroke:%s;stroke-width:2;vector-effect:non-scaling-stroke"/>`, strings.Join(pts, " "), col)
	}
	if len(c.Labels) > 1 {
		c.stepLabels(b, w, h, func(i int) float64 { return float64(i) * w / float64(len(c.Labels)-1) })
	}
	b.f(`</svg>`)
	return b.String()
}

// axisLabels draws the labels under the axis at x(i), those that fit: one
// that would touch the one drawn before it is left out, and the first and the
// last are kept inside the chart (anchored at their start, their end).
func (b *svgBuf) axisLabels(labels []string, w, y float64, x func(int) float64) {
	// about 0.6 of the size a character
	b.labels(labels, w, y, 10, 0.6, 8, x)
}

// labels draws labels of size, each character em of it wide, gap between them.
func (b *svgBuf) labels(labels []string, w, y float64, size int, em, gap float64, x func(int) float64) {
	width := func(l string) float64 { return float64(len([]rune(l))) * float64(size) * em }
	right := -1e9
	for i, l := range labels {
		if l == "" {
			continue
		}
		lw, cx := width(l), x(i)
		left, anchor := cx-lw/2, "middle"
		switch {
		case left < 0:
			left, cx, anchor = 0, 0, "start"
		case cx+lw/2 > w:
			left, cx, anchor = w-lw, w, "end"
		}
		if left < right+gap {
			continue
		}
		b.text(cx, y, l, size, anchor)
		right = left + lw
	}
}

// totalsHeight is the height of the line of the totals of the steps.
func (c *Chart) totalsHeight() int {
	if c.Total == "" {
		return 0
	}
	return 12
}

// stepLabels draws the labels of the steps under the axis, at h, and the total
// of each.
func (c *Chart) stepLabels(b *svgBuf, w, h float64, x func(int) float64) {
	b.axisLabels(c.Labels, w, h+14, x)
	if c.Total == "" {
		return
	}
	texts := make([]string, len(c.Labels))
	for i, v := range c.totals() {
		if i < len(texts) && c.Labels[i] != "" {
			texts[i] = c.format(v)
		}
	}
	// (digits: narrower than the letters)
	b.labels(texts, w, h+26, 8, 0.5, 2, x)
}

// barsSVG draws series as bars, side by side or stacked ((c.Kind == ChartStacked)).
func barsSVG(c *Chart) string {
	const w, h, pad = 600, 180, 12.0
	b := svgOpen(w, h+18+c.totalsHeight(), c.Title)
	b.f(`<line x1="0" y1="%d" x2="%d" y2="%d" style="stroke:%s"/>`, h, w, h, grid)
	stacked := c.Kind == ChartStacked
	mx, mn := maxOf(c.Series, stacked), minOf(c.Series, stacked)
	if c.Total != "" {
		// (the sum is between them but for bars side by side)
		t := []Series{{Values: c.totals()}}
		mx, mn = math.Max(mx, maxOf(t, false)), math.Min(mn, minOf(t, false))
	}
	if mx-mn == 0 {
		mx = 1
	}
	// where zero is, and the height of a unit
	unit := (h - pad) / (mx - mn)
	zero := h + mn*unit
	if mn < 0 {
		b.f(`<line x1="0" y1="%.1f" x2="%d" y2="%.1f" style="stroke:%s"/>`, zero, w, zero, muted)
	}
	n := 0
	for _, s := range c.Series {
		n = max(n, len(s.Values))
	}
	if n == 0 {
		b.f(`</svg>`)
		return b.String()
	}
	slot := float64(w) / float64(n)
	bw := slot * 0.62
	for i := 0; i < n; i++ {
		x := float64(i)*slot + (slot-bw)/2
		up, down := zero, zero
		for k, s := range c.Series {
			if i >= len(s.Values) {
				continue
			}
			v := s.Values[i]
			bh := math.Abs(v) * unit
			if stacked {
				y := down
				if v >= 0 {
					up -= bh
					y = up
				} else {
					down += bh
				}
				b.f(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="1.5" style="fill:%s"><title>%s: %s</title></rect>`,
					x, y, bw, bh, seriesColor(s, k), html.EscapeString(s.Name), c.format(v))
			} else {
				sw := bw / float64(len(c.Series))
				y := zero
				if v >= 0 {
					y = zero - bh
				}
				b.f(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="1.5" style="fill:%s"><title>%s: %s</title></rect>`,
					x+float64(k)*sw, y, sw, bh, seriesColor(s, k), html.EscapeString(s.Name), c.format(v))
			}
		}
	}
	if c.Total != "" {
		var pts []string
		for i, v := range c.totals() {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", float64(i)*slot+slot/2, zero-v*unit))
		}
		b.f(`<polyline points="%s" data-chart-total="1" style="fill:none;stroke:%s;stroke-width:2;vector-effect:non-scaling-stroke"/>`,
			strings.Join(pts, " "), cssColor("on-surface"))
	}
	c.stepLabels(b, w, h, func(i int) float64 { return float64(i)*slot + slot/2 })
	b.f(`</svg>`)
	return b.String()
}

// sparkSVG is a small line of values (a Metric's).
func sparkSVG(values []float64) string {
	const w, h = 100, 28.0
	n := len(values)
	if n < 2 {
		return ""
	}
	mn, mx := values[0], values[0]
	for _, v := range values {
		mn, mx = math.Min(mn, v), math.Max(mx, v)
	}
	span := mx - mn
	if span == 0 {
		span = 1
	}
	pts := make([]string, n)
	for i, v := range values {
		pts[i] = fmt.Sprintf("%.1f,%.1f", float64(i)*w/float64(n-1), h-2-(v-mn)/span*(h-4))
	}
	return fmt.Sprintf(`<svg viewBox="0 0 %d %.0f" width="100" height="28" aria-hidden="true"><polyline points="%s" style="fill:none;stroke:%s;stroke-width:2"/></svg>`,
		w, h, strings.Join(pts, " "), cssColor("primary"))
}

// donutSVG is a ring of the parts of one series.
func donutSVG(c *Chart) string {
	const r = 40.0
	b := &svgBuf{}
	b.f(`<svg viewBox="0 0 100 100" width="120" height="120" role="img" aria-label="%s">`, html.EscapeString(c.Title))
	if len(c.Series) == 0 {
		b.f(`</svg>`)
		return b.String()
	}
	s := c.Series[0]
	total := Total(s.Values)
	if total == 0 {
		b.f(`<circle cx="50" cy="50" r="%.0f" style="fill:none;stroke:%s;stroke-width:16"/></svg>`, r, grid)
		return b.String()
	}
	a := -math.Pi / 2
	for i, v := range s.Values {
		if v <= 0 {
			continue
		}
		e := a + 2*math.Pi*v/total
		if v == total {
			e -= 0.0001
		}
		large := 0
		if e-a > math.Pi {
			large = 1
		}
		col := cssColor(palette[i%len(palette)])
		if i < len(c.Colors) && c.Colors[i] != "" {
			col = cssColor(c.Colors[i])
		}
		b.f(`<path d="M%.2f,%.2f A%.0f,%.0f 0 %d 1 %.2f,%.2f" style="fill:none;stroke:%s;stroke-width:16"><title>%s: %s</title></path>`,
			50+r*math.Cos(a), 50+r*math.Sin(a), r, r, large, 50+r*math.Cos(e), 50+r*math.Sin(e), col,
			html.EscapeString(labelAt(c.Labels, i)), formatNumber(v))
		a = e
	}
	b.f(`</svg>`)
	return b.String()
}

func labelAt(labels []string, i int) string {
	if i < len(labels) {
		return labels[i]
	}
	return ""
}

// formatNumber is n with thousands grouped, no decimals for integers.
func formatNumber(n float64) string {
	if n != math.Trunc(n) {
		return fmt.Sprintf("%.1f", n)
	}
	s := fmt.Sprintf("%d", int64(math.Abs(n)))
	var out []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, s[i])
	}
	if n < 0 {
		return "-" + string(out)
	}
	return string(out)
}

// FormatBytes is n bytes as "1,4 GB".
func FormatBytes(n float64) string {
	units := []string{"B", "kB", "MB", "GB", "TB"}
	i := 0
	for n >= 1000 && i < len(units)-1 {
		n /= 1000
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f %s", n, units[i])
	}
	return strings.Replace(fmt.Sprintf("%.1f %s", n, units[i]), ".", ",", 1)
}
