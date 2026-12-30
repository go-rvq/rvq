package schemaform

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/gad-lang/gad"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// The texts of the metadata by language (go-rvq/rvq#47): a text of the
// metadata — a label, a hint… (TextKeys) — is a string, or a dict of the
// languages:
//
//	[label={_pt_BR: "Livro abnTeX2", en_US: "Book abnTeX2"}]
//
// Its keys are languages (pt_BR, en_US, or "pt-BR": no case, _ and - the
// same); the one of the prefix _ is the default, the text of a language the
// dict has not. The text of a language: its own, else one of the same
// language (pt of pt-BR, pt-PT), else the default, else the first in the
// order of the keys. A language the application does not know is no error:
// an application may define it.
//
// The metadata keeps, under the key, the default text — a string, as one
// written so: who reads it with no language reads it — and the dict under
// key+TextsSuffix; Schema.In is the schema in a language, each text its own.

// TextKeys are the keys of the metadata that are texts to read.
var TextKeys = map[string]bool{
	MetaLabel: true, MetaHint: true, MetaHelp: true, MetaPlaceholder: true,
	MetaPrefix: true, MetaSuffix: true, MetaDirSample: true,
}

// TextsSuffix is the suffix of the key of the metadata of the texts by
// language of a text (label@i18n).
const TextsSuffix = "@i18n"

// Texts are a text in its languages.
type Texts struct {
	// byLang are the texts by the language, its key normalized (langKey)
	byLang map[string]string
	// keys are the keys of byLang in order
	keys []string
	// def is the default's key ("": none marked)
	def string
	// err is what is wrong in it (two defaults)
	err error
}

// langKey is a language as a key: lower case, - between its parts.
func langKey(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "_", "-"))
}

// langBase is the language of a key (pt of pt-br).
func langBase(k string) string {
	if i := strings.IndexByte(k, '-'); i >= 0 {
		return k[:i]
	}
	return k
}

// NewTexts are the texts of a dict of the languages (its keys, the prefix _
// the default).
func NewTexts(m map[string]string) *Texts {
	t := &Texts{byLang: map[string]string{}}
	for k, v := range m {
		def := strings.HasPrefix(k, "_")
		k = langKey(strings.TrimPrefix(k, "_"))
		if k == "" {
			continue
		}
		if def {
			if t.def != "" && t.def != k {
				t.err = fmt.Errorf("two defaults (_%s, _%s)", t.def, k)
			}
			if t.def == "" || k < t.def {
				t.def = k
			}
		}
		t.byLang[k] = v
	}
	for k := range t.byLang {
		t.keys = append(t.keys, k)
	}
	sort.Strings(t.keys)
	return t
}

// Err is what is wrong in the texts: two defaults.
func (t *Texts) Err() error { return t.err }

// Default is the text of no language of it: the default, else the first.
func (t *Texts) Default() string {
	if t == nil {
		return ""
	}
	if t.def != "" {
		return t.byLang[t.def]
	}
	if len(t.keys) > 0 {
		return t.byLang[t.keys[0]]
	}
	return ""
}

// In is the text in the language lang: its own, else one of the same
// language, else the default (Default).
func (t *Texts) In(lang string) string {
	if t == nil {
		return ""
	}
	if lang = langKey(lang); lang != "" {
		if s, ok := t.byLang[lang]; ok {
			return s
		}
		base := langBase(lang)
		if s, ok := t.byLang[base]; ok {
			return s
		}
		for _, k := range t.keys {
			if langBase(k) == base {
				return t.byLang[k]
			}
		}
	}
	return t.Default()
}

// textsOf are the texts of the value of a text of the metadata (a dict of
// the languages: metaValue's Meta), nil of a string.
func textsOf(v any) *Texts {
	m, ok := v.(Meta)
	if !ok {
		return nil
	}
	s := make(map[string]string, len(m))
	for k, x := range m {
		if str, ok := x.(string); ok {
			s[k] = str
		}
	}
	return NewTexts(s)
}

