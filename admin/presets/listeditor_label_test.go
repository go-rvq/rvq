package presets

import "testing"

type leLabelRef struct{ Name string }

func (r *leLabelRef) String() string { return r.Name }

type leLabelItem struct {
	Ref  *leLabelRef
	Name string
}

// The label of an item: its sorter field's, the position when that is still
// empty (a nil record, an empty text: a new item).
func TestListEditorItemLabel(t *testing.T) {
	for _, c := range []struct {
		field string
		obj   any
		want  string
	}{
		{"Ref", &leLabelItem{Ref: &leLabelRef{Name: "Alfa"}}, "Alfa"},
		{"Ref", &leLabelItem{}, "Item 2"},
		{"Name", &leLabelItem{Name: "Beta"}, "Beta"},
		{"Name", &leLabelItem{}, "Item 2"},
		{"", &leLabelItem{Name: "Beta"}, "Item 2"},
	} {
		b := &ListEditorBuilder{displayFieldInSorter: c.field}
		if got := b.itemLabel(c.obj, 1); got != c.want {
			t.Errorf("%s of %+v: %q, want %q", c.field, c.obj, got, c.want)
		}
	}
}
