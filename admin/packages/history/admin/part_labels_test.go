package admin

import (
	"context"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

type partsOptions struct {
	ID       uint
	Children struct{ Line bool }
	Other    struct{ Line bool }
}

// The parts of a field with no model of their own are said by its
// parts.
func TestPathLabelsOfParts(t *testing.T) {
	mb := presets.New(i18n.New()).Model(&partsOptions{})
	mb.Editing().Field("Children").Parts(func(context.Context) []presets.FieldPart {
		return []presets.FieldPart{{Label: "Filhas"}, {Name: "Line", Label: "Linha"}}
	})
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	for _, c := range []struct{ path, want []string }{
		{[]string{"Children", "Line"}, []string{"Filhas", "Linha"}},
		{[]string{"Children[0]", "New"}, []string{"Filhas[0]", "New"}},
		{[]string{"Other", "Line"}, []string{"Other", "Line"}},
	} {
		if got := pathLabelsOf(mb, c.path, ctx); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: %v, want %v", c.path, got, c.want)
		}
	}
}
