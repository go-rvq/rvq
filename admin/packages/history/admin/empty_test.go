package admin

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A value is none when its type says so (IsZero), a record with nothing in it
// too; a switch that is off and a 0 are values.
func TestZeroRaw(t *testing.T) {
	type rec struct {
		A string
		N int
	}
	for _, c := range []struct {
		of   any
		raw  string
		want bool
	}{
		{model.UUID{}, `"00000000-0000-0000-0000-000000000000"`, true},
		{model.UUID{}, `"524b801e-d2e8-566d-931a-6289f26b9884"`, false},
		{time.Time{}, `"0001-01-01T00:00:00Z"`, true},
		{&time.Time{}, `"2026-12-30T00:00:00Z"`, false},
		{rec{}, `{"A":"","N":0}`, true},
		{&rec{}, `{"A":"","N":1}`, false},
		{false, `false`, false},
		{0, `0`, false},
		{"", `""`, true},
		{"", `"x"`, false},
	} {
		if got := zeroRaw(reflect.TypeOf(c.of), json.RawMessage(c.raw)); got != c.want {
			t.Errorf("%T %s: %v", c.of, c.raw, got)
		}
	}
}

func TestBlankHTML(t *testing.T) {
	for s, want := range map[string]bool{
		`<div class="mb-4"><label></label><div class="pt-1">&nbsp;</div></div>`: true,
		`<div>x</div>`: false,
		`<div><v-icon icon="mdi-check"></v-icon></div>`: false,
		`<p><img src="/a.png"></p>`:                     false,
	} {
		if blankHTML(s) != want {
			t.Errorf("%s: not %v", s, want)
		}
	}
}

// What a version does not say, whose form shows the default the other says, did
// not change; said otherwise, it is a change of the default.
func TestDefaultShown(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&browsedDoc{}).URIName("docs")
	mb.Editing("Title", "Config")
	mb.Editing().Field("Config").PathOpener(func(field *presets.FieldContext, _ *web.EventContext) *presets.PathNode {
		m := map[string]any{"on": true}
		for k, v := range field.Obj.(*browsedDoc).Config {
			m[k] = v
		}
		return &presets.PathNode{Kind: presets.PathStruct, Open: func(name string) *presets.PathNode {
			return &presets.PathNode{Shown: func() any { return m[name] }}
		}}
	})
	mh := New(db).Model(mb).Fields("Title", "Config").Build()
	c := &fieldsCompare{mh: mh, ctx: &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}}
	side := func(raw string) compareSide {
		obj := &browsedDoc{}
		_ = json.Unmarshal([]byte(raw), &obj.Config)
		return compareSide{obj: obj, snap: map[string]json.RawMessage{"Config": json.RawMessage(raw)}}
	}
	c.left = side(`{"a":"x"}`)
	for raw, want := range map[string]bool{`{"a":"x","on":true}`: false, `{"a":"x","on":false}`: true} {
		c.right = side(raw)
		if got := c.differs("Config.on"); got != want {
			t.Errorf("%s: differs %v", raw, got)
		}
		if got := len(c.leaves("Config")) > 0; got != want {
			t.Errorf("%s: %v", raw, c.leaves("Config"))
		}
	}
	if c.absent(c.left, "Config.on") || !c.absent(c.left, "Config.b") {
		t.Error("what has a default is not empty")
	}
}
