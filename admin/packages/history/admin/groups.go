package admin

import (
	"encoding/json"
	"slices"
	"strings"
)

// fieldGroup is one value kept in some fields: the field of the form that
// writes them (path), and their names beside it (members).
type fieldGroup struct {
	path    string
	members []string
}

// names are the paths of the members.
func (g *fieldGroup) names() (out []string) {
	parent := g.path[:strings.LastIndex(g.path, ".")+1]
	for _, m := range g.members {
		out = append(out, parent+m)
	}
	return
}

// Group says the field at path — of the form: a rule, its mode and who it is of
// — is one value, kept in the members beside it (promoted from an embedded
// struct; none, in the field itself): compared as its detail draws it, and in a
// revert taken whole or written by its own input. The type of the field has the
// members by the same names. A revision that says none of them — from before
// they were — leaves them as they are.
func (h *ModelHistory) Group(path string, members ...string) *ModelHistory {
	h.groups = append(h.groups, &fieldGroup{path: path, members: members})
	return h
}

// groupAt is the group whose path is f; nil, it is none.
func (h *ModelHistory) groupAt(f string) *fieldGroup {
	for _, g := range h.groups {
		if g.path == f {
			return g
		}
	}
	return nil
}

// groupOf is the group f is, or is a member of (or inside one); nil, none.
func (h *ModelHistory) groupOf(f string) *fieldGroup {
	for _, g := range h.groups {
		for _, n := range append(g.names(), g.path) {
			if f == n || strings.HasPrefix(f, n+".") {
				return g
			}
		}
	}
	return nil
}

// grouped are fields, a member of a group its group, none twice.
func (h *ModelHistory) grouped(fields []string) (out []string) {
	for _, f := range fields {
		if g := h.groupOf(f); g != nil {
			f = g.path
		}
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return
}

// goesWhole says a revert takes all of the value f, never some of its changes.
func (h *ModelHistory) goesWhole(f string) bool { return h.unitName(f) != "" || h.groupOf(f) != nil }

// kept is the value f of m (folded) as the record keeps it: what a group is in
// has its members, not the group.
func (h *ModelHistory) kept(m map[string]json.RawMessage, f string) (json.RawMessage, bool) {
	if h.groupAt(f) == nil {
		m = h.unfold(m)
	}
	return navigateRaw(m, f)
}

// fold is m with each group one value, at its path, in place of its members.
func (h *ModelHistory) fold(m map[string]json.RawMessage) map[string]json.RawMessage {
	for _, g := range h.groups {
		m = g.edit(m, func(o map[string]json.RawMessage, name string) {
			if len(g.members) == 0 {
				if raw, ok := o[name]; ok {
					var said map[string]json.RawMessage
					if json.Unmarshal(raw, &said) == nil {
						o[name] = groupValue(said)
					}
				}
				return
			}
			said := map[string]json.RawMessage{}
			for _, k := range g.members {
				if raw, ok := o[k]; ok {
					said[k] = raw
					delete(o, k)
				}
			}
			if len(said) > 0 {
				o[name] = groupValue(said)
			}
		})
	}
	return m
}

// unfold is m as a revision keeps it: what fold did, undone.
func (h *ModelHistory) unfold(m map[string]json.RawMessage) map[string]json.RawMessage {
	for _, g := range h.groups {
		if len(g.members) == 0 {
			continue
		}
		m = g.edit(m, func(o map[string]json.RawMessage, name string) {
			raw, ok := o[name]
			if !ok {
				return
			}
			var said map[string]json.RawMessage
			if json.Unmarshal(raw, &said) != nil {
				return
			}
			delete(o, name)
			for _, k := range g.members {
				if o[k] = said[k]; o[k] == nil {
					o[k] = json.RawMessage("null")
				}
			}
		})
	}
	return m
}

// keepGroups gives the version m (folded) the groups it does not say and other
// does.
func (h *ModelHistory) keepGroups(m, other map[string]json.RawMessage) map[string]json.RawMessage {
	for _, g := range h.groups {
		raw, ok := navigateRaw(other, g.path)
		if !ok || len(g.members) == 0 {
			continue
		}
		m = g.edit(m, func(o map[string]json.RawMessage, name string) {
			if _, has := o[name]; !has {
				o[name] = raw
			}
		})
	}
	return m
}

// edit is m with the object the group is in changed by fn; m as it is, with none.
func (g *fieldGroup) edit(m map[string]json.RawMessage, fn func(o map[string]json.RawMessage, name string)) map[string]json.RawMessage {
	segs := strings.Split(g.path, ".")
	var in func(m map[string]json.RawMessage, segs []string) map[string]json.RawMessage
	in = func(m map[string]json.RawMessage, segs []string) map[string]json.RawMessage {
		out := make(map[string]json.RawMessage, len(m))
		for k, v := range m {
			out[k] = v
		}
		if len(segs) == 1 {
			fn(out, segs[0])
			return out
		}
		o := rawObject(m, segs[0])
		if o == nil {
			return m
		}
		raw, err := json.Marshal(in(o, segs[1:]))
		if err != nil {
			return m
		}
		out[segs[0]] = raw
		return out
	}
	return in(m, segs)
}

// groupValue is what a group says: a member with nothing — null, an empty list —
// is not said.
func groupValue(said map[string]json.RawMessage) json.RawMessage {
	out := map[string]json.RawMessage{}
	for k, v := range said {
		if s := string(compactJSON(v)); s != "null" && s != "[]" && s != `""` && s != "" {
			out[k] = v
		}
	}
	raw, _ := json.Marshal(out)
	return raw
}
