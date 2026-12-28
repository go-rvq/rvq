package presets

import (
	"net/http"
	"net/url"
	"testing"
)

// The keys of a list editor's rows deleted and sorted: a prefix, a
// separator and a field; the prefix alone (or with the separator alone) is
// none, never a panic.
func TestModifiedIndexesFromHiddenKeys(t *testing.T) {
	r := &http.Request{Form: url.Values{
		"__Deleted":        {"0"},
		"__Deleted.":       {"0"},
		"__Sorted":         {"1,0"},
		"__Deleted.Items":  {"1"},
		"__Deleted_Sec[0]": {"2"},
		"__Sorted.Items":   {"1,0"},
	}}
	b := (&ModifiedIndexesBuilder{}).FromHidden(r)
	if !b.deletedValues["Items"][1] || !b.deletedValues["Sec[0]"][2] || len(b.sortedValues["Items"]) != 2 {
		t.Errorf("the keys of a field: %+v %+v", b.deletedValues, b.sortedValues)
	}
	if _, ok := b.deletedValues[""]; ok {
		t.Error("a key of nothing after the prefix taken")
	}
}
