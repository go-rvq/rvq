package schemaform

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gad-lang/gad"
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// A text by language (go-rvq/rvq#47): its own, the one of its language, the
// default (_), the first of the keys; a language no one knows, no error.
func TestTextsIn(t *testing.T) {
	tx := NewTexts(map[string]string{"_pt_BR": "Livro", "en_US": "Book", "pt-PT": "Livro (PT)"})
	for lang, want := range map[string]string{
		"pt-BR": "Livro", "PT_br": "Livro", "en-US": "Book", "en": "Book", "en-GB": "Book",
		"pt-PT": "Livro (PT)", "pt": "Livro", "es": "Livro", "x-klingon": "Livro", "": "Livro",
	} {
		if got := tx.In(lang); got != want {
			t.Errorf("%q: %q, want %q", lang, got, want)
		}
	}
	if tx.Err() != nil {
		t.Error(tx.Err())
	}
	// no default: the first of the keys
	if got := NewTexts(map[string]string{"pt_BR": "Livro", "en_US": "Book"}).In("es"); got != "Book" {
		t.Errorf("no default: %q", got)
	}
	if NewTexts(map[string]string{"_pt_BR": "a", "_en_US": "b"}).Err() == nil {
		t.Error("two defaults, no error")
	}
}

// A schema of texts by language: each in the language asked (its fields',
// its enum's members' label and hint, the classes of a choice); a string as
// ever; read with no language, the default; two defaults, an error.
func TestSchemaTextsIn(t *testing.T) {
	s, err := Parse(`
enum Sides {
    [label={_pt_BR: "Só frente", en_US: "Single-sided"}] single
    [label={_pt_BR: "Frente e verso", en_US: "Double-sided"}, hint={_pt_BR: "as margens trocam", en_US: "the margins swap"}] duplex
}
[label={_pt_BR: "Lista", en_US: "List"}]
class listLayout { n? int }
[label="Grade"]
class gridLayout { columns? int }
export class default {
    [label={_pt_BR: "Título", en_US: "Title"}, hint={_pt_BR: "o do livro", en_US: "the book's"}, placeholder={_pt_BR: "Sem título", en_US: "Untitled"}]
    title? str
    [label="Lados"]
    sides? Sides
    [suffix={_pt_BR: " páginas", en_US: " pages"}]
    pages? int
    x? listLayout|gridLayout
}`)
	if err != nil {
		t.Fatal(err)
	}
	field := func(s *Schema, name string) *Field {
		for _, f := range s.Fields {
			if f.Name == name {
				return f
			}
		}
		t.Fatalf("no field %s", name)
		return nil
	}
	// read: the defaults
	if l := field(s, "title").Meta.String(MetaLabel); l != "Título" {
		t.Errorf("read, the default: %q", l)
	}
	en := s.In("en-US")
	if en == s {
		t.Fatal("no copy in English")
	}
	ti := field(en, "title")
	if ti.Meta.String(MetaLabel) != "Title" || ti.Meta.String(MetaHint) != "the book's" || ti.Meta.String(MetaPlaceholder) != "Untitled" {
		t.Errorf("the title in English: %v", ti.Meta)
	}
	if field(en, "pages").Meta.String(MetaSuffix) != " pages" || field(en, "sides").Meta.String(MetaLabel) != "Lados" {
		t.Errorf("a suffix, a string: %v %v", field(en, "pages").Meta, field(en, "sides").Meta)
	}
	items := field(en, "sides").Enum.Items
	if len(items) != 2 || items[0].Label != "Single-sided" || items[1].Label != "Double-sided" || items[1].Hint != "the margins swap" {
		t.Errorf("the members in English: %+v", items)
	}
	// the original unchanged; the members of the schema the same enum
	if field(s, "title").Meta.String(MetaLabel) != "Título" || field(s, "sides").Enum.Items[0].Label != "Só frente" {
		t.Error("the schema read changed")
	}
	if en.Enums["Sides"] != field(en, "sides").Enum {
		t.Error("the enum not shared in the copy")
	}
	// the classes of a choice
	var choice []string
	if x := field(en, "x"); x.Enum != nil {
		for _, it := range x.Enum.Items {
			choice = append(choice, it.Label)
		}
	} else if x.Schema != nil {
		for _, f := range x.Schema.Fields {
			choice = append(choice, f.Meta.String(MetaLabel))
		}
	}
	if strings.Join(choice, ",") != "List,Grade" {
		t.Errorf("the choice in English: %v", choice)
	}
	// kept by the language; pt-BR the default's
	if s.In("en_us") != en {
		t.Error("not kept by the language")
	}
	if field(s.In("pt-BR"), "title").Meta.String(MetaLabel) != "Título" {
		t.Error("in pt-BR")
	}
	// the items of a select, in the language
	if got := itemsIn(field(s, "sides").Enum.Items, "en"); got[1].Hint != "the margins swap" {
		t.Errorf("itemsIn: %+v", got)
	}
	// two defaults: an error of the schema
	if _, err := Parse(`export class default { [label={_pt_BR: "a", _en_US: "b"}] a? str }`); err == nil || !strings.Contains(err.Error(), "two defaults") {
		t.Errorf("two defaults: %v", err)
	}
	// a schema of no text by language: itself
	plain, err := Parse(`export class default { [label="Nome"] name? str }`)
	if err != nil {
		t.Fatal(err)
	}
	if plain.In("en") != plain {
		t.Error("a schema of no text by language copied")
	}
	if ObjectText(gad.Dict{"_pt_BR": gad.Str("Livro"), "en_US": gad.Str("Book")}, "en") != "Book" || ObjectText(gad.Str("Livro"), "en") != "Livro" {
		t.Error("ObjectText")
	}
	if MetaText(field(s, "title").Meta, MetaLabel, "en") != "Title" || MetaText(field(s, "sides").Meta, MetaLabel, "en") != "Lados" {
		t.Error("MetaText")
	}
}

