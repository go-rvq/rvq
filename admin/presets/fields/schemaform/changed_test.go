package schemaform

import (
	"context"
	"reflect"
	"strings"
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

// What a schema does not know of a record: by its leaves, with the labels
// of the fields above it it still has; the rest, known.
func TestSplitKnown(t *testing.T) {
	b := New()
	s, err := b.Parse(`class Margins { [label="Interna"] inner float }
export class default { [label="Margens"] margins Margins; paper str }`)
	if err != nil {
		t.Fatal(err)
	}
	known, unknown := SplitKnown(s, map[string]any{
		"paper": "a4", "gone": map[string]any{"top": 1.0, "deep": map[string]any{"x": "y"}},
		"margins": map[string]any{"inner": 2.0, "top": 25.0},
	})
	if !reflect.DeepEqual(known, map[string]any{"paper": "a4", "margins": map[string]any{"inner": 2.0}}) {
		t.Errorf("known %v", known)
	}
	var got []string
	for _, u := range unknown {
		got = append(got, u.PathString()+"="+UnknownText(u.Value)+"|"+strings.Join(u.Labels, ">"))
	}
	want := []string{"gone.deep.x=y|", "gone.top=1|", "margins.top=25|Margens"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unknown %v", got)
	}
	out, err := h.Marshal(UnknownFieldComponent(unknown[2]), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, string(out), "Margens", "margins.top", "25", "readonly")
}

// The path and the labels of an Unknown are text, never a template: a key
// "{{ … }}" is not compiled by Vue (v-pre), its value a bound prop.
func TestUnknownFieldNotATemplate(t *testing.T) {
	u := Unknown{Path: []string{"{{ alert(1) }}"}, Labels: []string{"{{ x }}"}, Value: "{{ y }}"}
	out, err := h.Marshal(UnknownFieldComponent(u), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, text := range []string{"{{ alert(1) }}", "{{ x }}"} {
		if !strings.Contains(got, "v-pre") || !strings.Contains(got, ">"+text+"</span>") {
			t.Fatalf("%s not a v-pre span:\n%s", text, got)
		}
	}
	for _, tag := range strings.Split(got, "<span")[1:] {
		if strings.Contains(tag, "{{") && !strings.Contains(strings.SplitN(tag, ">", 2)[0], "v-pre") {
			t.Errorf("a span of a template not v-pre: <span%s", tag)
		}
	}
	if strings.Contains(got, ">{{ y }}<") {
		t.Errorf("the value as text:\n%s", got)
	}
}

// A label, a hint, a value of a record — of who wrote them — are text in the
// form and in the detail, never a template Vue compiles: each `{{ … }}` in a
// v-pre span.
func TestTextsNotATemplate(t *testing.T) {
	const src = `class In { [label="{{ g }}"] x? str }
export class default {
	[label="{{ lab }}", hint="{{ hint }}", help="{{ help }}"] name str
	[label="{{ grp }}"] in? In
}`
	for _, got := range []string{
		show(t, New(), src, "name: \"{{ val }}\"\nin:\n  x: \"{{ inner }}\"", false),
		render(t, New(), src),
	} {
		for _, tag := range strings.Split(got, ">")[1:] {
			text := strings.SplitN(tag, "<", 2)[0]
			if strings.Contains(text, "{{") {
				// the text before the next tag: its element must be v-pre
				i := strings.Index(got, text)
				open := got[strings.LastIndex(got[:i], "<"):i]
				if !strings.Contains(open, "v-pre") {
					t.Errorf("%q compiled (in %q)", text, open)
				}
			}
		}
	}
}
