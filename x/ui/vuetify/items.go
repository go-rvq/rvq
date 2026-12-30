package vuetify

import h "github.com/go-rvq/htmlgo"

// itemsJSON are the items of a select as its attribute: none is an empty list —
// a nil slice would be null, which Vuetify reads as a list and breaks.
func itemsJSON(v any) string {
	if s := h.JSONString(v); s != "null" {
		return s
	}
	return "[]"
}
