package activity

import (
	"reflect"

	"github.com/go-rvq/rvq/admin/presets"
)

// ModelOf is the model of pb a log names: the name of its type (the log's
// ModelName) and its URI name (its ModelLabel) — the first of them, for the
// same type in several places —; nil none (a model gone, or a custom record
// of no model).
func ModelOf(pb *presets.Builder, name, uriName string) *presets.ModelBuilder {
	var byName *presets.ModelBuilder
	for _, mb := range pb.Models() {
		t := mb.ModelType()
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Name() != name {
			continue
		}
		if mb.Info().URIName() == uriName {
			return mb
		}
		if byName == nil {
			byName = mb
		}
	}
	return byName
}
