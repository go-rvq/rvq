package admin

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/gorm"
)

// GroupRule is one value in two fields: embedded, they are the ones of what it
// is in.
type GroupRule struct {
	Mode string
	Who  []string `gorm:"serializer:json"`
}

type groupOpt struct {
	Name string
	GroupRule
}

type groupDoc struct {
	ID    uint `gorm:"primarykey"`
	Title string
	Opt   *groupOpt `gorm:"serializer:json"`
	Top   GroupRule `gorm:"serializer:json"`
}

func ruleWords(r GroupRule) string {
	if r.Mode == "" {
		return "everyone"
	}
	return "people " + r.Mode + " " + strings.ToUpper(strings.Join(r.Who, " and "))
}

func groupConfig(deny string) func(b *presets.Builder, mb *presets.ModelBuilder) {
	return func(b *presets.Builder, mb *presets.ModelBuilder) {
		if deny != "" {
			b.Permission(perm.New().Policies(
				perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
				perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermUpdate).On("*#"+deny+":*"),
			))
		}
		in := b.Model(&groupOpt{})
		rule := func(fb *presets.FieldBuilder, mode presets.FieldMode, of func(obj any) *GroupRule) {
			fb.ComponentFunc(func(field *presets.FieldContext, _ *web.EventContext) h.HTMLComponent {
				r := of(field.Obj)
				if mode == presets.READ {
					return h.Div(h.Text(ruleWords(*r)))
				}
				return h.Div(h.Tag("v-select").Attr("rule-mode", true).Attr(web.VField(field.FormKey+".Mode", r.Mode)...),
					h.Tag("v-select").Attr(web.VField(field.FormKey+".Who", r.Who)...))
			}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
				r := of(obj)
				if _, sent := ctx.R.Form[field.FormKey+".Mode"]; sent {
					r.Mode, r.Who = ctx.R.Form.Get(field.FormKey+".Mode"), ctx.R.Form[field.FormKey+".Who"]
				}
				return nil
			})
		}
		opt := func(mode presets.FieldMode) *presets.FieldsBuilder {
			fb := presets.NewFieldsBuilder(b).Model(&groupOpt{}).Defaults(presets.NewFieldDefaults(mode)).Only("Name", "GroupRule")
			rule(fb.Field("GroupRule"), mode, func(obj any) *GroupRule { return &obj.(*groupOpt).GroupRule })
			return fb
		}
		top := func(obj any) *GroupRule { return &obj.(*groupDoc).Top }
		mb.Editing("Title", "Opt", "Top")
		mb.Editing().Field("Opt").Nested(presets.NestedStruct(in, opt(presets.WRITE)))
		rule(mb.Editing().Field("Top"), presets.WRITE, top)
		mb.Detailing("Title", "Opt", "Top")
		mb.Detailing().Field("Opt").Nested(presets.NestedStruct(in, opt(presets.READ)))
		rule(mb.Detailing().Field("Top"), presets.READ, top)
	}
}

func openGroups(t *testing.T, deny string) (*guard, *groupDoc) {
	d := &groupDoc{Title: "t1", Opt: &groupOpt{"n1", GroupRule{"only", []string{"ana", "bia"}}}, Top: GroupRule{"except", []string{"c"}}}
	g := openGuard(t, d, groupConfig(deny), func() {
		*d = groupDoc{ID: d.ID, Title: "t2", Opt: &groupOpt{Name: "n2"}}
	})
	g.mh.Group("Opt.GroupRule", "Mode", "Who").Group("Top")
	return g, d
}

