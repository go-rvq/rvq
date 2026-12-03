package vuetifyx

import (
	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXActionBarBuilder is a row of actions that does not cut them
// (vx-action-bar): what does not fit in its width goes, from the end, to a
// menu (⋮) at its end — the same components, moved, each with its state —;
// the pinned ones never (the one in evidence: its icon alone while some are
// out). Its width is the room its box gives it (flex 1, min-width 0), not
// its content's.
type VXActionBarBuilder struct {
	v.VTagBuilder[*VXActionBarBuilder]
	n int
}

// VXActionBar is a row of the actions items: each one an item of it
// (VXActionBarItem, unless already one); a list of components, an item each.
func VXActionBar(items ...h.HTMLComponent) *VXActionBarBuilder {
	b := v.VTag(&VXActionBarBuilder{}, "vx-action-bar")
	return b.Add(items...)
}

// Add adds the actions items, each one an item of the bar.
func (b *VXActionBarBuilder) Add(items ...h.HTMLComponent) *VXActionBarBuilder {
	for _, it := range items {
		switch t := it.(type) {
		case nil:
		case h.HTMLComponents:
			b.Add(t...)
		case *VXActionBarItemBuilder:
			b.n++
			b.AppendChild(t)
		default:
			b.n++
			b.AppendChild(VXActionBarItem(it))
		}
	}
	return b
}

// MoreLabel is the title of the button of its menu.
func (b *VXActionBarBuilder) MoreLabel(v string) *VXActionBarBuilder {
	return b.Attr("more-label", v)
}

// Len is the number of its items.
func (b *VXActionBarBuilder) Len() int {
	return b.n
}

// VXActionBarItemBuilder is an action of a vx-action-bar
// (vx-action-bar-item): in its row while it fits, in its menu when not.
type VXActionBarItemBuilder struct {
	v.VTagBuilder[*VXActionBarItemBuilder]
}

// VXActionBarItem is the action children as an item of a bar.
func VXActionBarItem(children ...h.HTMLComponent) *VXActionBarItemBuilder {
	return v.VTag(&VXActionBarItemBuilder{}, "vx-action-bar-item", children...)
}

// Pinned says it never goes to the menu (the one in evidence: a new record,
// save; the user's avatar).
func (b *VXActionBarItemBuilder) Pinned(v bool) *VXActionBarItemBuilder {
	return b.Attr(":pinned", h.JSONString(v))
}

// Priority keeps it in the row before the others (higher first; 0 the
// slot's order).
func (b *VXActionBarItemBuilder) Priority(v int) *VXActionBarItemBuilder {
	return b.Attr(":priority", h.JSONString(v))
}

// Grow makes it take the room the others leave (a bar of its own inside it:
// the actions of a portal): never out, its width none of the bar's count.
func (b *VXActionBarItemBuilder) Grow(v bool) *VXActionBarItemBuilder {
	return b.Attr(":grow", h.JSONString(v))
}
