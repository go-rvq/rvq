package presets

import "github.com/go-rvq/rvq/web"

// FieldContextFunc makes the context of a field of a group of fields
// (FieldsGroup.FieldContextFunc) before it is drawn — its label hidden
// (HiddenLabel), read only, disabled… —: after the field's own
// (FieldBuilder.ConfigureContext), before it is enabled or drawn.
type FieldContextFunc func(fctx *FieldContext)

// FieldContextFunc sets f as what makes the context of the field name of
// the group — of its layout: names, rows, sections, switches; in a group in
// it too (its own handlers first).
func (g *FieldsGroup) FieldContextFunc(name string, f FieldContextFunc) *FieldsGroup {
	if g.fieldContextFuncs == nil {
		g.fieldContextFuncs = map[string]FieldContextFunc{}
	}
	g.fieldContextFuncs[name] = f
	return g
}

// FieldContextFallback sets f as what makes the context of the fields of
// the group with none of their own (FieldContextFunc).
func (g *FieldsGroup) FieldContextFallback(f FieldContextFunc) *FieldsGroup {
	g.fieldContextFallback = f
	return g
}

// Icon is the icon of the group as a tab (FieldsGroup.Tabs): before its
// title.
func (g *FieldsGroup) Icon(v string) *FieldsGroup {
	g.icon = v
	return g
}

// TabsLayout is how the tabs of a group of tabs (NewFieldsTabs) are laid
// out.
type TabsLayout int

const (
	// TabsHorizontal: a row above the content, scrolled when they do not
	// fit (the default)
	TabsHorizontal TabsLayout = iota
	// TabsVertical: a column at the side of the content — from the md
	// breakpoint up; below it (a drawer, a phone), a row
	TabsVertical
	// TabsWrap: a row above the content, broken into lines when they do
	// not fit
	TabsWrap
)

// TabsLayout lays the tabs of the group out as l (TabsHorizontal,
// TabsVertical, TabsWrap): with TabsSwitchable, only how they start.
func (g *FieldsGroup) TabsLayout(l TabsLayout) *FieldsGroup {
	g.tabsLayout = l
	return g
}

// TabsSwitchable gives the tabs of the group a button that switches them
// between horizontal and vertical, the choice kept in the browser
// (corejs's $storage: localStorage, by the group's name: TabsStorageKey);
// its TabsLayout how they start.
func (g *FieldsGroup) TabsSwitchable(v bool) *FieldsGroup {
	g.tabsSwitchable = v
	return g
}

// TabsStorageKey is the key of the browser's localStorage that keeps how
// the tabs of the group name are laid out ("v", "h").
func TabsStorageKey(name string) string { return "rvq:tabs:" + name }

// TabsSection is a title between the tabs of a group of tabs: not a tab
// (out of the tab chosen); titled as a group is (WithTitle, AutoTitle);
// one with no tab drawn after it, before the next section, not drawn.
func TabsSection(name string) *FieldsGroup {
	return &FieldsGroup{Name: name, section: true}
}

// TabBadgeFunc is the count of a tab — of the record obj —: n (0 none) and
// its color ("" the default).
type TabBadgeFunc func(obj any, ctx *web.EventContext) (n int, color string)

// Badge gives the tab of the group a count, made when the tabs are drawn.
func (g *FieldsGroup) Badge(f TabBadgeFunc) *FieldsGroup {
	g.badge = f
	return g
}

// TabClickFunc is the click of a tab (OnClick) of the record obj: JavaScript;
// "" the tab as any (its fields).
type TabClickFunc func(obj any, ctx *web.EventContext) string

// OnClick makes the tab of the group run the JavaScript f gives instead of
// showing its fields — open a dialog, say —, the tab before it left open; f
// giving "", the tab as any. A tab of a click is drawn though it has no field.
func (g *FieldsGroup) OnClick(f TabClickFunc) *FieldsGroup {
	g.onClick = f
	return g
}

// FieldTab is the field name as a tab of a group of tabs (NewFieldsTabs):
// the tab its field alone, titled by the field's label — as the field
// translates it (FieldBuilder.ContextLabel) —, the field drawn with no label
// of its own (the tab names it: HiddenLabel).
func FieldTab(name string) *FieldsGroup {
	g := NewFieldsGroup(name, name)
	g.fieldTab = name
	return g.FieldContextFunc(name, func(fctx *FieldContext) { fctx.HiddenLabel = true })
}

// fieldContextFuncs are the FieldContextFunc of the groups a field is drawn
// in, the innermost first.
type fieldContextFuncs struct {
	group  *FieldsGroup
	parent *fieldContextFuncs
}

// with is hs in the group g too (nil: hs).
func (hs *fieldContextFuncs) with(g *FieldsGroup) *fieldContextFuncs {
	if g == nil || (g.fieldContextFuncs == nil && g.fieldContextFallback == nil) {
		return hs
	}
	return &fieldContextFuncs{group: g, parent: hs}
}

// of is what makes the context of the field name: the handler of its name
// of the innermost group that has one, else the fallback of the innermost
// group that has one; nil, none.
func (hs *fieldContextFuncs) of(name string) FieldContextFunc {
	for h := hs; h != nil; h = h.parent {
		if f := h.group.fieldContextFuncs[name]; f != nil {
			return f
		}
	}
	for h := hs; h != nil; h = h.parent {
		if f := h.group.fieldContextFallback; f != nil {
			return f
		}
	}
	return nil
}