// A value kept in some fields is one: compared in the words of its detail,
// reverted by the input of its form, by every way whole.
func TestGroupCompared(t *testing.T) {
	g, _ := openGroups(t, "")
	c, entries, err := g.mh.revertCompare(g.ctx(nil))
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for _, e := range entries {
		fields = append(fields, e.field+" "+e.file.Status)
	}
	if got, want := strings.Join(fields, ","), "Title M,Opt.Name M,Opt.GroupRule M,Top M"; got != want {
		t.Fatalf("%s, want %s", got, want)
	}
	out, _ := g.preview(g.ctx(nil))
	for _, want := range []string{"everyone", "rule-mode", `"only"`, `["ana","bia"]`, `pending.Opt.GroupRule`, `kept.Opt.GroupRule`, `pending.Top`} {
		if !strings.Contains(out, want) {
			t.Errorf("the preview has no %s", want)
		}
	}
	for _, f := range []string{"Opt.GroupRule", "Top"} {
		if !c.editable(f) {
			t.Errorf("%s is not edited", f)
		}
	}
	if c.editable("Opt.Mode") || c.editable("Opt.Who") {
		t.Error("a part is edited alone")
	}
	revs, _ := g.mh.Chain(g.id.String())
	for _, q := range []url.Values{nil, {"field": {"Opt.Who"}}} {
		ctx := g.ctx(q)
		compared, err := g.mh.compareInner(g.id.String(), revs[0].Hash, revs[1].Hash, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if out := h.MustString(compared, web.ContextWithEventContext(ctx.R.Context(), ctx)); !strings.Contains(out, "people only ANA AND BIA") || !strings.Contains(out, "everyone") {
			t.Errorf("not in the words of the detail (%v)", q)
		}
	}
}

func TestGroupReverted(t *testing.T) {
	var (
		was  = GroupRule{"only", []string{"ana", "bia"}}
		top  = GroupRule{"except", []string{"c"}}
		none = GroupRule{}
	)
	for name, c := range map[string]struct {
		kv   []string
		err  string
		want groupDoc
	}{
		"all":     {nil, "", groupDoc{0, "t1", &groupOpt{"n1", was}, top}},
		"kept":    {[]string{"kept.Opt.GroupRule", "1", "kept.Top", "1"}, "", groupDoc{0, "t1", &groupOpt{"n1", none}, none}},
		"alone":   {[]string{"field", "Opt.GroupRule"}, "", groupDoc{0, "t2", &groupOpt{"n2", was}, none}},
		"by one":  {[]string{"field", "Opt.Mode"}, "", groupDoc{0, "t2", &groupOpt{"n2", was}, none}},
		"by some": {[]string{"field", "Opt.Who", "hunks", "0"}, "", groupDoc{0, "t2", &groupOpt{"n2", was}, none}},
		"written": {[]string{"field", "Opt.GroupRule", "pending.Opt.GroupRule", `{"Opt.GroupRule.Mode":"except","Opt.GroupRule.Who":["x","y"],"Opt.Name":"no"}`}, "",
			groupDoc{0, "t2", &groupOpt{"n2", GroupRule{"except", []string{"x", "y"}}}, none}},
		"a part written": {[]string{"edited.Opt.Mode", `""`}, "not in this revert", groupDoc{}},
		"a part kept":    {[]string{"kept.Opt.Who", "1"}, "not in this revert", groupDoc{}},
	} {
		t.Run(name, func(t *testing.T) {
			g, d := openGroups(t, "")
			_, form := g.preview(g.ctx(nil))
			err := g.revert(form, c.kv...)
			if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Fatalf("error %v, want %q", err, c.err)
			}
			want := c.want
			if c.err != "" {
				want = groupDoc{0, "t2", &groupOpt{"n2", none}, none}
			}
			want.ID = d.ID
			if got := storedGroup(t, g.db, d.ID); !reflect.DeepEqual(got, want) {
				t.Errorf("%+v, want %+v", got, want)
			}
		})
	}
}

func storedGroup(t *testing.T, db *gorm.DB, id uint) (d groupDoc) {
	t.Helper()
	if err := db.First(&d, id).Error; err != nil {
		t.Fatal(err)
	}
	for _, r := range []*GroupRule{&d.Opt.GroupRule, &d.Top} {
		if len(r.Who) == 0 {
			r.Who = nil
		}
	}
	return
}

