package markup

import (
	stdhtml "html"
	"regexp"
	"strconv"
	"strings"
)

// The data of a text (go-rvq/rvq#38): a Sheet or a chart of the host — a
// model, not written in the text — referred to on a line of its own: in
// Markdown `[[data:sheet:pub:populacao]]` (options after:
// `[[data:chart:global:inflacao caption="Inflação anual" size=m]]`), made
// HTML a block marked (its class DataRefClass, its kind, its reference, its
// options) that the host draws in its place where it has the request
// (ExpandDataRefs: who reads it, their access) — or the script of the page
// asks it drawn —; in the editors, a card. The rvq knows nothing of where
// the models come from: the host's provider (admin/presets DataProvider).

// DataRefClass is the class of the block of a reference to data.
const DataRefClass = "mdkit-data-ref"

// The kinds of data referred to.
const (
	DataSheet = "sheet"
	DataChart = "chart"
)

// DataRef is a reference to a Sheet or a chart: its kind, its scope (the
// host's: global, pub…) and name, and the options of how it is shown — its
// caption over the model's title, the columns shown (none: all), the rows
// at most (0: all), the size (s, m, l; "": the model's).
type DataRef struct {
	Kind    string
	Scope   string
	Name    string
	Caption string
	Columns []string
	MaxRows int
	Size    string
}

// Ref is the reference of r without its options: "<scope>:<name>".
func (r DataRef) Ref() string { return r.Scope + ":" + r.Name }

var (
	// dataLineRe is a line of a reference in Markdown: its kind, scope and
	// name, its options
	dataLineRe = regexp.MustCompile(`^[ ]{0,3}\[\[data:(sheet|chart):([a-z][a-z0-9_-]{0,39}):([a-z][a-z0-9_-]{0,99})((?:\s+[a-z-]+(?:=(?:"[^"\n]*"|[^\s"\]]+))?)*)\s*\]\][ \t]*$`)
	// dataOptRe is an option of a line: name=value, name="value"
	dataOptRe = regexp.MustCompile(`([a-z-]+)(?:=(?:"([^"\n]*)"|([^\s"\]]+)))?`)
	// dataRefRe is the reference of a block: <scope>:<name>
	dataRefRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}:[a-z][a-z0-9_-]{0,99}$`)
	// dataColsRe are the columns of a block: names of a Sheet's columns (its
	// headers' or internal names: letters of any language, digits, _)
	dataColsRe = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_]*(,[\p{L}_][\p{L}\p{N}_]*)*$`)
	dataSizeRe = regexp.MustCompile(`^(s|m|l)$`)
	// dataBlockRe is a block of a reference in HTML (as markup makes it,
	// or the rich text editor's), its attributes
	dataBlockRe = regexp.MustCompile(`(?is)<div\b([^>]*\bclass="` + DataRefClass + `"[^>]*)>(.*?)</div>`)
	dataAttrRe  = regexp.MustCompile(`(?i)\b(data-[a-z-]+)="([^"]*)"`)
)

// ParseDataRef is the reference of a line of Markdown (`[[data:…]]`); ok
// false, the line is not one.
func ParseDataRef(line string) (r DataRef, ok bool) {
	m := dataLineRe.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
	if m == nil {
		return r, false
	}
	r = DataRef{Kind: m[1], Scope: m[2], Name: m[3]}
	for _, o := range dataOptRe.FindAllStringSubmatch(m[4], -1) {
		v := o[2]
		if v == "" {
			v = o[3]
		}
		r.setOption(o[1], v)
	}
	return r, true
}

// setOption sets the option k of r to v (one not known, or not valid,
// left out).
func (r *DataRef) setOption(k, v string) {
	switch k {
	case "caption":
		r.Caption = strings.TrimSpace(v)
		if len(r.Caption) > 300 {
			r.Caption = r.Caption[:300]
		}
	case "columns":
		if len(v) <= 2000 && dataColsRe.MatchString(v) {
			r.Columns = strings.Split(v, ",")
		}
	case "max-rows":
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100000 {
			r.MaxRows = n
		}
	case "size":
		if dataSizeRe.MatchString(v) {
			r.Size = v
		}
	}
}

