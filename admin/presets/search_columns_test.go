package presets

import (
	"slices"
	"testing"

	"github.com/go-rvq/rvq/x/i18n"
)

type searchColsThing struct {
	ID    uint
	Key   string `gorm:"column:usage_key;primaryKey"`
	Name  string
	Cache string `gorm:"-"`
}

// The default search columns of a listing are the gorm columns of its text
// fields (a tag's column, not the field's name), none of a field gorm leaves
// out: a search of the top bar on a model of `gorm:"column:…"` queried a
// column there is not (media_box_usages: key, not usage_key).
func TestDefaultSearchColumns(t *testing.T) {
	b := New(i18n.New())
	mb := b.Model(&searchColsThing{})
	got := mb.Listing().searchColumns
	for _, want := range []string{"usage_key", "name"} {
		if !slices.Contains(got, want) {
			t.Errorf("no %s in %v", want, got)
		}
	}
	for _, not := range []string{"key", "cache"} {
		if slices.Contains(got, not) {
			t.Errorf("%s in %v", not, got)
		}
	}
}
