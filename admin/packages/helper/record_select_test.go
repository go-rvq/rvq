package helper

import (
	"context"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"net/url"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// A choice of several: the ids of Values the user reaches, in their order,
// its value a list; one not found left out; none, an empty list.
func TestRecordSelect_Many(t *testing.T) {
	db := newSelDB(t, &selSimpleType{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selSimpleType{})
	db.Create(&[]selSimpleType{{ID: 1, Name: "a"}, {ID: 2, Name: "b"}, {ID: 3, Name: "c"}})
	ctx := &web.EventContext{R: postFormRequest(url.Values{})}

	value := func(sb *RecordSelectBuilder) string {
		sel := sb.Component(ctx)
		if sel == nil {
			t.Fatal("no select")
		}
		return sel.GetAttr(":model-value").Value.(string)
	}
	if got := value(RecordSelect(mb).Many(true).Values("3", "99", "1")); got != `["3","1"]` {
		t.Errorf("many = %s", got)
	}
	if got := value(RecordSelect(mb).Many(true)); got != `[]` {
		t.Errorf("none = %s", got)
	}
	if got := value(RecordSelect(mb).Value("2")); got != `"2"` {
		t.Errorf("one = %s", got)
	}

	// a form's v-model given: the value after it (the last binds)
	sel := RecordSelect(mb).Value("2").Attr(web.VField("Type", "2")...).Component(ctx)
	out := h.MustString(sel, context.Background())
	if vm, mv := strings.Index(out, "v-model="), strings.Index(out, ":model-value="); vm < 0 || mv < vm {
		t.Errorf("the value before the v-model: %s", out)
	}

	// with no label: none on the select, its dialog's title still
	out = h.MustString(RecordSelect(mb).Label("Tipo").HiddenLabel(true).Component(ctx), context.Background())
	if strings.Contains(out, "label='Tipo'") || !strings.Contains(out, "dialog-title='Tipo'") {
		t.Errorf("hidden label: %s", out)
	}
}
