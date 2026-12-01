package vuetifyx

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXIconInputBuilder is an icon chosen (vx-icon-input): the field shows the
// icon and its name; a click opens a dialog that searches the icons of the
// font by name (typed), one chosen by a click. Its value is the icon's name
// with its prefix ("mdi-web"), what VIcon takes; bound as any field
// (web.VField).
type VXIconInputBuilder struct {
	v.VTagBuilder[*VXIconInputBuilder]
}

func VXIconInput(children ...h.HTMLComponent) *VXIconInputBuilder {
	return v.VTag(&VXIconInputBuilder{}, "vx-icon-input", children...)
}

func (b *VXIconInputBuilder) ModelValue(icon string) *VXIconInputBuilder {
	return b.Attr(":model-value", h.JSONString(icon))
}

func (b *VXIconInputBuilder) Label(v string) *VXIconInputBuilder {
	return b.Attr("label", v)
}

func (b *VXIconInputBuilder) Hint(v string) *VXIconInputBuilder {
	return b.Attr("hint", v)
}

func (b *VXIconInputBuilder) Placeholder(v string) *VXIconInputBuilder {
	return b.Attr("placeholder", v)
}

func (b *VXIconInputBuilder) Name(v string) *VXIconInputBuilder {
	return b.Attr("name", v)
}

func (b *VXIconInputBuilder) Readonly(v bool) *VXIconInputBuilder {
	return b.Attr(":readonly", fmt.Sprint(v))
}

func (b *VXIconInputBuilder) Disabled(v bool) *VXIconInputBuilder {
	return b.Attr(":disabled", fmt.Sprint(v))
}

func (b *VXIconInputBuilder) Clearable(v bool) *VXIconInputBuilder {
	return b.Attr(":clearable", fmt.Sprint(v))
}

func (b *VXIconInputBuilder) ErrorMessages(v ...string) *VXIconInputBuilder {
	if v == nil {
		v = []string{}
	}
	return b.Attr(":error-messages", h.JSONString(v))
}

func (b *VXIconInputBuilder) Variant(v string) *VXIconInputBuilder {
	return b.Attr("variant", v)
}

func (b *VXIconInputBuilder) Density(v string) *VXIconInputBuilder {
	return b.Attr("density", v)
}

// Icons are the icons offered (names, with or without the prefix): none,
// the font's (read from the page's stylesheets).
func (b *VXIconInputBuilder) Icons(v ...string) *VXIconInputBuilder {
	return b.Attr(":icons", h.JSONString(v))
}

// DialogTitle is the title of the dialog (none: "Choose an icon", in the
// user's language).
func (b *VXIconInputBuilder) DialogTitle(v string) *VXIconInputBuilder {
	return b.Attr("dialog-title", v)
}

// PageSize are the icons of a page of the dialog (300): only they are
// drawn.
func (b *VXIconInputBuilder) PageSize(v int) *VXIconInputBuilder {
	return b.Attr(":page-size", fmt.Sprint(v))
}
