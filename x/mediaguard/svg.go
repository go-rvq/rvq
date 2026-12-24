package mediaguard

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	svgNS   = "http://www.w3.org/2000/svg"
	xlinkNS = "http://www.w3.org/1999/xlink"
	xmlNS   = "http://www.w3.org/XML/1998/namespace"
)

// svgElements are the elements of an SVG kept: its shapes, its text, its
// paints, its structure, its filters — nothing that runs, nothing of HTML.
var svgElements = set("svg", "g", "defs", "symbol", "use", "title", "desc", "switch",
	"path", "rect", "circle", "ellipse", "line", "polyline", "polygon",
	"text", "tspan", "textPath",
	"linearGradient", "radialGradient", "stop", "pattern", "clipPath", "mask", "marker", "image", "style", "a", "view",
	"filter", "feBlend", "feColorMatrix", "feComponentTransfer", "feComposite", "feConvolveMatrix",
	"feDiffuseLighting", "feDisplacementMap", "feDistantLight", "feDropShadow", "feFlood", "feFuncA", "feFuncB",
	"feFuncG", "feFuncR", "feGaussianBlur", "feImage", "feMerge", "feMergeNode", "feMorphology", "feOffset",
	"fePointLight", "feSpecularLighting", "feSpotLight", "feTile", "feTurbulence")

// svgRefused are the elements that refuse an SVG: what runs, what is HTML in
// it, what brings another document.
var svgRefused = map[string]string{
	"script": ProblemSVGScript, "handler": ProblemSVGScript, "listener": ProblemSVGEvent,
	"foreignObject": ProblemSVGForeign, "iframe": ProblemSVGForeign, "embed": ProblemSVGForeign,
	"object": ProblemSVGForeign, "audio": ProblemSVGForeign, "video": ProblemSVGForeign,
	"animate": ProblemSVGScript, "animateMotion": ProblemSVGScript, "animateTransform": ProblemSVGScript,
	"set": ProblemSVGScript, "discard": ProblemSVGScript,
}

// cssOut is what of a style reaches out: an @import, a url() not of an
// anchor, an image-set(), an image(), a cross-fade(), an element(), a src(),
// a binding, an expression.
var cssOut = regexp.MustCompile(`(?i)@import|url\s*\(\s*['"]?\s*[^#'"\s)]|image-set\s*\(|\bimage\s*\(|cross-fade\s*\(|\belement\s*\(|\bsrc\s*\(|expression\s*\(|-moz-binding|behavior\s*:|javascript:`)

