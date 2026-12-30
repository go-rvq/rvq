package vuetifyx

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXCodeMirrorBuilder renders the <vx-codemirror> component: a CodeMirror-based
// code editor (or readonly viewer) whose language is chosen by name from the
// component's language registry (see CodeMirror.tsx). An unknown language edits
// as plain text with line numbers.
type VXCodeMirrorBuilder struct {
	v.VTagBuilder[*VXCodeMirrorBuilder]
}

func VXCodeMirror(children ...h.HTMLComponent) *VXCodeMirrorBuilder {
	return v.VTag(&VXCodeMirrorBuilder{}, "vx-codemirror", children...)
}

// Language sets the grammar by name (e.g. "yaml", "json", "html").
func (b *VXCodeMirrorBuilder) Language(v string) *VXCodeMirrorBuilder {
	return b.Attr("language", v)
}

// TemplateDelimiters sets the delimiters of the code of a Gad template
// (language "gadt"): `{%` / `%}` unless set; the SEO fields and the admin's
// messages use `{` / `}`.
func (b *VXCodeMirrorBuilder) TemplateDelimiters(start, end string) *VXCodeMirrorBuilder {
	return b.Attr("template-start", start).Attr("template-end", end)
}

// Readonly renders a non-editable viewer (used for the live preview).
func (b *VXCodeMirrorBuilder) Readonly(v bool) *VXCodeMirrorBuilder {
	return b.Attr(":readonly", v)
}

func (b *VXCodeMirrorBuilder) MinHeight(v string) *VXCodeMirrorBuilder {
	return b.Attr("min-height", v)
}

func (b *VXCodeMirrorBuilder) MaxHeight(v string) *VXCodeMirrorBuilder {
	return b.Attr("max-height", v)
}

// CodeDiagnostic is an error of the code of an editor, told by who checked it:
// at Line and Column (from 1; the column in UTF-16 units, as the browser counts
// them), to EndLine and EndColumn — not said, to the end of the word there.
// Severity is error (when empty), warning, info or hint.
type CodeDiagnostic struct {
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	EndLine   int    `json:"endLine,omitempty"`
	EndColumn int    `json:"endColumn,omitempty"`
	Message   string `json:"message"`
	Severity  string `json:"severity,omitempty"`
}

// Diagnostics marks the errors of the code: each underlined, its line marked at
// the left, its message shown over them; the cursor goes to the first. v is a
// []CodeDiagnostic, or the variable of the page that holds them (web.Var) —
// marked again when it changes.
func (b *VXCodeMirrorBuilder) Diagnostics(v any) *VXCodeMirrorBuilder {
	return b.Attr(":diagnostics", varOrJSON(v))
}

// varOrJSON is v as the value of a bound attribute: a variable of the page, its
// name; else its JSON.
func varOrJSON(v any) string {
	if e, ok := v.(web.Var); ok {
		return string(e)
	}
	return h.JSONString(v)
}

// HelpSlot fills the "help" slot: its presence adds a "?" button in the top-right
// corner (with a tooltip) that opens the help (a dialog or a side panel).
func (b *VXCodeMirrorBuilder) HelpSlot(children ...h.HTMLComponent) *VXCodeMirrorBuilder {
	return b.Children(web.Slot(children...).Name("help"))
}

// HelpMode picks how the help renders: "dialog" (default, a modal), "left" (a
// panel on the left of the editor) or "right" (a panel on the right).
func (b *VXCodeMirrorBuilder) HelpMode(v string) *VXCodeMirrorBuilder {
	return b.Attr("help-mode", v)
}

// HelpModel binds the help show/hide state (v-model:help) to expr.
func (b *VXCodeMirrorBuilder) HelpModel(expr string) *VXCodeMirrorBuilder {
	return b.Attr("v-model:help", expr)
}

func (b *VXCodeMirrorBuilder) HelpTitle(v string) *VXCodeMirrorBuilder {
	return b.Attr("help-title", v)
}

func (b *VXCodeMirrorBuilder) HelpTooltip(v string) *VXCodeMirrorBuilder {
	return b.Attr("help-tooltip", v)
}
