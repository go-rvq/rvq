package schemaform

import (
	"strings"
	"testing"

	"github.com/go-rvq/rvq/web"
)

// An enum's members say their own words (`[label=…, hint=…] a4`): the select
// offers them and the detail shows the label; a member that says none shows
// its name. The application's words (EnumInfo) still come first.
func TestEnumMemberMetadataLabels(t *testing.T) {
	const src = `enum paper { [label="A4 (210 × 297 mm)", hint="ISO 216"] a4; a5; [label="Carta"] letter }
export class default { paper paper = paper.a4 }`
	got := render(t, New(), src)
	mustContain(t, got, "A4 (210 × 297 mm)", "ISO 216", "Carta", "a5")

	shown := show(t, New(), src, "paper: letter", false)
	mustContain(t, shown, "Carta")
	mustNotContain(t, shown, ">letter<")

	b := New().EnumInfo(func(_ *web.EventContext, path string) []EnumItem {
		return []EnumItem{{Name: "a4", Label: "Translated"}}
	})
	mustContain(t, render(t, b, src), "Translated")
	mustNotContain(t, render(t, b, src), "A4 (210 × 297 mm)")
}

// A field a class declares again over its parent's (`*P`) is the child's — its
// metadata and its default —, in the place the parent gave it.
func TestClassFieldRedeclaredOverParent(t *testing.T) {
	s := runClass(t, New(), `
class P { [label="Papel"] paper str = "a5"; [label="Margem"] margin float = 20 }
export class default { *P; [label="Papel ABNT", readonly=true] paper str = "a4"; extra? bool }`, nil)
	if len(s.Fields) != 3 {
		t.Fatalf("fields: %d", len(s.Fields))
	}
	f := s.Fields[0]
	if f.Name != "paper" || f.Meta.String("label") != "Papel ABNT" || f.Default != "a4" || !f.ReadOnly {
		t.Errorf("paper = %s %q %v readonly %v", f.Name, f.Meta.String("label"), f.Default, f.ReadOnly)
	}
	if s.Fields[1].Name != "margin" || s.Fields[2].Name != "extra" {
		t.Errorf("order: %s %s", s.Fields[1].Name, s.Fields[2].Name)
	}
	got := render(t, New(), `
class P { [label="Papel"] paper str = "a5" }
export class default { *P; [label="Papel ABNT"] paper str = "a4" }`)
	mustContain(t, got, "Papel ABNT")
	if n := strings.Count(got, `.paper'`); n != 1 {
		t.Errorf("paper drawn %d times:\n%s", n, got)
	}
}
