package admin

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// fillOwned gives the version of a record whose values are m, and obj (nil: only
// m), the records of its own — nested structs, edited with it — that it has none
// of and the other version has: that record with nothing said in it, its key the
// other's. A revision from before the record inside was made is compared field by
// field, and the revert to it takes what is said there, not the record itself —
// others may be linked to it.
func (h *ModelHistory) fillOwned(obj any, m, other map[string]json.RawMessage) error {
	for _, f := range h.resolved {
		if raw, ok := m[f]; !ok || strings.Contains(f, ".") || string(compactJSON(raw)) != "null" {
			continue
		}
		mb := nestedModelOf(h.mb, f)
		if mb == nil || h.refFields[f] || mb.Schema() == nil {
			continue
		}
		has := rawObject(other, f)
		t, ok := structFieldType(h.mb.NewModel(), f)
		if ok && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if has == nil || !ok || t.Kind() != reflect.Struct {
			continue
		}
		var said map[string]json.RawMessage
		raw, err := json.Marshal(reflect.New(t).Interface())
		if err != nil || json.Unmarshal(raw, &said) != nil {
			// (one that says itself its own way)
			continue
		}
		keyed := false
		for _, k := range mb.Schema().PrimaryFields() {
			if v, ok := has[k.Name()]; ok {
				said[k.Name()], keyed = v, true
			}
		}
		if !keyed {
			continue
		}
		if m[f], err = json.Marshal(said); err != nil {
			return err
		}
		if obj != nil {
			if err = setFieldFromJSON(obj, f, m[f]); err != nil {
				return fmt.Errorf("history: apply field %q: %w", f, err)
			}
		}
	}
	return nil
}
