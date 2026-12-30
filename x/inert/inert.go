// Package inert draws what people wrote — a text, the HTML of a rich text — in
// a page Vue compiles (the admin's), where it runs nothing: a "{{ … }}" in it
// is an expression to Vue, in the browser of whoever reads it. Sanitizing HTML
// does not take it out, nor is a v-pre around it enough: a "</div>" too many in
// it closes the v-pre.
package inert

import (
	"regexp"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Text is s as text.
func Text(s string) *h.HTMLTagBuilder { return h.Span(s).Attr("v-pre", true) }

// HTML is sanitized — HTML already without scripts nor Vue's directives, by a
// policy (Rich, markup.Render) — in a div.
func HTML(sanitized string) *h.HTMLTagBuilder {
	return h.Div(h.RawHTML(Vue(sanitized))).Attr("v-pre", true)
}

var delims = strings.NewReplacer("{{", "&#123;&#123;", "}}", "&#125;&#125;")

// Vue is html with the delimiters of Vue's expressions as entities: shown the
// same, read by Vue as text.
func Vue(html string) string {
	// "{{{" leaves a brace beside the entities, never two
	return delims.Replace(html)
}

// Rich is the HTML of a rich text sanitized — its look kept (classes, styles,
// data-*), its images and embedded media; no script, no event handler, no
// javascript: —, its tags balanced, nothing in it read by Vue.
func Rich(s string) string { return Vue(balance(policy.Sanitize(s))) }

// balance is s with every tag of it closed, and none of what is around it.
func balance(s string) string {
	nodes, err := html.ParseFragment(strings.NewReader(s), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return html.EscapeString(s)
	}
	var b strings.Builder
	for _, n := range nodes {
		if err := html.Render(&b, n); err != nil {
			return html.EscapeString(s)
		}
	}
	return b.String()
}

var (
	https = regexp.MustCompile(`(?i)^https://`)
	// styleValue is the value of a style: nothing that loads or escapes
	styleValue = func(v string) bool {
		v = strings.ToLower(v)
		return !strings.ContainsAny(v, `\<>@{}`) && !strings.Contains(v, "url(") && !strings.Contains(v, "expression")
	}
)

var policy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowDataAttributes()
	p.AllowDataURIImages()
	p.AllowURLSchemes("mailto", "http", "https", "tel", "store")
	p.AllowAttrs("class", "id", "lang", "dir", "title", "role", "aria-label").Globally()
	p.AllowElements("span", "div", "figure", "figcaption", "mark", "u", "label")
	p.AllowNoAttrs().OnElements("label", "figure", "figcaption", "mark", "u")
	p.AllowNoAttrs().OnElements("label", "figure", "figcaption", "mark", "u")
	p.AllowAttrs("target").Matching(regexp.MustCompile(`^_blank$`)).OnElements("a")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	p.AllowAttrs("colwidth", "colspan", "rowspan").OnElements("td", "th", "col")
	p.AllowAttrs("src").Matching(https).OnElements("iframe")
	p.AllowAttrs("width", "height", "allowfullscreen", "frameborder").OnElements("iframe")
	p.AllowAttrs("src", "controls", "poster", "width", "height").OnElements("video", "audio", "source")
	p.AllowStyles("color", "background-color", "text-align", "vertical-align", "width", "height", "min-width", "max-width",
		"min-height", "max-height", "margin", "margin-left", "margin-right", "margin-top", "margin-bottom", "padding",
		"padding-left", "padding-right", "padding-top", "padding-bottom", "float", "clear", "display", "font-size", "font-family",
		"font-weight", "font-style", "line-height", "text-decoration", "text-indent", "border", "border-color", "border-style",
		"border-width", "border-collapse", "list-style-type", "aspect-ratio", "white-space").
		MatchingHandler(styleValue).Globally()
	return p
}()
