package admin

import (
	"slices"
	"strings"

	"github.com/go-rvq/rvq/admin/presets"
)

// fieldPlace is where a field is in the layout of the comparison: its order, and
// the folders — the titles of its tabs and groups — it is in.
type fieldPlace struct {
	rank    int
	folders []string
}

// place is where the field f is in the layout of the mode (presets Diffing: the
// layout of Editing, at the request); ok false, it is not in it — nor is what
// chooses its record —, or is in a group neither side shows.
func (c *fieldsCompare) place(f string) (p fieldPlace, ok bool) {
	if c.places == nil {
		c.places = c.layoutPlaces()
	}
	for _, name := range []string{topField(f), topField(recordField(f))} {
		if p, ok = c.places[name]; ok && name != "" {
			return p, true
		}
	}
	return fieldPlace{}, false
}

func (c *fieldsCompare) layoutPlaces() map[string]fieldPlace {
	mb := c.mh.mb
	mode := c.mode
	if mode == 0 {
		mode = presets.COMPARE
	}
	field := &presets.FieldContext{EventContext: c.ctx, Obj: c.right.obj, ModelInfo: mb.Info(), Mode: presets.FieldModeStack{mode},
		Diff: &presets.FieldDiff{Old: presets.DiffSide{Label: c.left.label, Node: &presets.PathNode{Value: c.left.obj}},
			Current: presets.DiffSide{Label: c.right.label, Node: &presets.PathNode{Value: c.right.obj}}}}
	layout := mb.Diffing().LayoutOf(mode, field, c.ctx)
	shown := map[string]bool{}
	for _, obj := range []any{c.left.obj, c.right.obj} {
		if obj != nil {
			for _, name := range layout.ActiveNames(obj, c.ctx) {
				shown[name] = true
			}
		}
	}
	out, rank := map[string]fieldPlace{}, 0
	_ = layout.WalkNamesPath(func(pth []*presets.FieldLayoutEntry, name string) error {
		rank++
		if _, has := out[name]; has || !shown[name] {
			return nil
		}
		p := fieldPlace{rank: rank}
		for _, e := range pth {
			title := ""
			switch t := e.Entry.(type) {
			case *presets.FieldsGroup:
				if t.AutoTitle {
					title = mb.Editing().GroupTitle(mb.Info(), c.ctx.Context(), t.Name)
				} else if t.Title != nil {
					title = t.Title(c.ctx.Context())
				}
			case *presets.FieldsSection:
				title = t.Title
			}
			if title = strings.TrimSpace(strings.ReplaceAll(title, "/", "∕")); title != "" {
				p.folders = append(p.folders, title)
			}
		}
		out[name] = p
		return nil
	})
	// what the form has not and Diffing says (formOf): after it, in no folder
	for _, x := range mb.Diffing().FieldNames() {
		name, _ := x.(string)
		if _, has := out[name]; !has && !mb.Editing().HasField(name) && c.mh.opens(name) {
			rank++
			out[name] = fieldPlace{rank: rank}
		}
	}
	return out
}

// arrange puts the entries in the order of the layout — what is inside a field,
// in the order of its form — and each in the folders of its groups; what is not
// in the layout, last, under one of its own.
func (c *fieldsCompare) arrange(entries []*fieldEntry) {
	const last = 1 << 30
	ranks := make(map[*fieldEntry][]int, len(entries))
	for _, e := range entries {
		p, ok := c.place(e.field)
		if !ok {
			p = fieldPlace{rank: last}
			if len(c.places) > 0 {
				p.folders = []string{c.msgr.OtherFields}
			}
		}
		e.outside = !ok
		if len(p.folders) > 0 {
			e.file.Path = strings.Join(p.folders, "/") + "/" + e.file.Path
		}
		r := []int{p.rank}
		if n := c.formNode(e.field); n != nil {
			var in []int
			for ; n.Parent != nil && n.Parent.Name != ""; n = n.Parent {
				i := last
				if n.Parent.Names != nil {
					if at := slices.Index(n.Parent.Names(), n.Name); at >= 0 {
						i = at
					}
				}
				in = append(in, i)
			}
			slices.Reverse(in)
			r = append(r, in...)
		}
		ranks[e] = r
	}
	slices.SortStableFunc(entries, func(a, b *fieldEntry) int { return slices.Compare(ranks[a], ranks[b]) })
}