// Line is the line of Markdown of r.
func (r DataRef) Line() string {
	var b strings.Builder
	b.WriteString("[[data:" + r.Kind + ":" + r.Ref())
	if r.Caption != "" {
		b.WriteString(` caption="` + strings.ReplaceAll(r.Caption, `"`, "'") + `"`)
	}
	if len(r.Columns) > 0 {
		b.WriteString(" columns=" + strings.Join(r.Columns, ","))
	}
	if r.MaxRows > 0 {
		b.WriteString(" max-rows=" + strconv.Itoa(r.MaxRows))
	}
	if r.Size != "" {
		b.WriteString(" size=" + r.Size)
	}
	return b.String() + "]]"
}

// HTML is the block of r: marked, its kind, reference and options; its text
// the reference (what a page that does not draw it shows).
func (r DataRef) HTML() string {
	e := stdhtml.EscapeString
	var b strings.Builder
	b.WriteString(`<div class="` + DataRefClass + `" data-kind="` + r.Kind + `" data-ref="` + e(r.Ref()) + `"`)
	if r.Caption != "" {
		b.WriteString(` data-caption="` + e(r.Caption) + `"`)
	}
	if len(r.Columns) > 0 {
		b.WriteString(` data-columns="` + strings.Join(r.Columns, ",") + `"`)
	}
	if r.MaxRows > 0 {
		b.WriteString(` data-max-rows="` + strconv.Itoa(r.MaxRows) + `"`)
	}
	if r.Size != "" {
		b.WriteString(` data-size="` + r.Size + `"`)
	}
	b.WriteString(">" + e(r.Kind+":"+r.Ref()) + "</div>")
	return b.String()
}

// dataRefOf is the reference of the attributes of a block (attrs: name to
// value, unescaped); ok false, they are not a valid one.
func dataRefOf(attrs map[string]string) (r DataRef, ok bool) {
	kind, ref := attrs["data-kind"], attrs["data-ref"]
	if (kind != DataSheet && kind != DataChart) || !dataRefRe.MatchString(ref) {
		return r, false
	}
	scope, name, _ := strings.Cut(ref, ":")
	r = DataRef{Kind: kind, Scope: scope, Name: name}
	r.setOption("caption", attrs["data-caption"])
	r.setOption("columns", attrs["data-columns"])
	r.setOption("max-rows", attrs["data-max-rows"])
	r.setOption("size", attrs["data-size"])
	return r, true
}

// DataRefs are the references of html (the blocks marked), in order.
func DataRefs(html string) []DataRef {
	var out []DataRef
	for _, m := range dataBlockRe.FindAllStringSubmatch(html, -1) {
		if r, ok := dataRefOf(blockAttrs(m[1])); ok {
			out = append(out, r)
		}
	}
	return out
}

// blockAttrs are the data- attributes of s (an opening tag's), unescaped.
func blockAttrs(s string) map[string]string {
	attrs := map[string]string{}
	for _, a := range dataAttrRe.FindAllStringSubmatch(s, -1) {
		attrs[strings.ToLower(a[1])] = stdhtml.UnescapeString(a[2])
	}
	return attrs
}

// DataDrawer draws a reference: the HTML of the Sheet or the chart, or of a
// notice (one the reader may not see, or not there) — the host's, already
// safe (a Sheet's cells escaped, a chart's SVG made by the renderer).
type DataDrawer func(r DataRef) string

// ExpandDataRefs is html (rendered: safe) with each block of a reference
// drawn by draw in its place; a block that is not a valid reference left as
// it is. The host calls it where it has the request (who reads it).
func ExpandDataRefs(html string, draw DataDrawer) string {
	if draw == nil || !strings.Contains(html, DataRefClass) {
		return html
	}
	return dataBlockRe.ReplaceAllStringFunc(html, func(block string) string {
		m := dataBlockRe.FindStringSubmatch(block)
		r, ok := dataRefOf(blockAttrs(m[1]))
		if !ok {
			return block
		}
		return draw(r)
	})
}

// dataRefs is the Markdown body with each line of a reference — out of
// code — its block, a block of its own.
func dataRefs(body string) string {
	if !strings.Contains(body, "[[data:") {
		return body
	}
	code := codeRanges(body)
	var b strings.Builder
	pos := 0
	for _, line := range strings.SplitAfter(body, "\n") {
		at := pos
		pos += len(line)
		r, ok := ParseDataRef(line)
		if !ok || inRanges(code, at) {
			b.WriteString(line)
			continue
		}
		b.WriteString("\n" + r.HTML() + "\n\n")
	}
	return b.String()
}
