//go:build !formscore

package schemaform

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A field alone is written by its input, bound to what is asked, with no label;
// one whose input does not hold its value as it is kept is not.
func TestFieldForm(t *testing.T) {
	b := New()
	schema, err := b.Parse(`export class At {
	fields {
		city str
	}
}

export class default {
	fields {
		title str
		active bool
		maybe? bool
		at At
	}
}`)
	if err != nil {
		t.Fatal(err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	draw, portal := b.FieldForm(ctx, schema, map[string]any{"title": "x"})
	if portal == nil {
		t.Error("no portal")
	}
	for path, want := range map[string]string{"title": "v-text-field", "active": "v-", "at.city": "v-text-field"} {
		comp := draw(path, "field.value")
		if comp == nil {
			t.Errorf("%s: no input", path)
			continue
		}
		out := h.MustString(comp, ctx.R.Context())
		mustContain(t, out, want, "field.value")
		mustNotContain(t, out, "Title", "City")
	}
	for _, path := range []string{"none", "at.none", "title.x"} {
		if draw(path, "field.value") != nil {
			t.Errorf("%s: an input", path)
		}
	}
}

// What an input says is read as the form reads it: of its type, checked.
func TestFieldValue(t *testing.T) {
	b := New()
	schema, err := b.Parse(`export class At {
	fields {
		size int
		words []str
	}
}

export class default {
	fields {
		title str
		note? str
		active bool
		maybe? bool
		at At
	}
}`)
	if err != nil {
		t.Fatal(err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for _, c := range []struct {
		path string
		in   any
		want string
	}{
		{"title", "x", `"x"`},
		{"note", nil, `null`},
		{"active", true, `true`},
		{"active", false, `false`},
		{"maybe", false, `false`},
		{"maybe", true, `true`},
		{"maybe", nil, `null`},
		{"at.size", "12", `12`},
		{"at.size", 7.0, `7`},
		{"at.words", []any{"a", "b"}, `["a","b"]`},
	} {
		got, err := b.FieldValue(ctx, schema, c.path, c.in)
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		if s, _ := json.Marshal(got); string(s) != c.want {
			t.Errorf("%s: %s, not %s", c.path, s, c.want)
		}
	}
	// all of it, a default not said
	schema, err = b.Parse("export class default {\n\ton bool = true\n\tn int = 2\n}")
	if err != nil {
		t.Fatal(err)
	}
	got, err := b.FieldValue(ctx, schema, "", map[string]any{"on": false, "n": "3"})
	if raw, _ := json.Marshal(got); err != nil || string(raw) != `{"on":false,"n":3}` {
		t.Errorf("all of it: %s %v", raw, err)
	}
	if FieldShown(schema, nil, "on") != true || FieldShown(schema, map[string]any{"on": false}, "on") != false {
		t.Error("a default is not shown")
	}
	if draw, _ := b.FieldForm(ctx, schema, nil); draw("", "field.value") == nil {
		t.Error("the form of it all is not drawn")
	}
}

func TestFieldValueRefused(t *testing.T) {
	b := New()
	schema, err := b.Parse("export class At {\n\tfields {\n\t\tsize int\n\t}\n}\n\nexport class default {\n\tfields {\n\t\ttitle str\n\t\tat At\n\t}\n}")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for path, in := range map[string]any{"title": "", "none": "x", "at.size": "abc"} {
		if got, err := b.FieldValue(ctx, schema, path, in); err == nil {
			t.Errorf("%s: %v, no error", path, got)
		}
	}
}
