package vuetifyx

import (
	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXSwipeBuilder is a content swiped to a side — by the mouse or a finger —
// (vx-swipe): past the threshold, "swipe-right" or "swipe-left", the action
// of that side under it while it moves. A side with no icon nor label is not
// swiped to; a vertical move scrolls; a click after a swipe is none.
type VXSwipeBuilder struct {
	v.VTagBuilder[*VXSwipeBuilder]
}

// VXSwipe is a content swiped to a side.
func VXSwipe(children ...h.HTMLComponent) *VXSwipeBuilder {
	return v.VTag(&VXSwipeBuilder{}, "vx-swipe", children...)
}

// Right is the action of a swipe to the right: its icon, its label, its
// color (a theme's: "success").
func (b *VXSwipeBuilder) Right(icon, label, color string) *VXSwipeBuilder {
	return b.Attr("right-icon", icon).Attr("right-label", label).Attr("right-color", color)
}

// Left is the action of a swipe to the left.
func (b *VXSwipeBuilder) Left(icon, label, color string) *VXSwipeBuilder {
	return b.Attr("left-icon", icon).Attr("left-label", label).Attr("left-color", color)
}

// Threshold is the part of its width it goes to act (0.3; at least 64px).
func (b *VXSwipeBuilder) Threshold(v float64) *VXSwipeBuilder {
	return b.Attr(":threshold", h.JSONString(v))
}

// Disabled says it is not swiped.
func (b *VXSwipeBuilder) Disabled(v bool) *VXSwipeBuilder {
	return b.Attr(":disabled", h.JSONString(v))
}

// DisabledExpr is the expression that says it is not swiped.
func (b *VXSwipeBuilder) DisabledExpr(v string) *VXSwipeBuilder {
	return b.Attr(":disabled", v)
}

// OnSwipeRight and OnSwipeLeft are the scripts of its swipes.
func (b *VXSwipeBuilder) OnSwipeRight(script string) *VXSwipeBuilder {
	return b.Attr("@swipe-right", script)
}

func (b *VXSwipeBuilder) OnSwipeLeft(script string) *VXSwipeBuilder {
	return b.Attr("@swipe-left", script)
}
