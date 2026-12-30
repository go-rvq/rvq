package admin

import (
	"context"
	"html"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type guardIn struct{ Open, Secret string }

type guardDoc struct {
	ID     uint `gorm:"primarykey"`
	Title  string
	Locked string
	Hidden string
	Apart  string
	In     guardIn   `gorm:"serializer:json"`
	Items  []guardIn `gorm:"serializer:json"`
}

type guardTimed struct {
	ID        uint `gorm:"primarykey"`
	Title     string
	UpdatedAt time.Time
}

type guard struct {
	t     *testing.T
	db    *gorm.DB
	mb    *presets.ModelBuilder
	mh    *ModelHistory
	id    model.ID
	first string
}

// openGuard is the history of obj saved, then changed by change and saved: a
// revert to its first revision.
func openGuard(t *testing.T, obj any, config func(b *presets.Builder, mb *presets.ModelBuilder), change func()) *guard {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(obj); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	b.Permission(perm.New().Policies(
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermUpdate).On("*#Locked:*", "*#Secret:*"),
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermGet, presets.PermUpdate).On("*#Hidden:*"),
	))
	mb := b.Model(obj).URIName("docs")
	config(b, mb)
	g := &guard{t: t, db: db, mb: mb, mh: New(db).Model(mb)}
	if _, ok := obj.(*guardDoc); ok {
		g.mh.ExtraFields("Apart")
	}
	g.mh.Build()
	save := func(id model.ID) {
		t.Helper()
		if err := mb.Editing().Saver(obj, id, revertCtx()); err != nil {
			t.Fatal(err)
		}
	}
	save(model.ID{})
	g.id = mb.MustRecordID(obj)
	revs, err := g.mh.Chain(g.id.String())
	if err != nil || len(revs) != 1 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	g.first = revs[0].Hash.String()
	change()
	save(g.id)
	return g
}

func (g *guard) ctx(q url.Values) *web.EventContext {
	if q == nil {
		q = url.Values{}
	}
	q.Set("record", g.id.String())
	q.Set("hash", g.first)
	r := httptest.NewRequest("GET", "/admin/docs/"+g.id.String()+"/revisions?"+q.Encode(), nil)
	return &web.EventContext{R: r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, model.IDSlice{g.id}))}
}

// preview is the preview of the revert and what its form carries.
func (g *guard) preview(ctx *web.EventContext) (string, url.Values) {
	g.t.Helper()
	out := html.UnescapeString(h.MustString(g.mh.revertPreview(ctx), web.ContextWithEventContext(ctx.R.Context(), ctx)))
	form := url.Values{}
	for _, key := range []string{presets.RecordStampFormKey, revertStateKey, revertFieldsKey} {
		m := regexp.MustCompile(regexp.QuoteMeta(key) + `"[^"]{0,12}"([^"]*)"`).FindStringSubmatch(out)
		if m != nil {
			form.Set(key, m[1])
		}
	}
	return out, form
}

func guardConfig(b *presets.Builder, mb *presets.ModelBuilder) {
	nested := func() *presets.FieldsBuilder {
		return presets.NewFieldsBuilder(b).Model(&guardIn{}).Defaults(presets.NewFieldDefaults(presets.WRITE)).Only("Open", "Secret")
	}
	in := b.Model(&guardIn{})
	mb.Editing(presets.NewFieldsGroup("Main", "Title", "Locked").WithTitleString("Principal"), "In", "Items", "Hidden")
	mb.Editing().Field("In").Nested(presets.NestedStruct(in, nested()))
	mb.Editing().Field("Items").Nested(presets.NestedSlice(in, nested()))
}