// cssComment is a comment of CSS (/* … */), out before a style is matched:
// `url/**/(` is a url( too.
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// cssReaches says the CSS s reaches out (cssOut, its comments out); an
// escape of CSS (`u\72l(`), never read as what it escapes, refused whole.
func cssReaches(s string) bool {
	s = cssComment.ReplaceAllString(s, "")
	return strings.Contains(s, `\`) || strings.Contains(s, "/*") || cssOut.MatchString(s)
}

// dataImage is a data: image allowed in an href (a raster's, never an
// SVG's nor HTML).
var dataImage = regexp.MustCompile(`(?i)^data:image/(png|jpeg|gif|webp);base64,[a-z0-9+/=\s]*$`)

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// checkSVG checks the SVG data (at, its path in an archive): its problems
// in r; accepted (at == ""), r.Clean its rewriting and r.Width, r.Height its
// size as drawn.
func checkSVG(r *Report, at string, data []byte, l Limits) {
	clean, w, h, problems := sanitizeSVG(data, l)
	for _, p := range problems {
		r.add(p.Code, at, p.Detail)
	}
	if at == "" && len(problems) == 0 {
		r.Clean, r.Width, r.Height = clean, w, h
	}
}

// SanitizeSVG is the SVG data rewritten — its elements and attributes allowed
// only, its size as drawn — or why it is refused.
func SanitizeSVG(data []byte, l Limits) (clean []byte, width, height int, problems []Problem) {
	return sanitizeSVG(data, l)
}

func sanitizeSVG(data []byte, l Limits) ([]byte, int, int, []Problem) {
	var problems []Problem
	fail := func(code, detail string) { problems = append(problems, Problem{Code: code, Detail: detail}) }
	// no DOCTYPE, no entity: never expanded (a bomb of entities)
	low := bytes.ToLower(data)
	if bytes.Contains(low, []byte("<!doctype")) || bytes.Contains(low, []byte("<!entity")) {
		fail(ProblemSVGDoctype, "")
		return nil, 0, 0, problems
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = true
	d.Entity = map[string]string{}
	var (
		out      bytes.Buffer
		depth    int
		elements int
		// skip is the depth of an element dropped (its subtree not kept)
		skip    = -1
		root    = true
		width   int
		height  int
		inStyle bool
		// style is the text of the <style> open, checked whole at its end
		// (never in pieces: a comment between them is not written)
		style    bytes.Buffer
		problem1 = map[string]bool{}
	)
	once := func(code, detail string) {
		if k := code + "\x00" + detail; !problem1[k] {
			problem1[k] = true
			fail(code, detail)
		}
	}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			once(ProblemSVGInvalid, err.Error())
			break
		}
		switch t := tok.(type) {
		case xml.Directive:
			once(ProblemSVGDoctype, "")
		case xml.StartElement:
			depth++
			elements++
			if depth > l.SVGMaxDepth {
				once(ProblemSVGDepth, strconv.Itoa(l.SVGMaxDepth))
				return nil, 0, 0, problems
			}
			if elements > l.SVGMaxElements {
				once(ProblemSVGElements, strconv.Itoa(l.SVGMaxElements))
				return nil, 0, 0, problems
			}
			name := t.Name.Local
			if inStyle {
				// an element inside a <style>: not CSS
				once(ProblemSVGInvalid, "style")
			}
			if code, bad := svgRefused[name]; bad {
				once(code, name)
			}
			if root {
				root = false
				if name != "svg" {
					once(ProblemSVGInvalid, name)
					return nil, 0, 0, problems
				}
				var fw, fh float64
				fw, fh, width, height = svgSize(t.Attr)
				// of floats (never an int overflowed); of no number (NaN,
				// Inf), refused
				if fw < 0 || fh < 0 || (l.MaxPixels > 0 && fw*fh > float64(l.MaxPixels)) {
					once(ProblemPixels, strconv.Itoa(width)+"×"+strconv.Itoa(height))
				}
			}
			for _, a := range t.Attr {
				if p := attrProblem(a); p != "" {
					once(p, a.Name.Local)
				}
			}
			if skip >= 0 || (t.Name.Space != "" && t.Name.Space != svgNS) || !svgElements[name] {
				if skip < 0 {
					skip = depth
				}
				continue
			}
			if name == "style" {
				inStyle = true
				style.Reset()
			}
			writeStart(&out, t, depth == 1)
		case xml.EndElement:
			if inStyle && t.Name.Local == "style" {
				inStyle = false
				if cssReaches(style.String()) {
					once(ProblemSVGExternal, "style")
				}
				if skip < 0 {
					_ = xml.EscapeText(&out, style.Bytes())
				}
			}
			if skip < 0 {
				out.WriteString("</" + t.Name.Local + ">")
			}
			if skip == depth {
				skip = -1
			}
			depth--
		case xml.CharData:
			if inStyle {
				style.Write(t)
				continue
			}
			if skip < 0 && depth > 0 {
				_ = xml.EscapeText(&out, t)
			}
		}
	}
	if root {
		once(ProblemSVGInvalid, "")
	}
	if len(problems) > 0 {
		return nil, 0, 0, problems
	}
	return out.Bytes(), width, height, nil
}

// attrProblem is the problem of the attribute a, "" none: an event, a
// reference out of the SVG, a style that reaches out.
func attrProblem(a xml.Attr) string {
	name := strings.ToLower(a.Name.Local)
	v := strings.TrimSpace(a.Value)
	switch {
	case strings.HasPrefix(name, "on"):
		return ProblemSVGEvent
	case name == "href" || name == "src":
		if v != "" && !strings.HasPrefix(v, "#") && !dataImage.MatchString(v) {
			return ProblemSVGExternal
		}
	case name == "style":
		if cssReaches(v) {
			return ProblemSVGExternal
		}
	default:
		// a url() of a paint, a filter, a mask…: of an anchor only
		if lv := strings.ToLower(v); (strings.Contains(lv, "url") || strings.Contains(lv, `\`)) && cssReaches(v) {
			return ProblemSVGExternal
		}
		if strings.Contains(strings.ToLower(v), "javascript:") {
			return ProblemSVGScript
		}
	}
	return ""
}

// writeStart writes the element t kept: its attributes of no namespace (and
// xlink:href, xml:space); the root with its namespaces.
func writeStart(out *bytes.Buffer, t xml.StartElement, root bool) {
	out.WriteString("<" + t.Name.Local)
	if root {
		out.WriteString(` xmlns="` + svgNS + `" xmlns:xlink="` + xlinkNS + `"`)
	}
	for _, a := range t.Attr {
		var name string
		switch a.Name.Space {
		case "":
			if a.Name.Local == "xmlns" {
				continue
			}
			name = a.Name.Local
		case xlinkNS:
			if a.Name.Local != "href" {
				continue
			}
			name = "xlink:href"
		case xmlNS:
			name = "xml:" + a.Name.Local
		default:
			continue
		}
		out.WriteString(" " + name + `="`)
		_ = xml.EscapeText(out, []byte(a.Value))
		out.WriteString(`"`)
	}
	out.WriteString(">")
}

