package vuetifyx

import (
	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXSortableListBuilder is a flat list whose items are dragged and dropped
// in another place — never into another (a tree: VXTreeDraggable) —
// (vx-sortable-list): after each drop, "change" with the keys of the items
// in their new order ($event). An item's content is the slot "item"
// ({ item }), its title (TitleKey) without it.
type VXSortableListBuilder struct {
	v.VTagBuilder[*VXSortableListBuilder]
}

// VXSortableList is a flat list of items dragged and dropped.
func VXSortableList(children ...h.HTMLComponent) *VXSortableListBuilder {
	return v.VTag(&VXSortableListBuilder{}, "vx-sortable-list", children...)
}

// Items are the items, in their order.
func (b *VXSortableListBuilder) Items(v interface{}) *VXSortableListBuilder {
	return b.Attr(":items", h.JSONString(v))
}

// ItemKey is the key of an item's id ("id").
func (b *VXSortableListBuilder) ItemKey(v string) *VXSortableListBuilder {
	return b.Attr("item-key", v)
}

// TitleKey is the key of an item's title ("title").
func (b *VXSortableListBuilder) TitleKey(v string) *VXSortableListBuilder {
	return b.Attr("title-key", v)
}

// Disabled turns the drag off.
func (b *VXSortableListBuilder) Disabled(v bool) *VXSortableListBuilder {
	return b.Attr(":disabled", h.JSONString(v))
}

// Divided draws a line between the items.
func (b *VXSortableListBuilder) Divided(v bool) *VXSortableListBuilder {
	return b.Attr(":divided", h.JSONString(v))
}
