package schemaform

import (
	"bytes"
	"encoding/json"
)

// ChangedOnly is what differs between old and new — two records as a form
// holds them, the values of their fields by name (Filled first, to compare
// what their defaults are too) —: each side with the fields whose values
// differ only, a record inside the record compared field by field the same
// way, a list or any other value whole; a field one side has and the other
// not differs. Values are compared as JSON writes them (20 and 20.0 are the
// same). Empty maps when nothing differs.
func ChangedOnly(old, new map[string]any) (o, n map[string]any) {
	o, n = map[string]any{}, map[string]any{}
	keys := map[string]bool{}
	for k := range old {
		keys[k] = true
	}
	for k := range new {
		keys[k] = true
	}
	for k := range keys {
		a, aok := old[k]
		b, bok := new[k]
		am, aIsRec := a.(map[string]any)
		bm, bIsRec := b.(map[string]any)
		if aIsRec && bIsRec {
			co, cn := ChangedOnly(am, bm)
			if len(co) > 0 || len(cn) > 0 {
				o[k], n[k] = co, cn
			}
			continue
		}
		if aok && bok && sameJSON(a, b) {
			continue
		}
		if aok {
			o[k] = a
		}
		if bok {
			n[k] = b
		}
	}
	return
}

// sameJSON says a and b are written the same by JSON.
func sameJSON(a, b any) bool {
	ja, err1 := json.Marshal(a)
	jb, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(ja, jb)
}

// Only is the schema with the fields the record v has only — a record inside
// the record by its own fields the same way; a list, a choice, whole —: what
// a detail of a part of a record draws (ChangedOnly: the fields that
// changed), no field it does not hold shown empty.
func (s *Schema) Only(v any) *Schema {
	if s == nil || s.Slice || s.Choice {
		return s
	}
	m, _ := v.(map[string]any)
	cp := *s
	cp.Fields = nil
	for _, f := range s.Fields {
		val, ok := m[f.Name]
		if !ok {
			continue
		}
		if f.Schema != nil && !f.Schema.Slice && !f.Schema.Choice {
			fc := *f
			fc.Schema = f.Schema.Only(val)
			f = &fc
		}
		cp.Fields = append(cp.Fields, f)
	}
	return &cp
}