// Refused by the validator of its field, the preview says why.
func TestGroupRefused(t *testing.T) {
	g, _ := openGroups(t, "")
	g.mb.Editing().Field("Top").Validators.AppendFunc(func(field *presets.FieldContext) (err web.ValidationErrors) {
		if field.Obj.(*groupDoc).Top.Mode == "except" {
			err.FieldError(field.FormKey, "nobody chosen")
		}
		return
	})
	_, form := g.preview(g.ctx(nil))
	err := g.revert(form)
	if err == nil {
		t.Fatal("not refused")
	}
	ctx := g.ctx(form)
	ctx.Flash = err
	if out, _ := g.preview(ctx); !strings.Contains(out, "data-history-revert-errors") || strings.Count(out, "nobody chosen") == 0 {
		t.Error("the preview does not say why")
	}
}

// Who may not write a part of it may not write it: neither is it reverted.
func TestGroupDenied(t *testing.T) {
	for _, deny := range []string{"GroupRule", "Who"} {
		g, d := openGroups(t, deny)
		_, form := g.preview(g.ctx(nil))
		if strings.Contains(form.Get(revertFieldsKey), "GroupRule") {
			t.Errorf("%s: reverted, says the preview", deny)
		}
		if err := g.revert(form); err != nil {
			t.Fatal(err)
		}
		if got := storedGroup(t, g.db, d.ID); got.Opt.Name != "n1" || got.Opt.Mode != "" {
			t.Errorf("%s: %+v", deny, got)
		}
		_, form = g.preview(g.ctx(nil))
		if err := g.revert(form, "field", "Opt.Mode"); err == nil {
			t.Errorf("%s: asked for, not refused", deny)
		}
	}
}

// What it is in, put back whole, has it still; a revision that says nothing of
// it leaves it.
func TestGroupInWhole(t *testing.T) {
	g, d := openGroups(t, "")
	revs, _ := g.mh.Chain(g.id.String())
	obj := storedGroup(t, g.db, d.ID)
	if err := g.mh.RevertFields(&obj, revs[0].Hash, []string{"Opt"}, revertCtx()); err != nil {
		t.Fatal(err)
	}
	if got := storedGroup(t, g.db, d.ID); got.Opt.Mode != "only" || len(got.Opt.Who) != 2 || got.Title != "t2" {
		t.Errorf("%+v", got)
	}

	if err := g.db.Table(g.mh.table).Where("hash = ?", []byte(revs[0].Hash)).
		Update("fields", `{"Title":"t0","Opt":{"Name":"n0"}}`).Error; err != nil {
		t.Fatal(err)
	}
	_, entries, err := g.mh.revertCompare(g.ctx(nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.field == "Opt.GroupRule" || e.field == "Top" {
			t.Errorf("%s: told as reverted", e.field)
		}
	}
	obj = storedGroup(t, g.db, d.ID)
	if err := g.mh.RevertFields(&obj, revs[0].Hash, []string{"Title", "Opt", "Top"}, revertCtx()); err != nil {
		t.Fatal(err)
	}
	if got := storedGroup(t, g.db, d.ID); got.Opt.Name != "n0" || got.Opt.Mode != "only" || len(got.Opt.Who) != 2 {
		t.Errorf("%+v", got)
	}
}

func TestGroupFold(t *testing.T) {
	mh := (&ModelHistory{}).Group("A.B.R", "M", "L")
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(`{"A":{"B":{"M":"x","L":["1"],"N":1},"C":2},"D":null}`), &m); err != nil {
		t.Fatal(err)
	}
	say := func(m map[string]json.RawMessage) string { b, _ := json.Marshal(m); return string(b) }
	folded := mh.fold(m)
	if s := say(folded); s != `{"A":{"B":{"N":1,"R":{"L":["1"],"M":"x"}},"C":2},"D":null}` {
		t.Error(s)
	}
	if s := say(mh.unfold(folded)); s != `{"A":{"B":{"L":["1"],"M":"x","N":1},"C":2},"D":null}` {
		t.Error(s)
	}
	for _, s := range []string{`{"A":null}`, `{"A":{"B":null}}`, `{"D":1}`, `{"A":{"B":{"N":1}}}`} {
		m = nil
		_ = json.Unmarshal([]byte(s), &m)
		if got := say(mh.unfold(mh.fold(m))); got != s {
			t.Errorf("%s: %s", s, got)
		}
	}
}
