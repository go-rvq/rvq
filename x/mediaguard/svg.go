package mediaguard

import (
	"bytes"
	"encoding/xml"
	"io"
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
// anchor, a binding, an expression.
var cssOut = regexp.MustCompile(`(?i)@import|url\s*\(\s*['"]?\s*[^#'"\s)]|expression\s*\(|-moz-binding|behavior\s*:|javascript:`)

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
		skip     = -1
		root     = true
		width    int
		height   int
		inStyle  bool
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
			if code, bad := svgRefused[name]; bad {
				once(code, name)
			}
			if root {
				root = false
				if name != "svg" {
					once(ProblemSVGInvalid, name)
					return nil, 0, 0, problems
				}
				width, height = svgSize(t.Attr)
				if l.MaxPixels > 0 && int64(width)*int64(height) > l.MaxPixels {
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
			inStyle = name == "style"
			writeStart(&out, t, depth == 1)
		case xml.EndElement:
			if skip < 0 {
				out.WriteString("</" + t.Name.Local + ">")
			}
			if skip == depth {
				skip = -1
			}
			inStyle = false
			depth--
		case xml.CharData:
			if inStyle && cssOut.Match(t) {
				once(ProblemSVGExternal, "style")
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
		if cssOut.MatchString(v) {
			return ProblemSVGExternal
		}
	default:
		// a url() of a paint, a filter, a mask…: of an anchor only
		if strings.Contains(strings.ToLower(v), "url(") && cssOut.MatchString(v) {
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
// height, else its viewBox's.
func svgSize(attrs []xml.Attr) (int, int) {
	var w, h float64
	var vb string
	for _, a := range attrs {
		switch a.Name.Local {
		case "width":
			w = length(a.Value)
		case "height":
			h = length(a.Value)
		case "viewBox":
			vb = a.Value
		}
	}
	if f := strings.Fields(strings.ReplaceAll(vb, ",", " ")); len(f) == 4 {
		vw, _ := strconv.ParseFloat(f[2], 64)
		vh, _ := strconv.ParseFloat(f[3], 64)
		if w <= 0 {
			w = vw
		}
		if h <= 0 {
			h = vh
		}
	}
	return int(w + .5), int(h + .5)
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
	n, err := strconv.ParseFloat(s[:i], 64)
	u, ok := units[strings.ToLower(strings.TrimSpace(s[i:]))]
	if err != nil || !ok || n < 0 {
		return 0
	}
	return n * u
}