// localizeTexts puts in m, under each text of TextKeys that is a dict of
// the languages, its default text, and the texts under key+TextsSuffix.
func localizeTexts(m Meta) {
	for k := range TextKeys {
		if t := textsOf(m[k]); t != nil {
			m[k] = t.Default()
			m[k+TextsSuffix] = t
		}
	}
}

// MetaText is the text of key of the metadata m in the language lang (the
// texts of a dict of the languages, localizeTexts), or the string of the key
// — for who reads the metadata out of a schema (a model's label).
func MetaText(m Meta, key, lang string) string {
	if t, ok := m[key+TextsSuffix].(*Texts); ok {
		return t.In(lang)
	}
	return m.String(key)
}

// ObjectTexts are the texts of a value of the metadata of gad read out of a
// schema (a class's, a member's: `kv.V`): of a dict of the languages; nil of
// a string or another value.
func ObjectTexts(v gad.Object) *Texts {
	if d, ok := v.(gad.Dict); ok {
		return textsOf(metaValue(d))
	}
	return nil
}

// ObjectText is a value of the metadata of gad in the language lang: of a
// dict of the languages, its text (Texts.In); else its string.
func ObjectText(v gad.Object, lang string) string {
	if t := ObjectTexts(v); t != nil {
		return t.In(lang)
	}
	if v == nil {
		return ""
	}
	return v.ToString()
}

// LanguageOf is the language of the request of ctx ("" none).
func LanguageOf(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if d := i18n.DynaFromContext(ctx); d != nil {
		return d.GetLanguage()
	}
	return ""
}

// languageOfEvent is the language of the request of ev ("" none).
func languageOfEvent(ev *web.EventContext) string {
	if ev == nil || ev.R == nil {
		return ""
	}
	return LanguageOf(ev.R.Context())
}

// textsErr is the first error of the texts of the metadata of the schema
// (two defaults), where.
func (s *Schema) textsErr() error {
	var walk func(s *Schema, path string) error
	seen := map[*Schema]bool{}
	check := func(m Meta, where string) error {
		for k := range TextKeys {
			if t, ok := m[k+TextsSuffix].(*Texts); ok && t.err != nil {
				return fmt.Errorf("schemaform: %s %s: %w", where, k, t.err)
			}
		}
		return nil
	}
	walk = func(s *Schema, path string) error {
		if s == nil || seen[s] {
			return nil
		}
		seen[s] = true
		if err := check(s.Meta, "the schema"+path); err != nil {
			return err
		}
		for _, f := range append(append([]*Field{}, s.Fields...), s.Item) {
			if f == nil {
				continue
			}
			p := path + "." + f.Name
			if err := check(f.Meta, "the field "+strings.TrimPrefix(p, ".")); err != nil {
				return err
			}
			if err := walk(f.Schema, p); err != nil {
				return err
			}
		}
		for _, e := range s.Enums {
			for _, it := range e.Items {
				for _, t := range []*Texts{it.labels, it.hints} {
					if t != nil && t.err != nil {
						return fmt.Errorf("schemaform: the member %s.%s: %w", e.Name, it.Name, t.err)
					}
				}
			}
		}
		return nil
	}
	return walk(s, "")
}

// In is the schema in the language lang: each text of a dict of the
// languages — of its metadata, of its fields', of its groups', of the
// members of its enums — its own (Texts.In). The schema itself when it has
// none. A schema read (Parse, Class) keeps them by the language — it is
// never changed after it is read —; a clone (Clone, to change) makes it each
// time.
func (s *Schema) In(lang string) *Schema {
	if s == nil || !s.hasTexts() {
		return s
	}
	lang = langKey(lang)
	if s.inLang != nil {
		if c, ok := s.inLang.Load(lang); ok {
			return c.(*Schema)
		}
	}
	c := (&localizer{lang: lang, schemas: map[*Schema]*Schema{}, fields: map[*Field]*Field{},
		groups: map[*Group]*Group{}, enums: map[*Enum]*Enum{}}).schema(s)
	if s.inLang != nil {
		s.inLang.Store(lang, c)
	}
	return c
}

