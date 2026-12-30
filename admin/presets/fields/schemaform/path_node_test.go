//go:build !formscore

package schemaform

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

func TestPathNode(t *testing.T) {
	b := New()
	schema, err := b.Parse(`
export class Look {
	[label="Cor", hint="uma dica"]
	color? str
	[label="Ligado"]
	on bool = true
	[label="Tamanho", options=(;small="Pequeno", big="Grande")]
	size? str
}

export class default {
	[label="Título"]
	title str
	[label="Aparência"]
	look Look
	tags []str
	[options=[["", "Herdar"], ["off", "Desligar"]]]
	mode? str
}`)
	if err != nil {
		t.Fatal(err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	str := func(c h.HTMLComponent) string {
		if c == nil {
			return ""
		}
		return h.MustString(c, web.ContextWithEventContext(context.Background(), ctx))
	}
	root := b.PathNode(ctx, schema, map[string]any{"look": map[string]any{"color": "red", "size": "big"}})
	if got := root.Names(); !slices.Equal(got, []string{"title", "look", "tags", "mode"}) {
		t.Errorf("names %v", got)
	}
	color := root.At("look.color")
	if color == nil || color.Path != "look.color" || !slices.Equal(color.Labels(), []string{"Aparência", "Cor"}) || color.Value != "red" {
		t.Fatalf("look.color: %+v", color)
	}
	if s := str(color.Detail()); !strings.Contains(s, "red") || strings.Contains(s, "Cor") {
		t.Errorf("the detail of a value: %s", s)
	}
	if s := str(color.Editor("field.value")); !strings.Contains(s, "field.value") || strings.Contains(s, "uma dica") {
		t.Errorf("its input: %s", s)
	}
	if s := str(root.At("look.size").Detail()); !strings.Contains(s, "Grande") {
		t.Errorf("an option by its words: %s", s)
	}
	if s := str(b.PathNode(ctx, schema, map[string]any{"mode": ""}).At("mode").Detail()); !strings.Contains(s, "Herdar") {
		t.Errorf("an option of the empty text by its words: %s", s)
	}
	if s := str(root.At("mode").Detail()); strings.Contains(s, "Herdar") {
		t.Errorf("nothing said: %s", s)
	}
	if on := root.At("look.on"); on.Value != nil || on.Shown() != true {
		t.Errorf("a default: %v, %v", on.Value, on.Shown())
	}
	look := root.At("look")
	if look.Kind != presets.PathStruct || len(look.Children()) != 3 {
		t.Errorf("a record: %v", look.Kind)
	}
	if s := str(look.Editor("field.value")); !strings.Contains(s, "field.value.color") || !strings.Contains(s, "field.value.on") {
		t.Errorf("the form of a record: %s", s)
	}
	if v, err := root.At("look.on").Read(false); err != nil || v == nil {
		t.Errorf("read: %v %v", v, err)
	}
	if root.At("tags").Kind != presets.PathList || root.At("look.nope") != nil || root.At("title.x") != nil {
		t.Error("a list is one value; no field, no node")
	}
}

// Every type has its component of the mode DIFF, and one registered later is
// used with nothing else told of it.
func TestDiffOfTypes(t *testing.T) {
	b := New()
	for _, name := range b.Types() {
		for _, mode := range []presets.FieldMode{presets.COMPARE, presets.REVERT} {
			if b.DiffFunc(name, mode) == nil {
				t.Errorf("%s: no component of mode %v", name, mode)
			}
		}
	}
	say := func(s string) ComponentFunc { return func(*Context) h.HTMLComponent { return h.Text(s) } }
	b.Type("stars", TextComponentFunc).Diff("stars", say("compared")).Revert("stars", say("reverted"))
	schema, err := b.Parse("export class default {\n\tn stars\n}")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	n := b.PathNode(ctx, schema, nil).At("n")
	for mode, want := range map[presets.FieldMode]string{presets.COMPARE: "compared", presets.REVERT: "reverted"} {
		if got := h.MustString(n.Diff(mode)(&presets.FieldContext{}, ctx), context.Background()); got != want {
			t.Errorf("mode %v: %s", mode, got)
		}
	}
}
