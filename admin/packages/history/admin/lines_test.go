package admin

import (
	"encoding/json"
	"testing"
)

// A text whose lines end otherwise — a form's \r\n, a seed's \n — is the same:
// no field changed, no line of the comparison; a line added, that one only.
func TestLineEnds(t *testing.T) {
	snap := func(v any) map[string]json.RawMessage {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]json.RawMessage{"F": raw}
	}
	for _, c := range []struct {
		name string
		a, b any
		same bool
	}{
		{"a text", "a\r\nb\r\n", "a\nb\n", true},
		{"nested", map[string]any{"x": []string{"a\r\nb"}}, map[string]any{"x": []string{"a\nb"}}, true},
		{"written, not an end", `a\\r\\nb`, `a\\nb`, false},
		{"another line", "a\r\nb", "a\nc", false},
	} {
		if got := sameFieldValue(snap(c.a), snap(c.b), "F"); got != c.same {
			t.Errorf("%s: same %v, want %v", c.name, got, c.same)
		}
	}
	old, now := fieldValue(snap("a\nb\n"), "F"), fieldValue(snap("a\r\nb\r\nc\r\n"), "F")
	if removed, added := lineDiffSides(old, now); len(removed) != 0 || len(added) != 1 || added[0] != 3 {
		t.Errorf("a line added: removed %v, added %v", removed, added)
	}
	if got := fieldStringValue(&struct{ F string }{"a\r\nb"}, "F"); got != "a\nb" {
		t.Errorf("the current text: %q", got)
	}
}