// keepLanguages makes s keep its copies in each language (In): a schema
// read, never changed after.
func (s *Schema) keepLanguages() {
	if s != nil && s.inLang == nil {
		s.inLang = &sync.Map{}
	}
}

// hasTexts says the schema has a text of a dict of the languages.
func (s *Schema) hasTexts() bool {
	seen := map[*Schema]bool{}
	var has func(s *Schema) bool
	metaHas := func(m Meta) bool {
		for k := range TextKeys {
			if _, ok := m[k+TextsSuffix]; ok {
				return true
			}
		}
		return false
	}
	has = func(s *Schema) bool {
		if s == nil || seen[s] {
			return false
		}
		seen[s] = true
		if metaHas(s.Meta) {
			return true
		}
		for _, f := range append(append([]*Field{}, s.Fields...), s.Item) {
			if f == nil {
				continue
			}
			if metaHas(f.Meta) || (f.Group != nil && metaHas(f.Group.Meta)) || has(f.Schema) {
				return true
			}
			if f.Enum != nil {
				for _, it := range f.Enum.Items {
					if it.labels != nil || it.hints != nil {
						return true
					}
				}
			}
		}
		for _, e := range s.Enums {
			for _, it := range e.Items {
				if it.labels != nil || it.hints != nil {
					return true
				}
			}
		}
		return false
	}
	return has(s)
}

// localizer copies a schema in a language: each schema, field, group and
// enum once (what is shared stays shared).
type localizer struct {
	lang    string
	schemas map[*Schema]*Schema
	fields  map[*Field]*Field
	groups  map[*Group]*Group
	enums   map[*Enum]*Enum
}

// meta is m with its texts in the language.
func (l *localizer) meta(m Meta) Meta {
	if m == nil {
		return nil
	}
	var out Meta
	for k := range TextKeys {
		t, ok := m[k+TextsSuffix].(*Texts)
		if !ok {
			continue
		}
		if out == nil {
			out = make(Meta, len(m))
			for kk, v := range m {
				out[kk] = v
			}
		}
		out[k] = t.In(l.lang)
	}
	if out == nil {
		return m
	}
	return out
}

func (l *localizer) schema(s *Schema) *Schema {
	if s == nil {
		return nil
	}
	if c, ok := l.schemas[s]; ok {
		return c
	}
	c := *s
	c.inLang = nil
	l.schemas[s] = &c
	c.Meta = l.meta(s.Meta)
	c.Fields = make([]*Field, len(s.Fields))
	for i, f := range s.Fields {
		c.Fields[i] = l.field(f)
	}
	c.Item = l.field(s.Item)
	if s.Enums != nil {
		c.Enums = make(map[string]*Enum, len(s.Enums))
		for k, e := range s.Enums {
			c.Enums[k] = l.enum(e)
		}
	}
	return &c
}

func (l *localizer) field(f *Field) *Field {
	if f == nil {
		return nil
	}
	if c, ok := l.fields[f]; ok {
		return c
	}
	c := *f
	l.fields[f] = &c
	c.Meta = l.meta(f.Meta)
	c.Schema = l.schema(f.Schema)
	c.Range = l.field(f.Range)
	c.Enum = l.enum(f.Enum)
	c.Group = l.group(f.Group)
	return &c
}

func (l *localizer) group(g *Group) *Group {
	if g == nil {
		return nil
	}
	if c, ok := l.groups[g]; ok {
		return c
	}
	c := *g
	c.Meta = l.meta(g.Meta)
	l.groups[g] = &c
	return &c
}

func (l *localizer) enum(e *Enum) *Enum {
	if e == nil {
		return nil
	}
	if c, ok := l.enums[e]; ok {
		return c
	}
	c := *e
	// (none: no words of its members, their names are)
	if e.Items != nil {
		c.Items = make([]EnumItem, len(e.Items))
	}
	for i, it := range e.Items {
		if it.labels != nil {
			it.Label = it.labels.In(l.lang)
		}
		if it.hints != nil {
			it.Hint = it.hints.In(l.lang)
		}
		c.Items[i] = it
	}
	l.enums[e] = &c
	return &c
}
