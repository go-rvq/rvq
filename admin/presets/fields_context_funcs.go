package presets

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