// svgSize is the size the root of an SVG is drawn at (px): its width and
// height, else its viewBox's — as floats (-1: not a number, NaN or Inf) and
// as ints (clamped: never overflowed).
func svgSize(attrs []xml.Attr) (fw, fh float64, w, h int) {
	var vb string
	for _, a := range attrs {
		switch a.Name.Local {
		case "width":
			fw = length(a.Value)
		case "height":
			fh = length(a.Value)
		case "viewBox":
			vb = a.Value
		}
	}
	if f := strings.Fields(strings.ReplaceAll(vb, ",", " ")); len(f) == 4 {
		vw, _ := strconv.ParseFloat(f[2], 64)
		vh, _ := strconv.ParseFloat(f[3], 64)
		if fw == 0 {
			fw = finite(vw)
		}
		if fh == 0 {
			fh = finite(vh)
		}
	}
	return fw, fh, clampInt(fw), clampInt(fh)
}

// finite is n, -1 of a number that is not (NaN, Inf) or negative.
func finite(n float64) float64 {
	if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return -1
	}
	return n
}

// clampInt is the pixels n as an int: 0 of none, at most MaxInt32.
func clampInt(n float64) int {
	switch {
	case n <= 0:
		return 0
	case n >= math.MaxInt32:
		return math.MaxInt32
	}
	return int(n + .5)
}

// units are the pixels of a unit of length (CSS: 96 dpi).
var units = map[string]float64{"": 1, "px": 1, "pt": 96.0 / 72, "pc": 16, "mm": 96 / 25.4, "cm": 96 / 2.54, "in": 96, "em": 16, "ex": 8}

// length is the pixels of a length ("120", "3cm"); a percentage, 0.
func length(s string) float64 {
	s = strings.TrimSpace(s)
	i := len(s)
	for i > 0 && (s[i-1] < '0' || s[i-1] > '9') && s[i-1] != '.' {
		i--
	}
	if i == 0 {
		return 0
	}
	n, err := strconv.ParseFloat(s[:i], 64)
	u, ok := units[strings.ToLower(strings.TrimSpace(s[i:]))]
	if err != nil {
		// "NaN", "Inf", "1e999": not a length
		return -1
	}
	if !ok {
		return 0
	}
	return finite(n * u)
}
