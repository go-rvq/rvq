package presets

import (
	"context"

	h "github.com/go-rvq/htmlgo"
)

// FieldPart is a part of a field: a field of its struct, drawn by the
// component of the whole, with no model that says it.
type FieldPart struct {
	// Name is its name ("Line"), or its path in the field ("Look.Color"); "",
	// the field itself
	Name string
	// Label is what it is called
	Label string
	// Items gives the values it may have, as the items of a select ("value",
	// "title") — of a list, of each in it —; nil, any of its type
	Items func() []map[string]any
	// Compare compares — and edits — two versions of its text in the editor it
	// is written in (FieldCompare.Component); nil, as texts
	Compare func(in *FieldCompare) h.HTMLComponent
}

// Parts gives the parts of the field — those of a struct drawn by a component
// of its own. What tells a part by its path (the history: a revision's
// changes, the fields compared, one edited alone) says and edits it by them.
func (b *FieldBuilder) Parts(f func(ctx context.Context) []FieldPart) (r *FieldBuilder) {
	b.parts = f
	return b
}

// GetParts are the parts of the field; nil, none.
func (b *FieldBuilder) GetParts(ctx context.Context) []FieldPart {
	if b.parts == nil {
		return nil
	}
	return b.parts(ctx)
}
