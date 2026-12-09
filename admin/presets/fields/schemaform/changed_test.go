package schemaform

import (
	"context"
	"reflect"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// Each side with what differs only: a record inside compared field by field,
// a list whole, a field one side has only, 20 and 20.0 the same.
func TestChangedOnly(t *testing.T) {
	old := map[string]any{
		"paper": "a5", "n": int64(20), "tags": []any{"a"}, "gone": true,
		"margins": map[string]any{"top": 20.0, "inner": 20.0},
		"same":    map[string]any{"x": 1},
	}
	new := map[string]any{
		"paper": "a4", "n": 20.0, "tags": []any{"a", "b"}, "added": "x",
		"margins": map[string]any{"top": 20.0, "inner": 25.0},
		"same":    map[string]any{"x": 1.0},
	}
	o, n := ChangedOnly(old, new)
	wantO := map[string]any{"paper": "a5", "tags": []any{"a"}, "gone": true, "margins": map[string]any{"inner": 20.0}}
	wantN := map[string]any{"paper": "a4", "tags": []any{"a", "b"}, "added": "x", "margins": map[string]any{"inner": 25.0}}
	if !reflect.DeepEqual(o, wantO) || !reflect.DeepEqual(n, wantN) {
		t.Errorf("old %v\nnew %v", o, n)
	}
	if o, n := ChangedOnly(old, old); len(o) != 0 || len(n) != 0 {
		t.Errorf("the same: %v %v", o, n)
	}
}

// The detail of a part of a record draws its fields only — a record inside by
// its own fields — and none of the others, empty.
func TestSchemaOnlyDetail(t *testing.T) {
	const src = `class Margins { [label="Superior"] top float; [label="Interna"] inner float }
export class default { [label="Papel"] paper str; [label="Margens"] margins Margins; [label="Sangria"] bleed float }`
	b := New()
	s, err := b.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	part := map[string]any{"margins": map[string]any{"inner": 25.0}}
	got := show2(t, b, s.Only(part), part)
	mustContain(t, got, "Margens", "Interna", "25")
	mustNotContain(t, got, "Papel", "Superior", "Sangria")
}

// show2 is the detail of value by the schema s.
func show2(t *testing.T, b *Builder, s *Schema, value any) string {
	t.Helper()
	out, err := h.Marshal(b.DetailComponent(&web.EventContext{}, s, value), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
