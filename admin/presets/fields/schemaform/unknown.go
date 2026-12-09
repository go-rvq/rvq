package schemaform

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// Unknown is a value a record holds that its schema has no field of any more —
// a field taken out of its class, kept in the JSON saved —, a leaf: its path
// from the record ("margins.top"), the labels of the fields above it that the
// schema still has ("Página › Margens"), its value.
type Unknown struct {
	Path   []string
	Labels []string
	Value  any
}

// PathString is its path, joined by ".".
func (u Unknown) PathString() string { return strings.Join(u.Path, ".") }

// SplitKnown is the record v as the schema s knows it — known, the fields it
// has (a record inside by its own fields; a choice by each class of it; a
// list whole) — and what it does not, each a leaf (an object the schema has
// no field of, by its leaves, recursively), in the order of their paths:
// what a detail of v draws, and what it cannot.
func SplitKnown(s *Schema, v map[string]any) (known map[string]any, unknown []Unknown) {
	known = map[string]any{}
	splitKnown(s, v, nil, nil, known, &unknown)
	sort.SliceStable(unknown, func(i, j int) bool { return unknown[i].PathString() < unknown[j].PathString() })
	return
}

func splitKnown(s *Schema, v map[string]any, path, labels []string, known map[string]any, unknown *[]Unknown) {
	fields := map[string]*Field{}
	if s != nil {
		for _, f := range s.Fields {
			fields[f.Name] = f
		}
	}
	for k, val := range v {
		p := append(append([]string(nil), path...), k)
		f := fields[k]
		if f == nil {
			unknownLeaves(val, p, labels, unknown)
			continue
		}
		sub, isRec := val.(map[string]any)
		if f.Schema == nil || f.Schema.Slice || !isRec {
			known[k] = val
			continue
		}
		label := f.Meta.String(MetaLabel)
		if label == "" {
			label = f.Name
		}
		inner := map[string]any{}
		splitKnown(f.Schema, sub, p, append(append([]string(nil), labels...), label), inner, unknown)
		if len(inner) > 0 {
			known[k] = inner
		}
	}
}

// unknownLeaves appends v's leaves — an object by its keys, recursively — at
// path.
func unknownLeaves(v any, path, labels []string, unknown *[]Unknown) {
	if m, ok := v.(map[string]any); ok && len(m) > 0 {
		for k, x := range m {
			unknownLeaves(x, append(append([]string(nil), path...), k), labels, unknown)
		}
		return
	}
	*unknown = append(*unknown, Unknown{Path: path, Labels: labels, Value: v})
}

// UnknownText is the value of an Unknown as a text: a text as it is, any
// other value as JSON writes it.
func UnknownText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// UnknownFieldComponent draws an Unknown as a field of text that is read
// only: its labels (the fields above it the schema still has), its path as a
// chip, its value as a text — `Página › Margens (margins.top) 25`.
func UnknownFieldComponent(u Unknown) h.HTMLComponent {
	return h.Div(
		// the path and the labels are the JSON's and the class's — of who
		// edits them —: text, never a template Vue compiles ({{ … }}): each
		// in a v-pre span (the chip still a component)
		h.Div(
			h.Iff(len(u.Labels) > 0, func() h.HTMLComponent {
				return h.Span(strings.Join(u.Labels, " › ")).Class("me-2").Attr("v-pre", true)
			}),
			v.VChip(h.Span(u.PathString()).Attr("v-pre", true)).Size(v.SizeXSmall).Variant(v.VariantTonal).Label(true),
		).Class("v-label theme--light text-caption d-flex align-center"),
		v.VTextField().ModelValue(UnknownText(u.Value)).Readonly(true).
			Variant(v.FieldVariantUnderlined).Density(v.DensityCompact).HideDetails(true),
	).Class("mb-3").Attr("data-schemaform-unknown", u.PathString())
}