// Drawn: the texts of the language of the request (the i18n of its
// context), the same schema.
func TestSchemaTextsDrawn(t *testing.T) {
	schema, err := Parse(`export class default {
    [label={_pt_BR: "Título", en_US: "Title"}]
    title? str
}`)
	if err != nil {
		t.Fatal(err)
	}
	b := New()
	ib := i18n.New().SupportLanguages(language.English, language.BrazilianPortuguese)
	draw := func(lang string) string {
		r := httptest.NewRequest("GET", "/", nil)
		r = r.WithContext(ib.LanguageContext(r.Context(), lang))
		comp := b.ComponentFunc(schema)(&presets.FieldContext{
			ToComponentOptions: &presets.ToComponentOptions{},
			Name:               "Value",
			FormKey:            "Value",
			Mode:               presets.FieldModeStack{presets.EDIT},
		}, &web.EventContext{R: r})
		out, err := h.Marshal(comp, context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if en, pt := draw("en-US"), draw("pt-BR"); !strings.Contains(en, "Title") || strings.Contains(en, "Título") || !strings.Contains(pt, "Título") {
		t.Errorf("drawn:\nen %.400s\npt %.400s", en, pt)
	}
}

// Enums written where a type goes have no name: each field keeps its own; one
// whose members have no words offers their names, in a schema of texts by
// language too.
func TestEnumsOfNoNameIn(t *testing.T) {
	s := runClass(t, New(), `
class A { page? enum { item; custom } }
export class default {
	[label={_pt_BR: "Item", en_US: "Item"}] a? A
	comp? enum { grid }
	module? enum { portfolio; [label={_pt_BR: "Blogue", en_US: "Blog"}] blog }
}`, nil).In("en-US")
	b := New()
	for _, c := range []struct {
		f    *Field
		want string
	}{
		{s.Fields[0].Schema.Fields[0], "item=item custom=custom"},
		{s.Fields[1], "grid=grid"},
		{s.Fields[2], "portfolio=portfolio blog=Blog"},
	} {
		items, err := b.itemsOfField(nil, c.f.Name, c.f)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, it := range items {
			got = append(got, it.Name+"="+it.Label)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s: %q, want %q", c.f.Name, g, c.want)
		}
	}
	if len(s.Enums) != 3 {
		t.Errorf("%d enums of the schema", len(s.Enums))
	}
}