// A field the user may not edit is compared, noted, and stays as it is; one they
// may not read is not told of; asked for all the same, all is refused.
func TestRevertDenied(t *testing.T) {
	doc := &guardDoc{Title: "t1", Locked: "l1", Hidden: "h1", Apart: "a1", In: guardIn{"o1", "s1"}, Items: []guardIn{{"i1", "x"}}}
	g := openGuard(t, doc, guardConfig, func() {
		*doc = guardDoc{ID: doc.ID, Title: "t2", Locked: "l2", Hidden: "h2", Apart: "a2", In: guardIn{"o2", "s2"}, Items: []guardIn{{"i2", "x"}}}
	})

	_, entries, err := g.mh.revertCompare(g.ctx(nil))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		s := e.file.Path
		if e.denied {
			s += "!"
		}
		got = append(got, s)
	}
	// by the layout: its order, its group a folder; out of it, last
	want := []string{"Principal/Title", "Principal/Locked!", "In/Open", "In/Secret!", "Items!", "Others/Apart"}
	if !slices.Equal(got, want) {
		t.Errorf("the tree %q, want %q", got, want)
	}

	out, form := g.preview(g.ctx(nil))
	if strings.Count(out, "data-history-denied") != 3 || !strings.Contains(out, Messages_en_US.RevertFieldDenied) {
		t.Errorf("the notes: %d", strings.Count(out, "data-history-denied"))
	}
	if strings.Contains(out, "h1") || strings.Contains(out, "Hidden") {
		t.Error("what may not be read is told")
	}
	if f := form.Get(revertFieldsKey); f != "Title,In.Open,Apart" {
		t.Errorf("reverted: %q", f)
	}
	for _, f := range []string{"Locked", "In.Secret", "Items", "Apart"} {
		if strings.Contains(out, `"edited.`+f+`"`) {
			t.Errorf("%s is edited", f)
		}
	}

	stored := func() (d guardDoc) {
		t.Helper()
		if err := g.db.First(&d, doc.ID).Error; err != nil {
			t.Fatal(err)
		}
		return
	}
	with := func(kv ...string) url.Values {
		q := url.Values{}
		for k, v := range form {
			q[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			q.Set(kv[i], kv[i+1])
		}
		return q
	}
	for name, q := range map[string]url.Values{
		"edited":            with("edited.Locked", "x"),
		"of its input":      with("pending.Locked", `{"Locked":"x"}`),
		"by its name":       with("field", "Locked"),
		"among others":      with("fields", "Title,Locked"),
		"some of it":        with("field", "Locked", "hunks", "0"),
		"inside another":    with("edited.In.Secret", "x"),
		"not read":          with("field", "Hidden"),
		"no more permitted": with(revertFieldsKey, "Title,Locked"),
	} {
		err := g.mh.applyRevert(g.ctx(q))
		if err == nil || !strings.Contains(err.Error(), "You do not have permission to edit") {
			t.Errorf("%s: %v", name, err)
		}
		if d := stored(); d.Title != "t2" || d.Locked != "l2" {
			t.Fatalf("%s: refused, written: %+v", name, d)
		}
	}

	if err := g.mh.applyRevert(g.ctx(with("edited.Title", "typed"))); err != nil {
		t.Fatal(err)
	}
	if d := stored(); d.Title != "typed" || d.Locked != "l2" || d.Hidden != "h2" || d.Apart != "a1" || d.In != (guardIn{"o1", "s2"}) || d.Items[0].Open != "i2" {
		t.Errorf("reverted: %+v", d)
	}
}

// A revert of a record changed after its preview was opened is refused, by the
// stamp of its form; drawn again, it stays refused.
func TestRevertStamp(t *testing.T) {
	for name, open := range map[string]func() (*guard, func(q url.Values) error, string){
		"UpdatedAt": func() (*guard, func(url.Values) error, string) {
			d := &guardTimed{Title: "t1", UpdatedAt: time.Now().Add(-time.Hour)}
			g := openGuard(t, d, func(_ *presets.Builder, mb *presets.ModelBuilder) { mb.Editing("Title") }, func() { d.Title = "t2" })
			return g, func(url.Values) error {
				return g.db.Model(&guardTimed{}).Where("id = ?", d.ID).Updates(map[string]any{"title": "other", "updated_at": time.Now().Add(time.Hour)}).Error
			}, "at"
		},
		// by its state: a field its form has not too
		"state": func() (*guard, func(url.Values) error, string) {
			d := &guardDoc{Title: "t1", Apart: "a1"}
			g := openGuard(t, d, guardConfig, func() { d.Title, d.Apart = "t2", "a2" })
			return g, func(url.Values) error {
				return g.db.Model(&guardDoc{}).Where("id = ?", d.ID).Update("apart", "other").Error
			}, ""
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, meanwhile, _ := open()
			_, form := g.preview(g.ctx(nil))
			if form.Get(presets.RecordStampFormKey) == "" {
				t.Fatal("the preview carries no stamp")
			}
			clone := func() url.Values {
				q := url.Values{}
				for k, v := range form {
					q[k] = v
				}
				return q
			}
			for _, bad := range []string{"", "1.x"} {
				q := clone()
				q.Set(presets.RecordStampFormKey, bad)
				if g.mh.applyRevert(g.ctx(q)) == nil {
					t.Errorf("the stamp %q was taken", bad)
				}
			}
			if err := meanwhile(nil); err != nil {
				t.Fatal(err)
			}
			q := clone()
			q.Set("edited.Title", "typed")
			ctx := g.ctx(q)
			err := g.mh.applyRevert(ctx)
			verr, _ := err.(*web.ValidationErrors)
			if verr == nil || !strings.Contains(err.Error(), "changed by someone else") {
				t.Fatalf("written over: %v", err)
			}
			// drawn again: its texts, the way to open it again, the same stamp
			ctx.Flash = verr
			out, again := g.preview(ctx)
			if again.Get(presets.RecordStampFormKey) != form.Get(presets.RecordStampFormKey) || again.Get(revertStateKey) != form.Get(revertStateKey) {
				t.Error("a new stamp: the next confirmation would write over")
			}
			if !strings.Contains(out, "data-history-reopen") || !strings.Contains(out, "typed") {
				t.Error("no way to open it again, or what was typed lost")
			}
			if g.mh.applyRevert(g.ctx(again)) == nil {
				t.Error("confirmed again, written over")
			}
			// opened again, it is of the record as it is
			_, fresh := g.preview(g.ctx(nil))
			if err := g.mh.applyRevert(g.ctx(fresh)); err != nil {
				t.Errorf("opened again: %v", err)
			}
			// a second one opened before is refused
			if g.mh.applyRevert(g.ctx(fresh)) == nil {
				t.Error("two reverts of one preview")
			}
		})
	}
}
