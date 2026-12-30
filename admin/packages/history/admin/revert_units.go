package admin

import (
	"fmt"
	"slices"
	"strings"

	"github.com/go-rvq/rvq/web"
)

// Together marks fields that say one thing — a mode and the list it is of —:
// a revert restores all of them, or none. Each call is one unit; their values
// are not edited in the preview, but chosen.
func (h *ModelHistory) Together(names ...string) *ModelHistory {
	h.units = append(h.units, names)
	return h
}

// unitOf are the fields restored with f, it among them; nil, it is alone.
func (h *ModelHistory) unitOf(f string) []string {
	for _, u := range h.units {
		if slices.ContainsFunc(u, func(n string) bool { return f == n || strings.HasPrefix(f, n+".") }) {
			return u
		}
	}
	return nil
}

// unitName names the unit of f; "", none.
func (h *ModelHistory) unitName(f string) string {
	if u := h.unitOf(f); u != nil {
		return u[0]
	}
	return ""
}

// withUnits are fields and those restored with each, none twice.
func (h *ModelHistory) withUnits(fields []string) (out []string) {
	for _, f := range fields {
		for _, n := range append([]string{f}, h.unitOf(f)...) {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return
}

// denyUnits denies the fields of a unit one of which is.
func (mh *ModelHistory) denyUnits(entries []*fieldEntry) {
	denied := map[string]bool{}
	for _, e := range entries {
		if u := mh.unitName(e.field); u != "" && e.denied {
			denied[u] = true
		}
	}
	for _, e := range entries {
		e.denied = e.denied || denied[mh.unitName(e.field)]
	}
}

// keptParam are the fields not chosen in the preview.
func keptParam(ctx *web.EventContext) map[string]bool {
	_ = ctx.R.FormValue("")
	out := map[string]bool{}
	for k, vs := range ctx.R.Form {
		if f, ok := strings.CutPrefix(k, keptPrefix); ok && f != "" && len(vs) > 0 && vs[len(vs)-1] != "" {
			out[f] = true
		}
	}
	return out
}

// checkUnits refuses some fields of a unit chosen, the others not.
func (c *fieldsCompare) checkUnits(entries []*fieldEntry, kept map[string]bool) error {
	in := map[string][2]int{}
	for _, e := range entries {
		if u := c.mh.unitName(e.field); u != "" && !e.denied {
			n := in[u]
			if n[1]++; kept[e.field] {
				n[0]++
			}
			in[u] = n
		}
	}
	for _, e := range entries {
		if n := in[c.mh.unitName(e.field)]; n[0] > 0 && n[0] < n[1] {
			var verr web.ValidationErrors
			verr.GlobalError(fmt.Sprintf(c.msgr.RevertUnitSplit, strings.ReplaceAll(c.name(e.field), "/", LabelSep)))
			return &verr
		}
	}
	return nil
}

// changes says the field f, as the preview leaves it, is not what the record has.
func (c *fieldsCompare) changes(f string, edits map[string]string) bool {
	if _, ok := c.mh.fieldCodecs[f]; ok {
		if text, ok := edits[f]; ok {
			return text != c.text(c.left.snap, f, c.language(f))
		}
	}
	return !sameFieldValue(c.left.snap, c.right.snap, f)
}
