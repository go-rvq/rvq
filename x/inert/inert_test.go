package inert

import (
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// What a person wrote runs nothing: no expression of Vue, no script, no
// handler, and it does not get out of where it is.
func TestRich(t *testing.T) {
	for _, s := range []string{
		`{{evil}}`, `<p>{{{evil}}}</p>`, `</div>{{evil}}<div>`, `</div></div><img src=x onerror=evil()>`,
		`<img src="x" onerror="evil()">`, `<script>evil()</script>`, `<a href="javascript:evil()">a</a>`,
		`<p v-html="evil" @click="evil" :title="evil">a</p>`, `<component is="script">evil()</component>`,
		`<iframe srcdoc="<script>evil()</script>" src="http://x"></iframe>`, `<svg onload="evil()"></svg>`,
		`<p style="background-color: url(javascript:evil)">a</p>`, `<p title="{{evil}}">a</p>`, `&#123;&#123;evil}}`,
		`<textarea></div>{{evil}}</textarea>`,
	} {
		out := Rich(s)
		for _, bad := range []string{"{{", "onerror", "onload", "<script", "javascript:", "v-html", "@click", ":title", "srcdoc", "<component", "url("} {
			if strings.Contains(out, bad) {
				t.Errorf("%s: %s in %s", s, bad, out)
			}
		}
		if strings.Count(out, "<div") != strings.Count(out, "</div>") {
			t.Errorf("%s: not balanced: %s", s, out)
		}
	}
}

// What a rich text looks like is kept.
func TestRichKeeps(t *testing.T) {
	for _, s := range []string{
		`<p style="text-align: center">a</p>`,
		`<span data-type="citation" data-key="k" class="citation">[k]</span>`,
		`<img src="/system/a.png" alt="a"/>`,
		`<iframe src="https://www.youtube.com/embed/x" width="640" height="360"></iframe>`,
		`<table class="t"><tbody><tr><td colspan="2">a</td></tr></tbody></table>`,
		`<ul data-type="taskList"><li data-checked="true"><label><input type="checkbox" checked="checked"/></label></li></ul>`,
	} {
		if out := Rich(s); out != s {
			t.Errorf("%s\n is %s", s, out)
		}
	}
}

func TestComponents(t *testing.T) {
	if s := h.MustString(HTML("a {{b}}"), nil); !strings.Contains(s, "v-pre") || strings.Contains(s, "{{") {
		t.Errorf("HTML: %s", s)
	}
	if s := h.MustString(Text("<b>{{b}}"), nil); !strings.Contains(s, "<span v-pre>&lt;b&gt;{{b}}") {
		t.Errorf("Text: %s", s)
	}
}
