package admin

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type partsOptions struct {
	ID       uint
	Children struct{ Line bool }
	Other    struct{ Line bool }
}

// What is inside a field with no model of its own is said by its form
// (presets PathOpener).
func TestNameByTheForm(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	mb := presets.New(i18n.New()).Model(&partsOptions{})
	mb.Editing().Field("Children").SetI18nLabel(func(context.Context) string { return "Filhas" }).
		PathOpener(func(*presets.FieldContext, *web.EventContext) *presets.PathNode {
			return &presets.PathNode{Kind: presets.PathStruct, Open: func(name string) *presets.PathNode {
				if name != "Line" {
					return nil
				}
				return &presets.PathNode{Label: "Linha"}
			}}
		})
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	obj := &partsOptions{ID: 1}
	c := &fieldsCompare{mh: New(db).Model(mb), ctx: ctx, msgr: Messages_en_US, left: compareSide{obj: obj}, right: compareSide{obj: obj}}
	for path, want := range map[string]string{"Children.Line": "Filhas/Linha", "Children.New": "Children/New", "Other.Line": "Other/Line"} {
		if got := c.name(path); got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}
